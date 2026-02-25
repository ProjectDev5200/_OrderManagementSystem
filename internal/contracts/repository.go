// Package contracts defines repository interfaces and data structures.
package contracts

import (
	"context"
	"ordermanagement/internal/domain"
)

// Mutation represents a database operation.
type Mutation struct {
	Table  string
	Action string
	Data   interface{}
}

// OrderRepository defines operations for order persistence.
type OrderRepository interface {
	Retrieve(ctx context.Context, id domain.OrderID) (*domain.Order, error)
	UpdateMut(order *domain.Order) *Mutation
	OutboxMuts(order *domain.Order) []*Mutation
}

// Plan contains a sequence of mutations to execute.
type Plan struct {
	Mutations []*Mutation
}

// Add appends a mutation to the plan.
func (p *Plan) Add(mut *Mutation) {
	p.Mutations = append(p.Mutations, mut)
}

// AddAll appends multiple mutations to the plan.
func (p *Plan) AddAll(muts []*Mutation) {
	p.Mutations = append(p.Mutations, muts...)
}
