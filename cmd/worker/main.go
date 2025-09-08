package main

import (
	"io/ioutil"
	"log"

	"gopkg.in/yaml.v2"

	"temporal-go/workflows"

	"go.temporal.io/sdk/client"
	"go.temporal.io/sdk/worker"
)

func main() {
	// Load config
	type Config struct {
		Temporal struct {
			HostPort string `yaml:"hostport"`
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
