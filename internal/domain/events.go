package domain

import "time"

type OrderCompletedEvent struct {
	OrderID     string
	CustomerID  string
	TotalAmount int64
	CompletedAt time.Time
}

func (e OrderCompletedEvent) EventType() string {
	return "OrderCompleted"
}
