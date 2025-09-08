package main

import (
	"context"
	"log"

	"temporal-go/workflows"

	"go.temporal.io/sdk/client"
)

func main() {
	// Create the client object with explicit connection options
	c, err := client.Dial(client.Options{
		HostPort: "localhost:7233",
	})
	if err != nil {
		log.Fatalln("Unable to create client", err)
	}
	defer c.Close()

	workflowOptions := client.StartWorkflowOptions{
		ID:        "sample-workflow",
		TaskQueue: "sample-task-queue",
	}

	name := "Temporal"
	we, err := c.ExecuteWorkflow(context.Background(), workflowOptions, workflows.SampleWorkflow, name)
	if err != nil {
		log.Fatalln("Unable to execute workflow", err)
	}

	// Get the results
	var result string
	err = we.Get(context.Background(), &result)
	if err != nil {
		log.Fatalln("Unable get workflow result", err)
	}

	log.Printf("Workflow result: %v\n", result)
}
