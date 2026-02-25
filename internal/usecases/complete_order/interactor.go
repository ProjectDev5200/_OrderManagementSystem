// Package complete_order implements order completion use case.
package complete_order

import (
	"context"
	"ordermanagement/internal/contracts"
	"ordermanagement/internal/domain"
	apperrors "ordermanagement/internal/errors"
	"time"
)

// Request contains parameters for completing an order.
type Request struct {
	OrderID domain.OrderID
}

// Interactor executes the complete order use case.
type Interactor struct {
	repo contracts.OrderRepository
}

// NewInteractor creates a new complete order interactor.
func NewInteractor(repo contracts.OrderRepository) *Interactor {
	return &Interactor{repo: repo}
}

// Execute completes an order and returns a mutation plan.
func (uc *Interactor) Execute(ctx context.Context, req *Request) (*contracts.Plan, error) {
	order, err := uc.repo.Retrieve(ctx, req.OrderID)
	if err != nil {
		return nil, apperrors.Wrap(err, "failed to retrieve order")
	}

	if err := order.Complete(time.Now()); err != nil {
		return nil, apperrors.Wrap(err, "failed to complete order")
	}

	plan := &contracts.Plan{}
	plan.Add(uc.repo.UpdateMut(order))
	plan.AddAll(uc.repo.OutboxMuts(order))

	return plan, nil
}
