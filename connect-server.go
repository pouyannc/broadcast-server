package main

import (
	"log"
	"net/http"

	tea "github.com/charmbracelet/bubbletea"
	"github.com/gorilla/websocket"
)

func connectServer(username string) tea.Cmd {
	return func() tea.Msg {
		serverUrl := "ws://localhost:8080/ws"

		dialer := websocket.DefaultDialer
		header := http.Header{}
		header.Add("X-Username", username)

		var conn serverConn
		conn, _, err := dialer.Dial(serverUrl, header)

		if err != nil {
			log.Println(err)
			return serverData{err: err}
		}

		return conn
	}
}
