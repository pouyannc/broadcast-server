package main

import (
	"fmt"
	"log"
	"net/http"
	"os"
)

func main() {

	args := os.Args[1:]

	if len(args) < 1 {
		fmt.Println("No arguments given, run 'broadcast-server help' for usage details.")
		return
	}

	if args[0] == "connect" {
		connectServer("ws://localhost:8080/ws")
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
