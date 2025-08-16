package cmd

import (
	"fmt"
	"strings"

	"github.com/spf13/cobra"
)

var addCmd = &cobra.Command{
	Use:   "add [task]",
	Short: "Add a new todo",
	Args:  cobra.MinimumNArgs(1),
	Run: func(cmd *cobra.Command, args []string) {
		if err := loadTodos(); err != nil {
			fmt.Println("Error loading todos:", err)
			return
		}
		title := strings.Join(args, " ")
		todo := Todo{
			ID:    nextID(),
			Title: title,
			Done:  false,
		}
		todos = append(todos, todo)
		if err := saveTodos(); err != nil {
			fmt.Println("Error saving todos:", err)
			return
		}
		fmt.Printf("Added %d: %s\n", todo.ID, todo.Title)
	},
}

func init() {
	rootCmd.AddCommand(addCmd)
}
