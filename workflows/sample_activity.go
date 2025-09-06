package workflows

import (
	"context"
	"fmt"
)

// SampleActivity is a basic example of a Temporal activity
func SampleActivity(ctx context.Context, name string) (string, error) {
	return fmt.Sprintf("Hello, %s!", name), nil
}
