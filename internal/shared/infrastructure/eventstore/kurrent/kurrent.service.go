package kurrent

import (
	"context"
	"encoding/json"
	"errors"
	"io"
	"os"
	"time"

	"github.com/google/uuid"
	"github.com/kurrent-io/KurrentDB-Client-Go/kurrentdb"
	domainevents "payments.jordilaia.app/internal/events"
	"payments.jordilaia.app/internal/shared/domain"
	domainErrs "payments.jordilaia.app/internal/shared/errors"
)

type KurrentEvent struct {
	id         uuid.UUID
	name       string
	occurredAt time.Time
	data       []byte
}

func (e KurrentEvent) EventName() string     { return e.name }
func (e KurrentEvent) OccurredAt() time.Time { return e.occurredAt }
func (e KurrentEvent) EventID() uuid.UUID    { return e.id }
func (e KurrentEvent) EventData() []byte     { return e.data }

type eventMetadata struct {
	Version int `json:"version"`
}

type KurrentService struct {
	db        *kurrentdb.Client
	writeOpts kurrentdb.AppendToStreamOptions
	readOpts  kurrentdb.ReadStreamOptions
}

// Con local: localhost:2113
func NewKurrentService() (*KurrentService, error) {
	connectionURI := os.Getenv("KURRENT_URI")
	settings, err := kurrentdb.ParseConnectionString(connectionURI)
	if err != nil {
		return nil, err
	}
	db, err := kurrentdb.NewClient(settings)
	if err != nil {
		return nil, err
	}

	return &KurrentService{
		db: db,
	}, nil
}

func (k *KurrentService) Append(ctx context.Context, streamID string, events []domain.DomainEvent) error {
	kurrentEvents := make([]kurrentdb.EventData, 0, len(events))
	for _, ev := range events {
		kurrentEvents = append(kurrentEvents, toEventData(ev))
	}
	_, err := k.db.AppendToStream(ctx, streamID, k.writeOpts, kurrentEvents...)
	return err
}

func (k *KurrentService) AppendNewStream(ctx context.Context, streamID string, events []domain.DomainEvent) error {
	kurrentEvents := make([]kurrentdb.EventData, 0, len(events))
	for _, ev := range events {
		kurrentEvents = append(kurrentEvents, toEventData(ev))
	}
	k.writeOpts.StreamState = kurrentdb.NoStream{}
	_, err := k.db.AppendToStream(ctx, streamID, k.writeOpts, kurrentEvents...)
	if err != nil {
		var kerr *kurrentdb.Error
		if errors.As(err, &kerr) && kerr != nil && kerr.Code() == kurrentdb.ErrorCodeWrongExpectedVersion {
			return domainErrs.ErrStreamAlreadyExists
		}
	}
	return err
}

// Load reads all events from a stream and returns them as []domain.DomainEvent.
// It stops on EOF, ctx cancel, or a read error.
func (k *KurrentService) Load(ctx context.Context, streamID string) ([]domain.DomainEvent, error) {
	stream, err := k.db.ReadStream(ctx, streamID, k.readOpts, 200) // 200 = page/batch size (adjust as needed)
	if err != nil {
		// optionally log: k.logger.Warn("read stream", "err", err, "streamID", streamID)
		return nil, err
	}
	defer stream.Close()

	out := make([]domain.DomainEvent, 0, 32) // small prealloc; tune if you know typical size

	for {
		// allow cancellation
		select {
		case <-ctx.Done():
			return out, ctx.Err()
		default:
		}

		ev, err := stream.Recv()
		if errors.Is(err, io.EOF) {
			break
		}
		if err != nil {
			// optionally log and break; returning partial set is often nicer than nil
			// k.logger.Error("recv event", "err", err, "streamID", streamID)
			break
		}

		// Convert kurrentdb event -> internal.Event
		var id uuid.UUID
		switch x := any(ev.Event.EventID).(type) {
		case uuid.UUID:
			id = x
		case string:
			// ignore parse error; zero UUID is acceptable fallback here
			if parsed, perr := uuid.Parse(x); perr == nil {
				id = parsed
			}
		default:
			// leave id as zero UUID
		}

		// CreatedDate might be time.Time already; if it's a protobuf timestamp, call .AsTime()
		var occurredAt time.Time
		switch t := any(ev.Event.CreatedDate).(type) {
		case time.Time:
			occurredAt = t
		// case *timestamppb.Timestamp:
		// 	occurredAt = t.AsTime()
		default:
			occurredAt = time.Now() // fall back if type unknown
		}

		rawEvent := KurrentEvent{
			id:         id,
			name:       ev.Event.EventType,
			occurredAt: occurredAt,
			data:       ev.Event.Data,
		}

		payload := rawEvent.data

		storedVersion := extractVersion(ev.Event.UserMetadata)
		latestVersion := domainevents.LatestEventVersion(rawEvent.name)

		if storedVersion > 0 && latestVersion > 0 && storedVersion < latestVersion {
			upcasted, resultingVersion, upcastErr := domainevents.UpcastRaw(rawEvent.name, storedVersion, payload)
			if upcastErr == nil {
				payload = upcasted
				storedVersion = resultingVersion
			}
			// If upcasting fails, we fall back to the raw payload to keep backward compatibility.
		}

		domainEvent, err := domainevents.Unmarshal(rawEvent.name, payload)
		if err != nil {
			return nil, err
		}

		if latestVersion > 0 {
			eventVersion := storedVersion
			if eventVersion == 0 {
				if versioned, ok := domainEvent.(interface{ EventVersion() int }); ok {
					eventVersion = versioned.EventVersion()
				}
			}
			if eventVersion > 0 && eventVersion < latestVersion {
				// Skip stale events; they should be upcasted or handled upstream.
				continue
			}
		}

		// Convert types.Event to domain.DomainEvent
		if de, ok := domainEvent.(domain.DomainEvent); ok {
			out = append(out, de)
		}

		// Optional: debug log
		// fmt.Printf("Event: %s - %s\n", internalEvent.EventName(), string(internalEvent.EventData()))
	}

	return out, nil
}

func toEventData(ev domain.DomainEvent) kurrentdb.EventData {
	// Serialize the event to JSON
	data, err := json.Marshal(ev)
	if err != nil {
		// Fallback to empty data if serialization fails
		data = []byte("{}")
	}

	return kurrentdb.EventData{
		EventID:     ev.EventID(),
		Data:        data,
		EventType:   ev.EventName(),
		ContentType: kurrentdb.ContentTypeJson,
		Metadata:    buildMetadata(ev),
	}
}

func buildMetadata(ev domain.DomainEvent) []byte {
	version := ev.EventVersion()
	if version <= 0 {
		return nil
	}

	meta := eventMetadata{Version: version}
	data, err := json.Marshal(meta)
	if err != nil {
		return nil
	}
	return data
}

func extractVersion(raw []byte) int {
	if len(raw) == 0 {
		return 0
	}
	var meta eventMetadata
	if err := json.Unmarshal(raw, &meta); err != nil {
		return 0
	}
	return meta.Version
}
