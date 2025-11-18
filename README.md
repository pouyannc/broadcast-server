# Broadcast Server

CLI project using WebSockets and the Bubbletea terminal UI library. Can be used to start a broadcast server, and connect to it through multiple clients. Connected clients can send messages to the shared message board, as well as see who joins and leaves. Message history is maintained during a server session and displayed to newly connected clients.

![Example screenshot of program running in CLI](/assets/eg_image.png)

## Try it out:

Clone the repo, cd into it, and run `go build` to compile the executable binary. The binary file created should be named broadcast-server.

Start a new server on localhost by running `./broadcast-server start`. Connect clients by running `./broadcast-server connect <username>`, then just type a message to broadcast to all other connected clients. Press esc when connected to quit and disconnect from the server. Use the help command for docs.

#### Usage:

`./broadcast-server COMMAND [ARGS]`

#### Examples:

`./broadcast-server start`

`./broadcast-server connect jesse1`

`./broadcast-server help`
