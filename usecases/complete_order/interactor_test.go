package complete_order

import (
	"context"
	"ordermanagement/contracts"
	"ordermanagement/domain"
	"testing"
)

type mockRepo struct {
	order *domain.Order
}

func (m *mockRepo) Retrieve(ctx context.Context, id domain.OrderID) (*domain.Order, error) {
	return m.order, nil
}

func (m *mockRepo) UpdateMut(order *domain.Order) *contracts.Mutation {
	return &contracts.Mutation{Table: "orders", Action: "update", Data: order}
}

func (m *mockRepo) OutboxMuts(order *domain.Order) []*contracts.Mutation {
	var muts []*contracts.Mutation
	for _, event := range order.Events.Events() {
		muts = append(muts, &contracts.Mutation{Table: "outbox", Action: "insert", Data: event})
	}
	return muts
}

func TestInteractor_Execute(t *testing.T) {
	order := domain.NewOrder("order-1", "customer-1", 10000)
	repo := &mockRepo{order: order}
	interactor := NewInteractor(repo)

	req := &Request{OrderID: "order-1"}
	plan, err := interactor.Execute(context.Background(), req)

	if err != nil {
		t.Fatalf("expected no error, got %v", err)
	}

	if len(plan.Mutations) != 2 {
		t.Fatalf("expected 2 mutations, got %d", len(plan.Mutations))
	}

	if plan.Mutations[0].Table != "orders" {
		t.Errorf("expected first mutation to be orders table")
	}

	if plan.Mutations[1].Table != "outbox" {
		t.Errorf("expected second mutation to be outbox table")
	}
}
