package cmd

import (
	"fmt"
	"strconv"

	"github.com/spf13/cobra"
)

var rmCmd = &cobra.Command{
	Use:   "rm [id]",
	Short: "Remove a todo",
	Args:  cobra.ExactArgs(1),
	Run: func(cmd *cobra.Command, args []string) {
		if err := loadTodos(); err != nil {
			fmt.Println("Error loading todos:", err)
			return
		}
		id, err := strconv.Atoi(args[0])
		if err != nil {
			fmt.Println("Invalid ID")
			return
		}
		newTodos := []Todo{}
		found := false
		for _, t := range todos {
			if t.ID == id {
				found = true
				continue
			}
			newTodos = append(newTodos, t)
		}
		if found {
			todos = newTodos
			if err := saveTodos(); err != nil {
				fmt.Println("Error saving todos:", err)
				return
			}
			fmt.Printf("Removed %d\n", id)
		} else {
			fmt.Printf("Todo with id %d not found\n", id)
		}
	},
}

func init() {
	rootCmd.AddCommand(rmCmd)
}
