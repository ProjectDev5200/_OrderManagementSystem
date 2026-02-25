package repo

import (
	"context"
	"ordermanagement/internal/contracts"
	"ordermanagement/internal/domain"
	"time"
)

type OrderRepo struct {
	outbox *OutboxRepo
}

func NewOrderRepo() *OrderRepo {
	return &OrderRepo{
		outbox: &OutboxRepo{},
	}
}

func (r *OrderRepo) Retrieve(ctx context.Context, id domain.OrderID) (*domain.Order, error) {
	return domain.NewOrder(id, "customer-456", 50000), nil
}

func (r *OrderRepo) UpdateMut(order *domain.Order) *contracts.Mutation {
	return &contracts.Mutation{
		Table:  "orders",
		Action: "update",
		Data:   order,
	}
}

func (r *OrderRepo) OutboxMuts(order *domain.Order) []*contracts.Mutation {
	return r.outbox.OutboxMuts(order, time.Now())
}
