package main

import (
	"fmt"
	"log"

	"github.com/gorilla/websocket"
)

func connectServer(url string) {
	dialer := websocket.DefaultDialer

	conn, _, err := dialer.Dial(url, nil)
	if err != nil {
		log.Println(err)
		return
	}
	defer conn.Close()

	done := make(chan struct{})
	go func() {
		defer close(done)
		for {
			_, message, err := conn.ReadMessage()
			if err != nil {
				log.Println(err)
				return
			}
			fmt.Printf("%s\n", string(message))
		}
	}()

	for {
		select {
		case <-done:
			return
		case m := <-messageC:
			err := conn.WriteMessage(websocket.TextMessage, []byte(m))
			if err != nil {
				log.Println(err)
				return
			}
		}
	}
}
