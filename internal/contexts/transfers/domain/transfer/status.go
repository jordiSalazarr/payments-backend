package transfer

// Status is a value object representing the transfer lifecycle state
type Status string

const (
	StatusCreated   Status = "CREATED"
	StatusPending   Status = "PENDING"
	StatusCompleted Status = "COMPLETED"
	StatusFailed    Status = "FAILED"
)

// String returns the string representation
func (s Status) String() string {
	return string(s)
}

// IsCreated checks if the status is CREATED
func (s Status) IsCreated() bool {
	return s == StatusCreated
}

// IsPending checks if the status is PENDING
func (s Status) IsPending() bool {
	return s == StatusPending
}

// IsCompleted checks if the status is COMPLETED
func (s Status) IsCompleted() bool {
	return s == StatusCompleted
}

// IsFailed checks if the status is FAILED
func (s Status) IsFailed() bool {
	return s == StatusFailed
}

// CanComplete checks if the transfer can be marked as completed
func (s Status) CanComplete() bool {
	return s == StatusCreated || s == StatusPending
}
