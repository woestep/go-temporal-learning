package main

/* -- I changed 'c' to 'temporalClient' for clarity -- */
/*
1. Program starts
2. Connect to Temporal server (localhost:7233)
3. Create worker listening to "sample-WoE-task-queue"
4. Register SampleWorkflow and SampleActivity functions
5. Start worker (blocks here - runs forever)
6. Worker polls server for tasks
7. When task arrives:
   - If workflow task → execute SampleWorkflow
   - If activity task → execute SampleActivity
8. Continue until Ctrl+C pressed
9. Graceful shutdown
10. Close connection and exit
*/

import (
	"log"
	"os"

	"gopkg.in/yaml.v2"

	"temporal-go/workflows"

	"go.temporal.io/sdk/client"
	"go.temporal.io/sdk/worker"
)

func main() {
	// Load config
	type Config struct {
		Temporal struct {
			HostPort  string `yaml:"hostport"`
			TaskQueue string `yaml:"task_queue"`
		} `yaml:"temporal"`
	}
	var cfg Config
	configData, err := os.ReadFile("config.yaml")
	if err != nil {
		log.Fatalln("Unable to read config.yaml", err)
	}
	err = yaml.Unmarshal(configData, &cfg)
	if err != nil {
		log.Fatalln("Unable to parse config.yaml", err)
	}
	temporalClient, err := client.Dial(client.Options{
		HostPort: cfg.Temporal.HostPort,
	})
	if err != nil {
		log.Fatalln("Unable to create client", err)
	}
	defer temporalClient.Close()

	// Create a worker
	w := worker.New(temporalClient, cfg.Temporal.TaskQueue, worker.Options{})

	// Register workflow and activity
	w.RegisterWorkflow(workflows.SampleWorkflow)
	w.RegisterActivity(workflows.SampleActivity)

	// Start listening to the task queue
	err = w.Run(worker.InterruptCh())
	if err != nil {
		log.Fatalln("Unable to start worker", err)
	}
}
