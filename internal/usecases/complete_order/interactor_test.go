package complete_order_test

import (
	"context"
	"errors"
	"ordermanagement/internal/contracts"
	"ordermanagement/internal/domain"
	apperrors "ordermanagement/internal/errors"
	"ordermanagement/internal/usecases/complete_order"
	"testing"
	"time"
)

type mockRepo struct {
	order *domain.Order
	err   error
}

func (m *mockRepo) Retrieve(ctx context.Context, id domain.OrderID) (*domain.Order, error) {
	if m.err != nil {
		return nil, m.err
	}
	return m.order, nil
}

func (m *mockRepo) UpdateMut(order *domain.Order) *contracts.Mutation {
	return &contracts.Mutation{Table: "orders", Action: "update", Data: order}
}

func (m *mockRepo) OutboxMuts(order *domain.Order) []*contracts.Mutation {
	return []*contracts.Mutation{{Table: "outbox", Action: "insert", Data: nil}}
}

func TestInteractor_Execute_Success(t *testing.T) {
	order := domain.NewOrder("order-1", "customer-1", 100)
	repo := &mockRepo{order: order}
	interactor := complete_order.NewInteractor(repo)

	req := &complete_order.Request{OrderID: "order-1"}
	plan, err := interactor.Execute(context.Background(), req)

	if err != nil {
		t.Fatalf("expected no error, got %v", err)
	}
	if len(plan.Mutations) != 2 {
		t.Errorf("expected 2 mutations, got %d", len(plan.Mutations))
	}
}

func TestInteractor_Execute_RetrieveError(t *testing.T) {
	repo := &mockRepo{err: apperrors.ErrOrderNotFound}
	interactor := complete_order.NewInteractor(repo)

	req := &complete_order.Request{OrderID: "order-1"}
	_, err := interactor.Execute(context.Background(), req)

	if err == nil {
		t.Fatal("expected error, got nil")
	}
	if !errors.Is(err, apperrors.ErrOrderNotFound) {
		t.Errorf("expected ErrOrderNotFound, got %v", err)
	}
}

func TestInteractor_Execute_AlreadyCompleted(t *testing.T) {
	order := domain.NewOrder("order-1", "customer-1", 100)
	_ = order.Complete(time.Now())
	repo := &mockRepo{order: order}
	interactor := complete_order.NewInteractor(repo)

	req := &complete_order.Request{OrderID: "order-1"}
	_, err := interactor.Execute(context.Background(), req)

	if err == nil {
		t.Fatal("expected error, got nil")
	}
	if !errors.Is(err, apperrors.ErrOrderAlreadyCompleted) {
		t.Errorf("expected ErrOrderAlreadyCompleted, got %v", err)
	}
}
