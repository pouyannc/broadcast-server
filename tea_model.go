package main

import (
	"fmt"

	tea "github.com/charmbracelet/bubbletea"
)

type serverData struct {
	message string
	err     error
}

type model struct {
	messages []string
	input    string
}

func (m model) Init() tea.Cmd {
	return nil
}

func (m model) Update(msg tea.Msg) (tea.Model, tea.Cmd) {
	var c tea.Cmd = nil

	switch msg := msg.(type) {
	case serverData:
		m.messages = append(m.messages, msg.message)
	case tea.KeyMsg:
		switch msg.Type {
		case tea.KeyEnter:
			if len(m.input) > 0 {
				m.input = ""
			}
		case tea.KeyRunes:
			m.input += string(msg.Runes)
		case tea.KeyBackspace:
			if len(m.input) > 0 {
				m.input = m.input[:len(m.input)-1]
			}
		case tea.KeyEsc:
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
