/*
Copyright © 2025 NAME HERE <EMAIL ADDRESS>
*/
package cmd

import (
	"fmt"
	"strconv"
	"todo-list/internal/tasks"

	"github.com/spf13/cobra"
)

var updatePriority int
var updateTitle string
var updateDueDate string

// updateCmd represents the update command
var updateCmd = &cobra.Command{
	Use:   "update",
	Short: "Update task details",
	Long:  "Update the title, priority, or due date for the specified task",
	Run: func(cmd *cobra.Command, args []string) {
		if len(args) != 1 {
			fmt.Printf("Invalid number of arguments. Expected 1 argument got %d", len(args))
			return
		}

		// Convert user input to integer
		taskNumber, err := strconv.Atoi(args[0])
		if err != nil {
			fmt.Print("Please provide the number of the task you would like to delete")
			return
		}

		// Check if task was updated successfullt
		if err := tasks.UpdateTask(taskNumber, updateTitle, updatePriority, updateDueDate); err != nil {
			fmt.Print("Failed to save updated task list")
		}
	},
}

func init() {
	rootCmd.AddCommand(updateCmd)

	// Here you will define your flags and configuration settings.

	// Cobra supports Persistent Flags which will work for this command
	// and all subcommands, e.g.:
	// updateCmd.PersistentFlags().String("foo", "", "A help for foo")

	// Cobra supports local flags which will only run when this command
	// is called directly, e.g.:
	// updateCmd.Flags().BoolP("toggle", "t", false, "Help message for toggle")
	updateCmd.Flags().IntVarP(&updatePriority, "priority", "p", 0, "Update the priority for a task (1, 2, 3...).")
	updateCmd.Flags().StringVarP(&updateDueDate, "dueDate", "d", "", "Update the due date for a task. Format yyyy-mm-ddThh:mm:ss")
	updateCmd.Flags().StringVarP(&updateTitle, "title", "t", "", "Update the title for a task. ")
}
