package activities

import (
	"testing"

	"github.com/stretchr/testify/require"
	"go.temporal.io/sdk/testsuite"
)

func TestGetIP_Success(t *testing.T) {
	testSuite := &testsuite.WorkflowTestSuite{}
	env := testSuite.NewTestActivityEnvironment()

	// Register the activity (doesn't exist yet)
	env.RegisterActivity(GetIP)

	// Execute and assert
	val, err := env.ExecuteActivity(GetIP)
	require.NoError(t, err)

	var result string
	err = val.Get(&result)
	require.NoError(t, err)
	require.NotEmpty(t, result)
	require.Contains(t, result, ".") // Basic IP format check
}
