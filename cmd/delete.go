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

// deleteCmd represents the delete command
var deleteCmd = &cobra.Command{
	Use:   "delete",
	Short: "Delete task.",
	Long:  "Delete task by task id",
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

		// Check if task was deleted successfully
		if err := tasks.DeleteTask(taskNumber); err != nil {
			fmt.Print("Failed to save updated task list")
		}
	},
}

func init() {
	rootCmd.AddCommand(deleteCmd)

	// Here you will define your flags and configuration settings.

	// Cobra supports Persistent Flags which will work for this command
	// and all subcommands, e.g.:
	// deleteCmd.PersistentFlags().String("foo", "", "A help for foo")

	// Cobra supports local flags which will only run when this command
	// is called directly, e.g.:
	// deleteCmd.Flags().BoolP("toggle", "t", false, "Help message for toggle")
}
