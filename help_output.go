package main

func helpOutput() string {
	return `Usage: ./broadcast-server COMMAND [ARGS]
	
Description:
  Start or connect to a server that broadcasts messages to all connected clients
	
Commands:
  start			Starts the server on localhost, bound to port 8080
  connect		Connect to server as client and access message board
    <username>		Mandatory username argument following the connect command
  help			Show this message and exit.

Examples:
  ./broadcast-server start
  ./broadcast-server connect jesse1
  ./broadcast-server help`
}
