package main

import (
	"flag"
	"fmt"
	"os"

	"github.com/todosk/internal/config"
)

func main() {
	fmt.Println("=================== TODOSK ===================")

	if len(os.Args) <= 1 {
		ShowHelp()
		fmt.Println("terminated.")
		return
	}

	addFg := flag.String("add", "", "task -add or --add <TASK>		adding new tasks")
	deleteFg := flag.String("delete", "", "task -delete or --delete <ID>		deleting the tasks using by IDs")
	doneFg := flag.Int("done", 0, "task -done or --done <ID>		make the task done")

	flag.Parse()

	switch os.Args[1] {
	case "-add", "--add":
		config.AddTask(*addFg)
	case "list":
		config.ListTasks()
	case "-delete", "--delete":
		config.DeleteTask(*deleteFg)
	case "-done", "--done":
		config.DoneTask(*doneFg)
	default:
		fmt.Println("invalid flag provided.\n")
		ShowHelp()
	}
}

func ShowHelp() {
	fmt.Println(`Usage: 

  description : task <FLAG> <ACTION> 

  flags:
	add
	done
	list
  	delete
	`)
}
