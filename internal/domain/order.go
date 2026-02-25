package domain

import (
	"time"

	apperrors "ordermanagement/internal/errors"
)

type OrderID string
type CustomerID string
type OrderStatus string

const (
	StatusPending   OrderStatus = "pending"
	StatusCompleted OrderStatus = "completed"
)

type ChangeTracker struct {
	changed map[string]bool
}

func (c *ChangeTracker) Track(field string) {
	if c.changed == nil {
		c.changed = make(map[string]bool)
	}
	c.changed[field] = true
}

func (c *ChangeTracker) IsChanged(field string) bool {
	return c.changed[field]
}

type Order struct {
	id          OrderID
	customerID  CustomerID
	totalAmount int64
	status      OrderStatus
	completedAt *time.Time

	Changes ChangeTracker
	Events  EventRaiser
}

func NewOrder(id OrderID, customerID CustomerID, totalAmount int64) *Order {
	return &Order{
		id:          id,
		customerID:  customerID,
		totalAmount: totalAmount,
		status:      StatusPending,
	}
}

func (o *Order) Complete(now time.Time) error {
	if o.status == StatusCompleted {
		return apperrors.ErrOrderAlreadyCompleted
	}

	o.status = StatusCompleted
	o.completedAt = &now
	o.Changes.Track("status")
	o.Changes.Track("completedAt")

	o.Events.Raise(OrderCompletedEvent{
		OrderID:     string(o.id),
		CustomerID:  string(o.customerID),
		TotalAmount: o.totalAmount,
		CompletedAt: now,
	})

	return nil
}

func (o *Order) ID() OrderID {
	return o.id
}

func (o *Order) CustomerID() CustomerID {
	return o.customerID
}

func (o *Order) TotalAmount() int64 {
	return o.totalAmount
}

func (o *Order) Status() OrderStatus {
	return o.status
}

func (o *Order) CompletedAt() *time.Time {
	return o.completedAt
}
