package main

/* changed 'c' to 'temporalClient' for clarity */
/*
1. Program starts
2. Load config.yaml file
3. Parse YAML into Go struct
4. Connect to Temporal server
5. Configure workflow options (ID, task queue)
6. Start workflow execution with parameter
7. Wait for workflow to complete (blocking)
8. Print the result
9. Exit program
*/

import (
	"context"
	"log"
	"os"

	"gopkg.in/yaml.v2"

	"temporal-go/workflows"

	"go.temporal.io/sdk/client"
)

func main() {
	// Load config
	type Config struct {
		Temporal struct {
			HostPort     string `yaml:"hostport"`
			WorkflowName string `yaml:"workflow_name"`
			TaskQueue    string `yaml:"task_queue"`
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

	workflowOptions := client.StartWorkflowOptions{
		ID:        "sample-WoE-workflow",
		TaskQueue: cfg.Temporal.TaskQueue,
	}

	name := cfg.Temporal.WorkflowName                                                                                // "Temporal" from the config file
	we, err := temporalClient.ExecuteWorkflow(context.Background(), workflowOptions, workflows.SampleWorkflow, name) // := 'we' is created here as the workflow execution handle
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
