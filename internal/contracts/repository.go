package contracts

import (
	"context"
	"ordermanagement/internal/domain"
)

type Mutation struct {
	Table  string
	Action string
	Data   interface{}
}

type OrderRepository interface {
	Retrieve(ctx context.Context, id domain.OrderID) (*domain.Order, error)
	UpdateMut(order *domain.Order) *Mutation
	OutboxMuts(order *domain.Order) []*Mutation
}

type Plan struct {
	Mutations []*Mutation
}

func (p *Plan) Add(mut *Mutation) {
	p.Mutations = append(p.Mutations, mut)
}

func (p *Plan) AddAll(muts []*Mutation) {
	p.Mutations = append(p.Mutations, muts...)
}
