package main

import (
	"fmt"

	tea "github.com/charmbracelet/bubbletea"
	"github.com/gorilla/websocket"
)

type serverConn *websocket.Conn
type serverData struct {
	message string
	err     error
}

type model struct {
	messages []string
	input    string
	conn     *websocket.Conn
}

func (m model) Init() tea.Cmd {
	return connectServer
}

func (m model) Update(msg tea.Msg) (tea.Model, tea.Cmd) {
	var c tea.Cmd = nil

	switch msg := msg.(type) {
	case serverConn:
		m.conn = msg
	case serverData:
		if msg.err != nil {
			c = tea.Quit
		}
		m.messages = append(m.messages, msg.message)
	case tea.KeyMsg:
		switch msg.Type {
		case tea.KeyEnter:
			if len(m.input) > 0 {
				m.conn.WriteMessage(websocket.TextMessage, []byte(m.input))
				m.input = ""
			}
		case tea.KeyRunes:
			m.input += string(msg.Runes)
		case tea.KeyBackspace:
			if len(m.input) > 0 {
				m.input = m.input[:len(m.input)-1]
			}
		case tea.KeyEsc, tea.KeyCtrlC:
			c = tea.Quit
		}
	}

	return m, c
}

func (m model) View() string {
	s := "Connected to broadcast server. Type a message and hit enter to send. Press esc to quit.\n\n"

	for _, m := range m.messages {
		s += fmt.Sprintf("%s\n", m)
	}

	s += fmt.Sprintf("\n> %s", m.input)
	return s
}
