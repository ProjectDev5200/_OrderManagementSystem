package domain

import "time"

// OrderCompletedEvent is raised when an order is completed.
type OrderCompletedEvent struct {
	OrderID     string
	CustomerID  string
	TotalAmount int64
	CompletedAt time.Time
}

// EventType returns the event type identifier.
func (e OrderCompletedEvent) EventType() string {
	return "OrderCompleted"
}
