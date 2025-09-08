package workflows

import (
	"context"
	"fmt"
	"time"

	"go.temporal.io/sdk/workflow"
)

type OrderRequest struct {
	// Add fields as needed
	ID         string
	CustomerID string
	Amount     int
}

func OrderWorkflow(ctx workflow.Context, req OrderRequest) error {
	ctx = workflow.WithActivityOptions(ctx, workflow.ActivityOptions{
		StartToCloseTimeout: time.Minute,
	})

	var valid bool
	err := workflow.ExecuteActivity(ctx, ValidateOrder, req).Get(ctx, &valid)
	if err != nil {
		return err
	}
	if !valid {
		return fmt.Errorf("order validation failed")
	}

	err = workflow.ExecuteActivity(ctx, ProcessPayment, req).Get(ctx, nil)
	if err != nil {
		return err
	}

	return workflow.ExecuteActivity(ctx, ShipOrder, req).Get(ctx, nil)
}

func ValidateOrder(ctx context.Context, req OrderRequest) (bool, error) {
	if req.CustomerID == "" {
		return false, fmt.Errorf("customer ID required")
	}
	if req.Amount <= 0 {
		return false, fmt.Errorf("amount must be positive")
	}
	return true, nil
}

func ProcessPayment(ctx context.Context, req OrderRequest) error {
	return nil
}

func ShipOrder(ctx context.Context, req OrderRequest) error {
	return nil
}
