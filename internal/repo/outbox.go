package repo

import (
	"encoding/json"
	"ordermanagement/internal/contracts"
	"ordermanagement/internal/domain"
	"time"

	"github.com/google/uuid"
)

type OutboxEntry struct {
	ID          string
	EventType   string
	Payload     string
	CreatedAt   time.Time
	ProcessedAt *time.Time
}

type OutboxRepo struct{}

func (r *OutboxRepo) InsertMut(entry OutboxEntry) *contracts.Mutation {
	return &contracts.Mutation{
		Table:  "outbox",
		Action: "insert",
		Data:   entry,
	}
}

func (r *OutboxRepo) OutboxMuts(order *domain.Order, eventTime time.Time) []*contracts.Mutation {
	var muts []*contracts.Mutation
	for _, event := range order.Events.Events() {
		payload, _ := json.Marshal(event)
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
