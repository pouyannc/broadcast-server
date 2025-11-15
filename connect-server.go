package main

import (
	"log"

	tea "github.com/charmbracelet/bubbletea"
	"github.com/gorilla/websocket"
)

func connectServer() tea.Msg {
	serverUrl := "ws://localhost:8080/ws"

	dialer := websocket.DefaultDialer

	var conn serverConn
	conn, _, err := dialer.Dial(serverUrl, nil)
	if err != nil {
		log.Println(err)
		return serverData{err: err}
	}

	return conn
}
