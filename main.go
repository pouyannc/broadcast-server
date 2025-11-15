package main

import (
	"bufio"
	"fmt"
	"log"
	"net/http"
	"os"
	"strings"

	"github.com/gorilla/websocket"
)

var allClientConnections []*websocket.Conn

func main() {

	args := os.Args[1:]

	if len(args) < 1 {
		fmt.Println("No arguments given, run 'broadcast-server help' for usage details.")
		return
	}

	if args[0] == "connect" {
		go connectServer("ws://localhost:8080/ws")

		reader := bufio.NewReader(os.Stdin)
		fmt.Println("Connected to broadcast server.\n Type a message to broadcast (type 'exit' to disconnect):")

		for {
			fmt.Print("> ")
			input, _ := reader.ReadString('\n')
			input = strings.TrimSpace(input)

			messageServer(input)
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
