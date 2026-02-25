package complete_order

import (
	"context"
	"ordermanagement/contracts"
	"ordermanagement/domain"
	"time"
)

type Request struct {
	OrderID domain.OrderID
}

type Interactor struct {
	repo contracts.OrderRepository
}

func NewInteractor(repo contracts.OrderRepository) *Interactor {
	return &Interactor{repo: repo}
}

func (uc *Interactor) Execute(ctx context.Context, req *Request) (*contracts.Plan, error) {
	order, err := uc.repo.Retrieve(ctx, req.OrderID)
	if err != nil {
		return nil, err
	}

	if err := order.Complete(time.Now()); err != nil {
		return nil, err
	}

	plan := &contracts.Plan{}
	plan.Add(uc.repo.UpdateMut(order))
	plan.AddAll(uc.repo.OutboxMuts(order))

	return plan, nil
}
