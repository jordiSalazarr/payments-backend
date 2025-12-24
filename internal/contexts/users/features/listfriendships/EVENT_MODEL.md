# Event Model: ListFriendships (Query)

```
┌─────────────────────────────────────────────────────────────────────────────────────┐
│                       EVENT MODEL - ListFriendships Query                           │
└─────────────────────────────────────────────────────────────────────────────────────┘

┌───────────────────┐         ┌──────────────────┐         ┌───────────────────┐
│   📱 SCREEN       │         │  🔍 QUERY         │         │  📊 READ MODEL    │
│                   │         │                  │         │                   │
│ My Friends        │ ──────> │ ListFriendships  │ ──────> │ friendships_read  │
│                   │         │                  │         │                   │
│ GET /users/:id    │         │  {               │         │  SELECT           │
│     /friendships  │         │    userID: uuid  │         │    id, user_id,   │
│                   │         │    filter: {     │         │    friend_id,     │
│ Filters:          │         │      status: []  │         │    status,        │
│ ☑ Pending         │         │      limit: int  │         │    created_at,    │
│ ☑ Accepted        │         │      offset: int │         │    accepted_at    │
│ ☐ Revoked         │         │    }             │         │  FROM friendships │
│                   │         │  }               │         │  WHERE (user_id=$1│
│ Page: 1 of 5      │         │                  │         │    OR friend_id=$1│
│                   │         │  Pagination      │         │  AND status=ANY($2│
│ [Load Friends]    │         │  Filtering       │         │  LIMIT $3         │
│                   │         │  Sorting         │         │  OFFSET $4        │
└───────────────────┘         └──────────────────┘         └───────────────────┘
                                                                     │
                                                                     │
                                                                     ▼
                                                            ┌─────────────────┐
                                                            │ 📤 RESPONSE DTO │
                                                            │                 │
                                                            │ []FriendshipDTO│
                                                            │  [{            │
                                                            │    id: string  │
                                                            │    userID      │
                                                            │    friendID    │
                                                            │    status: str │
                                                            │    createdAt   │
                                                            │    acceptedAt? │
                                                            │  }]            │
                                                            └─────────────────┘
                                                                     │
                                                                     │
                                                                     ▼
┌───────────────────┐
│   📱 RENDERED UI  │
│                   │
│ Friends (15)      │
│ ━━━━━━━━━━━━━━━━ │
│                   │
│ ✓ Jane Smith      │
│   (accepted)      │
│                   │
│ ✓ Bob Jones       │
│   (accepted)      │
│                   │
│ ⏳ Alice Lee      │
│   (pending)       │
│                   │
│ ✓ Tom Chen        │
│   (accepted)      │
│                   │
│ Showing 4 of 15   │
│ [Next Page]       │
└───────────────────┘

┌────────────────────────────────────────────────────────────────────┐
│  💡 QUERY FEATURES                                                 │
│                                                                    │
│  ✅ Filtering by status (pending, accepted, revoked)               │
│  ✅ Pagination support (limit/offset)                              │
│  ✅ Optimized read model (denormalized)                            │
│  ✅ Fast queries (indexed columns)                                 │
│  ✅ No events generated (read-only)                                │
│  ✅ Bidirectional search (user_id OR friend_id)                    │
│                                                                    │
│  This query demonstrates complex filtering and pagination!        │
└────────────────────────────────────────────────────────────────────┘
```

## Flow Description

1. **User Navigation** (Screen)
   - User navigates to "My Friends" page
   - Selects filters (Pending, Accepted)
   - Clicks "Load Friends"

2. **Query Dispatch**
   - HTTP handler receives request
   - Creates `ListFriendships` query
   - Payload: `{userID, filter: {status: ["pending", "accepted"], limit: 20, offset: 0}}`

3. **Query Building**
   - Construct dynamic SQL based on filters
   - Add WHERE clauses for status
   - Add pagination (LIMIT/OFFSET)
   - Bidirectional search: user can be either userID or friendID

4. **Read Model Query**
   - Execute optimized SQL on `friendships_read`
   - PostgreSQL handles filtering and pagination
   - Returns matching rows

5. **DTO Construction**
   - Map each row to `FriendshipDTO`
   - Return array of DTOs
   - Include metadata (total count, page info)

