package workflows

import (
	"errors"
	"testing"

	"github.com/stretchr/testify/mock"
	"github.com/stretchr/testify/require"
	"go.temporal.io/sdk/testsuite"
)

// Use OrderRequest from order.go

func TestOrderWorkflow_BasicFlow(t *testing.T) {
	testSuite := &testsuite.WorkflowTestSuite{}
	env := testSuite.NewTestWorkflowEnvironment()

	// Register activities before mocking
	env.RegisterActivity(ValidateOrder)
	env.RegisterActivity(ProcessPayment)
	env.RegisterActivity(ShipOrder)

	// Mock activities using string names
	env.OnActivity("ValidateOrder", mock.Anything, mock.Anything).Return(true, nil)
	env.OnActivity("ProcessPayment", mock.Anything, mock.Anything).Return(nil)
	env.OnActivity("ShipOrder", mock.Anything, mock.Anything).Return(nil)

	env.ExecuteWorkflow(OrderWorkflow, OrderRequest{ID: "123", Amount: 100})

	require.True(t, env.IsWorkflowCompleted())
	require.NoError(t, env.GetWorkflowError())
}

func TestValidateOrder_TableDriven(t *testing.T) {
	testSuite := &testsuite.WorkflowTestSuite{}
	env := testSuite.NewTestActivityEnvironment()
	env.RegisterActivity(ValidateOrder)

	testCases := []struct {
		name          string
		order         OrderRequest
		expectedError bool
		errorContains string
	}{
		{
			name:          "valid order",
			order:         OrderRequest{ID: "123", Amount: 100, CustomerID: "cust1"},
			expectedError: false,
		},
		{
			name:          "missing customer ID",
			order:         OrderRequest{ID: "123", Amount: 100},
			expectedError: true,
			errorContains: "customer ID required",
		},
		{
			name:          "negative amount",
			order:         OrderRequest{ID: "123", Amount: -10, CustomerID: "cust1"},
			expectedError: true,
			errorContains: "amount must be positive",
		},
	}

	for _, tc := range testCases {
		t.Run(tc.name, func(t *testing.T) {
			val, err := env.ExecuteActivity(ValidateOrder, tc.order)

			if tc.expectedError {
				require.Error(t, err)
				require.Contains(t, err.Error(), tc.errorContains)
			} else {
				require.NoError(t, err)
				var result bool
				err = val.Get(&result)
				require.NoError(t, err)
				require.True(t, result)
			}
		})
	}
}

func TestOrderWorkflow_PaymentFailureRetry(t *testing.T) {
	testSuite := &testsuite.WorkflowTestSuite{}
	env := testSuite.NewTestWorkflowEnvironment()

	// Register activities before mocking
	env.RegisterActivity(ValidateOrder)
	env.RegisterActivity(ProcessPayment)
	env.RegisterActivity(ShipOrder)

	// First call fails, second succeeds
	env.OnActivity("ValidateOrder", mock.Anything, mock.Anything).Return(true, nil)
	env.OnActivity("ProcessPayment", mock.Anything, mock.Anything).Return(errors.New("payment failed")).Once()
	env.OnActivity("ProcessPayment", mock.Anything, mock.Anything).Return(nil).Once()
	env.OnActivity("ShipOrder", mock.Anything, mock.Anything).Return(nil)

	env.ExecuteWorkflow(OrderWorkflow, OrderRequest{ID: "123", Amount: 100})

	require.True(t, env.IsWorkflowCompleted())
	require.NoError(t, env.GetWorkflowError())

	// Verify activity was called twice (retry happened)
	env.AssertExpectations(t)
}
