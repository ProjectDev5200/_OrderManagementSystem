// Package domain contains core business entities and logic.
package domain

import (
	"time"

	apperrors "ordermanagement/internal/errors"
)

// OrderID uniquely identifies an order.
type OrderID string

// CustomerID uniquely identifies a customer.
type CustomerID string

// OrderStatus represents the current state of an order.
type OrderStatus string

const (
	StatusPending   OrderStatus = "pending"
	StatusCompleted OrderStatus = "completed"
)

// ChangeTracker tracks which fields have been modified.
type ChangeTracker struct {
	changed map[string]bool
}

// Track marks a field as changed.
func (c *ChangeTracker) Track(field string) {
	if c.changed == nil {
		c.changed = make(map[string]bool)
	}
	c.changed[field] = true
}

// IsChanged returns true if the field has been modified.
func (c *ChangeTracker) IsChanged(field string) bool {
	return c.changed[field]
}

// Order represents a customer order aggregate.
type Order struct {
	id          OrderID
	customerID  CustomerID
	totalAmount int64
	status      OrderStatus
	completedAt *time.Time

	Changes ChangeTracker
	Events  EventRaiser
}

// NewOrder creates a new order in pending status.
func NewOrder(id OrderID, customerID CustomerID, totalAmount int64) *Order {
	return &Order{
		id:          id,
		customerID:  customerID,
		totalAmount: totalAmount,
		status:      StatusPending,
	}
}

// Complete marks the order as completed and raises an event.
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

// ID returns the order identifier.
func (o *Order) ID() OrderID {
	return o.id
}

// CustomerID returns the customer identifier.
func (o *Order) CustomerID() CustomerID {
	return o.customerID
}

// TotalAmount returns the order total in cents.
func (o *Order) TotalAmount() int64 {
	return o.totalAmount
}

// Status returns the current order status.
func (o *Order) Status() OrderStatus {
	return o.status
}

// CompletedAt returns when the order was completed, or nil if pending.
func (o *Order) CompletedAt() *time.Time {
	return o.completedAt
}
