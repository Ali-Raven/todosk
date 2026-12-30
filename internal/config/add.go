package config

import (
	"encoding/json"
	"fmt"
	"log"
	"os"
	"time"

	"github.com/todosk/internal/helper"
	"github.com/todosk/internal/structure"
)

var state structure.State

func AddTask(value string) {
	fmt.Println("adding task ...")

	// defining state
	state = structure.State{
		0: "in progress",
		1: "pending",
	}

	// creating data directory , data.json file for saving the tasks
	os.MkdirAll(helper.CurrentDir()+"/data", 0o755)

	task := structure.Task{
		ID:    helper.IDGenerator(),
		NAME:  value,
		STATE: state[0],
		DATE:  time.Now().Format("2006-01-02 15:04:05"),
	}

	data, err := DataGathering(task)
	if err != nil {
		log.Fatal(err)
	}
	err = os.WriteFile(helper.CurrentDir()+"/data/data.json", data, 0o644)
	if err != nil {
		log.Fatal(err)
	}

	fmt.Println("task saved successfully.")
}

func DataGathering(task structure.Task) ([]byte, error) {
	// loading existing vms
	tasks, err := helper.LoadingExistingTasks()
	if err != nil {
		fmt.Println(err)
	}

	tasks.TASKS = append(tasks.TASKS, task)

	data, err := json.MarshalIndent(tasks, "", "  ")

	return data, nil
}
