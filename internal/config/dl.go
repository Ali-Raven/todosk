package config

import (
	"fmt"
	"log"

	"github.com/todosk/internal/helper"
)

func DeleteTask(value string) {
	// fetching tasks
	tasks, err := helper.LoadingExistingTasks()
	if err != nil {
		log.Fatalf("Error : fetching the tasks failed : %v", err)
	}

	for _, t := range tasks.TASKS {
		if value == t.ID {
			fmt.Println(t.ID, t.NAME, t.STATE, t.DATE)
		}
	}
}
