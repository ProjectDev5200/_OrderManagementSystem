package repo_test

import (
	"context"
	"ordermanagement/internal/domain"
	"ordermanagement/internal/repo"
	"testing"
)

func TestOrderRepo_Retrieve_Success(t *testing.T) {
	r := repo.NewOrderRepo()

	order, err := r.Retrieve(context.Background(), "order-1")

	if err != nil {
		t.Fatalf("expected no error, got %v", err)
	}
	if order == nil {
		t.Fatal("expected order, got nil")
	}
}

func TestOrderRepo_UpdateMut_ReturnsCorrectMutation(t *testing.T) {
	r := repo.NewOrderRepo()
	order := domain.NewOrder("order-1", "customer-1", 100)

	mut := r.UpdateMut(order)

	if mut.Table != "orders" {
		t.Errorf("expected table 'orders', got %s", mut.Table)
	}
	if mut.Action != "update" {
		t.Errorf("expected action 'update', got %s", mut.Action)
	}
}

func TestOrderRepo_OutboxMuts_GeneratesMutations(t *testing.T) {
	r := repo.NewOrderRepo()
	order := domain.NewOrder("order-1", "customer-1", 100)
	order.Events.Raise(domain.OrderCompletedEvent{OrderID: "order-1"})

	muts := r.OutboxMuts(order)

	if len(muts) != 1 {
		t.Errorf("expected 1 mutation, got %d", len(muts))
	}
	if muts[0].Table != "outbox" {
		t.Errorf("expected table 'outbox', got %s", muts[0].Table)
	}
}
