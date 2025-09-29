/*
Copyright © 2025 NAME HERE <EMAIL ADDRESS>
*/
package cmd

import (
	"fmt"
	"todo-list/internal/tasks"

	// "todo-list/internal/tasks"

	"github.com/spf13/cobra"
)

var priority int
var dueDate string

// addCmd represents the add command
var addCmd = &cobra.Command{
	Use:   "add",
	Short: "Add a new task.",
	Long:  "Add a new task to the task list by providing the title.",
	Run: func(cmd *cobra.Command, args []string) {
		if len(args) != 1 {
			fmt.Printf("Invalid number of arguments. Expected 1 argument got %d", len(args))
			return
		}
		title := args[0]
		tasks.AddTask(title, priority, dueDate)
	},
}

func init() {
	rootCmd.AddCommand(addCmd)

	// Here you will define your flags and configuration settings.

	// Cobra supports Persistent Flags which will work for this command
	// and all subcommands, e.g.:
	// addCmd.PersistentFlags().String("foo", "", "A help for foo")

	// Cobra supports local flags which will only run when this command
	// is called directly, e.g.:
	addCmd.Flags().IntVarP(&priority, "priority", "p", 1, "Set priority for a task (1, 2, 3...). Defaults to 1")
	addCmd.Flags().StringVarP(&dueDate, "dueDate", "d", "", "Set the due date for a task. Format yyyy-mm-ddThh:mm:ss")
}
