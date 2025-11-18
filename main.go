package main

import (
	"fmt"
	"log"
	"net/http"
	"os"

	tea "github.com/charmbracelet/bubbletea"
)

func main() {
	args := os.Args[1:]

	if len(args) < 1 {
		fmt.Println("No arguments given, run the help command for usage details.")
		return
	}

	if args[0] == "help" {
		fmt.Println(helpOutput())
	}

	if args[0] == "connect" {
		if len(args) < 2 {
			fmt.Println("Required username argument missing, run the help command for usage details.")
			return
		}
		if _, err := tea.NewProgram(model{username: args[1]}).Run(); err != nil {
			fmt.Printf("Oops, there was an error: %v\n", err)
			os.Exit(1)
		}
	}

	if args[0] == "start" {
		http.HandleFunc("/ws", handleConnect)

		addr := ":8080"
		log.Printf("Starting WebSocket server on http://localhost%s/ws", addr)
		err := http.ListenAndServe(addr, nil)
		if err != nil {
			log.Fatalf("Server failed to start: %v", err)
		}
	}
}
