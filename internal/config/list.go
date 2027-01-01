package config

import (
	"fmt"
	"log"
	"os"
	"text/tabwriter"

	"github.com/todosk/internal/helper"
)

func ListTasks() {
	// loading stored tasks
	tasks, err := helper.LoadingExistingTasks()
	if err != nil {
		log.Fatalf("Error : fetching the tasks failed : %v", err)
	}

	w := tabwriter.NewWriter(os.Stdout, 0, 0, 3, ' ', 0)

	fmt.Fprintln(w, "ID\tTask Name\tstate\tdate")
	fmt.Fprintln(w, "--\t----\t-----\t----")

	for _, t := range tasks.TASKS {
		fmt.Fprintf(w, "%s\t%s\t%s\t%s\n", t.ID, t.NAME, t.STATE, t.DATE)
	}

	fmt.Println(w.Flush())
}
