package main

import (
	"context"
	"io/ioutil"
	"log"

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
		} `yaml:"temporal"`
	}
	var cfg Config
	configData, err := ioutil.ReadFile("config.yaml")
	if err != nil {
		log.Fatalln("Unable to read config.yaml", err)
	}
	err = yaml.Unmarshal(configData, &cfg)
	if err != nil {
		log.Fatalln("Unable to parse config.yaml", err)
	}
	c, err := client.Dial(client.Options{
		HostPort: cfg.Temporal.HostPort,
	})
	if err != nil {
		log.Fatalln("Unable to create client", err)
	}
	defer c.Close()

	workflowOptions := client.StartWorkflowOptions{
		ID:        "sample-workflow",
		TaskQueue: "sample-task-queue",
	}

	name := cfg.Temporal.WorkflowName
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
