package cmd

import (
	"encoding/json"
	"os"
	"path/filepath"
)

type Todo struct {
	Title string
	ID   int
	Done  bool
}

var todos []Todo

func todosFilePath() (string, error) {
	home, err := os.UserHomeDir()
	if err != nil {
		return " ", err
	}

	return filepath.Join(home, ".todo-cli.json"), nil
}

func loadTodos() error {
	path, err := todosFilePath()
	if err != nil {
		return err
	}

	data, err := os.ReadFile(path)
	if err != nil {
		if os.IsNotExist(err) {
			todos = []Todo{}
			return nil
		}
		return err
	}

	if len(data) == 0 {
		todos = []Todo{}
		return nil
	}
	return json.Unmarshal(data, &todos)
}

func saveTodos() error {
	path, err := todosFilePath()
	if err != nil {
		return err
	}
	data, err := json.MarshalIndent(todos, "", "  ")
	if err != nil {
		return err
	}
	return os.WriteFile(path, data, 0o644)
}

func nextID() int {
	max := 0
	for _, t := range todos {
		if t.ID > max {
			max = t.ID
		}
	}
	return max + 1
}
