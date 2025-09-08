package main

import (
	"log"

	"temporal-go/workflows"

	"go.temporal.io/sdk/client"
	"go.temporal.io/sdk/worker"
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

	// Create a worker
	w := worker.New(c, "sample-task-queue", worker.Options{})

	// Register workflow and activity
	w.RegisterWorkflow(workflows.SampleWorkflow)
	w.RegisterActivity(workflows.SampleActivity)

	// Start listening to the task queue
	err = w.Run(worker.InterruptCh())
	if err != nil {
		log.Fatalln("Unable to start worker", err)
	}
}
