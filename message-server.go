package main

var messageC = make(chan string)

func messageServer(message string) {
	messageC <- message
}
