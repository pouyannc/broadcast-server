package main

import (
	"fmt"
	"log"
	"net/http"
	"slices"

	"github.com/gorilla/websocket"
)

var upgrader = websocket.Upgrader{
	ReadBufferSize:  1024,
	WriteBufferSize: 1024,
}

type clientConnection struct {
	username string
	conn     *websocket.Conn
}

type messageLog struct {
	username string
	message  string
}

var allClientConnections []clientConnection
var messageHistory []messageLog

func handleConnect(w http.ResponseWriter, r *http.Request) {
	reqHeader := r.Header
	username := reqHeader.Get("X-Username")
	conn, err := upgrader.Upgrade(w, r, nil)
	if err != nil {
		log.Println(err)
		return
	}
	defer conn.Close()
	log.Printf("Connection from %s at addr: %v\n", username, conn.RemoteAddr())

	connectionNotice := fmt.Sprintf("~~ %s entered the server. ~~", username)
	err = writeTextToAllConnections([]byte(connectionNotice))
	if err != nil {
		log.Println(err)
	}

	allClientConnections = append(allClientConnections, clientConnection{username: username, conn: conn})
	log.Println("Current number of connected clients: ", len(allClientConnections))

	for _, m := range messageHistory {
		err = conn.WriteMessage(websocket.TextMessage, fmt.Appendf(nil, "%s: %s", m.username, string(m.message)))
		if err != nil {
			log.Println(err)
		}
	}

	for {
		messageType, message, err := conn.ReadMessage()
		if err != nil {
			allClientConnections = removeConn(conn)
			disconnectionNotice := fmt.Sprintf("~~ %s has left the server. ~~", username)
			writeTextToAllConnections([]byte(disconnectionNotice))
			log.Println("Read error: ", err)
			return
		}
		if messageType == websocket.BinaryMessage {
			err = conn.WriteMessage(websocket.TextMessage, []byte("server doesn't support binary messages"))
			if err != nil {
				log.Println(err)
			}
		}
		log.Printf("Recieved message: %s", string(message))

		err = writeTextToAllConnections(fmt.Appendf(nil, "%s: %s", username, string(message)))
		if err != nil {
			log.Println(err)
		}

		messageHistory = append(messageHistory, messageLog{
			username: username,
			message:  string(message),
		})
	}
}

func writeTextToAllConnections(message []byte) error {
	for _, c := range allClientConnections {
		err := c.conn.WriteMessage(websocket.TextMessage, message)
		if err != nil {
			return err
		}
	}

	return nil
}

func removeConn(conn *websocket.Conn) []clientConnection {
	for i, connection := range allClientConnections {
		if connection.conn == conn {
			return slices.Delete(allClientConnections, i, i+1)
		}
	}

	return allClientConnections
}
