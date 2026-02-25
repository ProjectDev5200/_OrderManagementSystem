// Package repo provides repository implementations.
package repo

import (
	"context"
	"ordermanagement/internal/contracts"
	"ordermanagement/internal/domain"
	"time"
)

// OrderRepo implements order repository operations.
type OrderRepo struct {
	outbox *OutboxRepo
}

// NewOrderRepo creates a new order repository.
func NewOrderRepo() *OrderRepo {
	return &OrderRepo{
		outbox: &OutboxRepo{},
	}
}

// Retrieve fetches an order by ID.
func (r *OrderRepo) Retrieve(ctx context.Context, id domain.OrderID) (*domain.Order, error) {
	return domain.NewOrder(id, "customer-456", 50000), nil
}

// UpdateMut creates a mutation to update an order.
func (r *OrderRepo) UpdateMut(order *domain.Order) *contracts.Mutation {
	return &contracts.Mutation{
		Table:  "orders",
		Action: "update",
		Data:   order,
	}
}

// OutboxMuts creates mutations for order events.
func (r *OrderRepo) OutboxMuts(order *domain.Order) []*contracts.Mutation {
	return r.outbox.OutboxMuts(order, time.Now())
}
