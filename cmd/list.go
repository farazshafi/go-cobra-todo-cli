package cmd

import (
	"fmt"

	"github.com/spf13/cobra"
)

var showDone bool

var listCmd = &cobra.Command{
	Use:   "list",
	Short: "List all todos",
	Run: func(cmd *cobra.Command, args []string) {
		if err := loadTodos(); err != nil {
			fmt.Println("Error loading todos:", err)
			return
		}
		if len(todos) == 0 {
			fmt.Println("No todos yet")
			return
		}
		for _, t := range todos {
			if !showDone && t.Done {
				continue
			}
			status := "[ ]"
			if t.Done {
				status = "[x]"
			}
			fmt.Printf("%d %s %s\n", t.ID, status, t.Title)
		}
	},
}

func init() {
	rootCmd.AddCommand(listCmd)
	listCmd.Flags().BoolVar(&showDone, "all", false, "Show completed todos too")
}
