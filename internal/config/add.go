package config

import (
	"encoding/json"
	"errors"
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

	data, err := CheckFileExisting(task)
	if err != nil {
		log.Fatal(err)
	}
	// data, err := json.MarshalIndent(task, "", "  ")
	// if err != nil {
	// 	log.Fatal(err)
	// }

	err = os.WriteFile(helper.CurrentDir()+"/data/data.json", data, 0o644)
	if err != nil {
		log.Fatal(err)
	}

	fmt.Println("task saved successfully.")
}

func CheckFileExisting(task structure.Task) ([]byte, error) {
	var tasks []structure.Task

	data, err := os.ReadFile(helper.CurrentDir() + "/data/data.json")
	if err == nil && len(data) > 0 {
		if err := json.Unmarshal(data, &tasks); err != nil {
			return nil, err
		}
	} else if err != nil && !errors.Is(err, os.ErrNotExist) {
		return nil, err
	}

	tasks = append(tasks, task)

	updateData, err := json.MarshalIndent(tasks, "", "  ")
	if err != nil {
		log.Fatal(err)
	}

	return updateData, nil
}
