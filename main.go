package main

import (
	"fmt"
	"os"

	tea "github.com/charmbracelet/bubbletea"
	"github.com/mhbidhan/lazycurl/screen"
	"github.com/mhbidhan/lazycurl/store"
)

func main() {
	db := store.InitDB()
	persist := store.NewDBStore(db)
	temp, err := store.NewMemoryStore()
	if err != nil {
		fmt.Printf("failed to initialize memory store: %v\n", err)
		os.Exit(1)
	}

	root := screen.NewRoot(persist, temp)
	p := tea.NewProgram(root, tea.WithMouseCellMotion())

	if _, err := p.Run(); err != nil {
		fmt.Printf("failed to run program: %v\n", err)
		os.Exit(1)
	}
}
