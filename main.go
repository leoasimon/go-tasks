package main

import (
	"os"
)

type Item struct {
	ID     int
	Title  string
	Status string // e.g., "pending", "in-progress", "done"
}

func addItem(name string) {
	// Implementation for adding an item
}

func showUsage() {
}

func main() {
	args := os.Args[1:]

	if len(args) == 0 || args[0] == "help" {
		showUsage()
		return
	}
}
