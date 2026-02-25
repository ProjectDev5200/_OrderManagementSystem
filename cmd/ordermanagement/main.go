package main

import (
	"context"
	"fmt"
	"ordermanagement/internal/repo"
	"ordermanagement/internal/usecases/complete_order"
)

func main() {
	fmt.Println("Order Management System")

	repo := repo.NewOrderRepo()
	interactor := complete_order.NewInteractor(repo)

	req := &complete_order.Request{OrderID: "order-123"}
	plan, err := interactor.Execute(context.Background(), req)

	if err != nil {
		fmt.Printf("Error: %v\n", err)
		return
	}

	fmt.Printf("Plan created with %d mutations\n", len(plan.Mutations))
	for i, mut := range plan.Mutations {
		fmt.Printf("  Mutation %d: %s %s\n", i+1, mut.Action, mut.Table)
	}
}
