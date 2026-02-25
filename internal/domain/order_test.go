package domain_test

import (
	"ordermanagement/internal/domain"
	apperrors "ordermanagement/internal/errors"
	"testing"
	"time"
)

func TestOrder_Complete_Success(t *testing.T) {
	order := domain.NewOrder("order-1", "customer-1", 100)
	now := time.Now()

	err := order.Complete(now)

	if err != nil {
		t.Fatalf("expected no error, got %v", err)
	}
	if order.Status() != domain.StatusCompleted {
		t.Errorf("expected status %s, got %s", domain.StatusCompleted, order.Status())
	}
	if order.CompletedAt() == nil {
		t.Error("expected completedAt to be set")
	}
	if !order.Changes.IsChanged("status") {
		t.Error("expected status to be tracked as changed")
	}
	if len(order.Events.Events()) != 1 {
		t.Errorf("expected 1 event, got %d", len(order.Events.Events()))
	}
}

func TestOrder_Complete_AlreadyCompleted(t *testing.T) {
	order := domain.NewOrder("order-1", "customer-1", 100)
	_ = order.Complete(time.Now())

	err := order.Complete(time.Now())

	if err != apperrors.ErrOrderAlreadyCompleted {
		t.Errorf("expected ErrOrderAlreadyCompleted, got %v", err)
	}
}

func TestOrder_Getters(t *testing.T) {
	tests := []struct {
		name     string
		id       domain.OrderID
		customer domain.CustomerID
		amount   int64
	}{
		{"ValidOrder", "order-1", "customer-1", 100},
		{"LargeAmount", "order-2", "customer-2", 999999},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			order := domain.NewOrder(tt.id, tt.customer, tt.amount)

			if order.ID() != tt.id {
				t.Errorf("expected ID %s, got %s", tt.id, order.ID())
			}
			if order.CustomerID() != tt.customer {
				t.Errorf("expected CustomerID %s, got %s", tt.customer, order.CustomerID())
			}
			if order.TotalAmount() != tt.amount {
				t.Errorf("expected TotalAmount %d, got %d", tt.amount, order.TotalAmount())
			}
			if order.Status() != domain.StatusPending {
				t.Errorf("expected status %s, got %s", domain.StatusPending, order.Status())
			}
		})
	}
}
