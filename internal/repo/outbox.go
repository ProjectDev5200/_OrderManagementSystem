package repo

import (
	"encoding/json"
	"ordermanagement/internal/contracts"
	"ordermanagement/internal/domain"
	"time"

	"github.com/google/uuid"
)

// OutboxEntry represents a pending event in the outbox table.
type OutboxEntry struct {
	ID          string
	EventType   string
	Payload     string
	CreatedAt   time.Time
	ProcessedAt *time.Time
}

// OutboxRepo manages outbox entries.
type OutboxRepo struct{}

// InsertMut creates a mutation to insert an outbox entry.
func (r *OutboxRepo) InsertMut(entry OutboxEntry) *contracts.Mutation {
	return &contracts.Mutation{
		Table:  "outbox",
		Action: "insert",
		Data:   entry,
	}
}

// OutboxMuts creates mutations for all domain events.
func (r *OutboxRepo) OutboxMuts(order *domain.Order, eventTime time.Time) []*contracts.Mutation {
	var muts []*contracts.Mutation
	for _, event := range order.Events.Events() {
		payload, err := json.Marshal(event)
		if err != nil {
			// Skip events that cannot be marshaled
			continue
		}
		entry := OutboxEntry{
			ID:        uuid.New().String(),
			EventType: event.EventType(),
			Payload:   string(payload),
			CreatedAt: eventTime,
		}
		muts = append(muts, r.InsertMut(entry))
	}
	return muts
}
