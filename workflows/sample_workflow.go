package workflows

import (
	"time"

	"go.temporal.io/sdk/workflow"
)

// SampleWorkflow is a basic example of a Temporal workflow
func SampleWorkflow(ctx workflow.Context, name string) (string, error) {
	options := workflow.ActivityOptions{
		StartToCloseTimeout: time.Second * 5,
	}
	ctx = workflow.WithActivityOptions(ctx, options)

	var result string
	err := workflow.ExecuteActivity(ctx, SampleActivity, name).Get(ctx, &result)
	if err != nil {
		return "", err
	}

	return result, nil
}
