package shared

import (
	"context"

	"payments.jordilaia.app/internal/shared/domain"
)

type EventStore interface {
	Append(ctx context.Context, streamID string, events []domain.DomainEvent) error
	Load(ctx context.Context, streamID string) ([]domain.DomainEvent, error)
}
