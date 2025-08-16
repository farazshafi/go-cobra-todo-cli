package cmd

import (
	"fmt"
	"strconv"

	"github.com/spf13/cobra"
)

var doneCmd = &cobra.Command{
	Use:   "done [id]",
	Short: "Mark a todo as done",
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
		found := false
		for i := range todos {
			if todos[i].ID == id {
				todos[i].Done = true
				found = true
				break
			}
		}
		if found {
			if err := saveTodos(); err != nil {
				fmt.Println("Error saving todos:", err)
				return
			}
			fmt.Printf("Marked %d done\n", id)
		} else {
			fmt.Printf("Todo with id %d not found\n", id)
		}
	},
}

func init() {
	rootCmd.AddCommand(doneCmd)
}