6. **Response**
   - Return `[]FriendshipDTO` to client
   - HTTP 200 OK with JSON array
   - Empty array if no results

7. **UI Rendering**
   - Frontend receives DTO array
   - Displays friend list
   - Shows status indicators
   - Pagination controls

## Dynamic Query Building

The handler builds SQL dynamically based on filters:

```go
func (r *FriendshipReadRepository) List(ctx context.Context, filter Filter) ([]FriendshipDTO, error) {
    query := `
        SELECT id, user_id, friend_id, status, created_at, accepted_at
        FROM friendships_read
        WHERE (user_id = $1 OR friend_id = $1)`

    args := []interface{}{filter.UserID}
    argPos := 2

    // Add status filter if provided
    if len(filter.Status) > 0 {
        query += fmt.Sprintf(" AND status = ANY($%d)", argPos)
        args = append(args, pq.Array(filter.Status))
        argPos++
    }

    // Add pagination
    query += fmt.Sprintf(" LIMIT $%d OFFSET $%d", argPos, argPos+1)
    args = append(args, filter.Limit, filter.Offset)

    rows, err := r.db.QueryContext(ctx, query, args...)
    // ... map to DTOs
}
```

## Filter Options

```go
type Filter struct {
    UserID string
    Status []string // Optional: ["pending", "accepted", "revoked"]
    Limit  int      // Default: 20
    Offset int      // Default: 0
}
```

## Bidirectional Friendships

A single friendship record represents both sides:

```
User A ←→ User B

Stored as: {user_id: A, friend_id: B, status: accepted}

Queries:
- A's friends: WHERE user_id = A OR friend_id = A
- B's friends: WHERE user_id = B OR friend_id = B
- Both return the same friendship!
```

This avoids duplicate records.

## Pagination Strategy

```
Page 1: LIMIT 20 OFFSET 0   (items 1-20)
Page 2: LIMIT 20 OFFSET 20  (items 21-40)
Page 3: LIMIT 20 OFFSET 40  (items 41-60)
```

For better UX, also return:
- Total count
- Current page
- Total pages

## Performance Optimization

```sql
CREATE TABLE friendships_read (
    id VARCHAR(255) PRIMARY KEY,
    user_id UUID NOT NULL,
    friend_id UUID NOT NULL,
    status VARCHAR(20) NOT NULL,
    created_at TIMESTAMP NOT NULL,
    accepted_at TIMESTAMP,

    INDEX idx_user_id (user_id),
    INDEX idx_friend_id (friend_id),
    INDEX idx_status (status),
    INDEX idx_user_status (user_id, status),
    INDEX idx_friend_status (friend_id, status)
);
```

Indexes optimize:
- User lookups: `WHERE user_id = X`
- Friend lookups: `WHERE friend_id = X`
- Status filtering: `WHERE status = 'accepted'`
- Combined: `WHERE user_id = X AND status = 'accepted'`

## CQRS Compliance

✅ **Query returns data (DTOs)**
✅ **Query never mutates state**
✅ **No events generated**
✅ **Separate read model**

## Files Involved

- `query.go` - Query definition with Filter
- `handler.go` - Query handler
- `dto.go` - FriendshipDTO response
- `repository.go` - Read repository interface
- `errors.go` - Query-specific errors
- Infrastructure: `friendship_read_repository.go`

## Repository Pattern

```go
type ReadRepository interface {
    List(ctx context.Context, filter Filter) ([]FriendshipDTO, error)
    Count(ctx context.Context, filter Filter) (int, error)
}
```

**Note**: Query-specific interface!
- Only methods this query needs
- Lives in query package
- Different from write repository

## Error Handling

Possible errors:
- Database connection errors
- Context timeout
- Invalid filter values

Returns `error`, not domain errors.

## Testing

Key test cases:
- List with no filters → returns all
- Filter by status → returns only matching
- Pagination → returns correct subset
- Empty results → returns empty array
- Database error → returns error

## Integration Points

**Reads From**: `friendships_read` table (projection)
**Publishes**: Nothing (queries don't publish events)
**Consumed By**: Frontend

## Use Cases

1. **My Friends List** - Show all accepted friends
2. **Pending Requests** - Show only pending (filter)
3. **Activity Feed** - Recent friendship activity
4. **Search** - Find friends by status
5. **Analytics** - Count friends by status

This query is highly reusable!
