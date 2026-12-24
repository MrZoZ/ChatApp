# ChatApp

A simple TCP group chat server written in Go. No WebSocket, just plain TCP and one text line per message.

## Requirements

- Go 1.26 or newer
- `nc` (netcat) to try it out

## Run the server

```
go run ./cmd/server
```

It listens on port `9000`. Press Ctrl+C to stop it.

## Run the client

```
go run ./cmd/client alice
```

Type a message and press Enter. Type `/quit` to leave.

## Try it with nc

Open two more terminals and connect to the server with `nc`.

Terminal 2:
```
nc localhost 9000
join|alice
msg|alice|hi bob
```

Terminal 3:
```
nc localhost 9000
join|bob
msg|bob|hey alice
```

Everything either of them sends is shown to both. To leave, type `exit|alice` (or `exit|bob`).

## Protocol

One frame per line. A line ends with `\n`.

| Frame | Format | Meaning |
|---|---|---|
| join | `join\|alice` | alice enters the chat |
| msg | `msg\|alice\|hello everyone` | alice sends a message |
| exit | `exit\|alice` | alice leaves the chat |

Rules:
- Send `join` first. Messages before `join` are rejected.
- The message text may contain `|`. The username may not.
- Bad lines are logged by the server and ignored.

## Project layout

```
cmd/server/        starts the server and handles Ctrl+C
cmd/client/        command-line client
protocol/          Encode and Parse for the line format
models/            data structs (Frame for the protocol)
models/server/     data structs used by the server
server/            the server package, one file per job:
  server.go          Run(ctx, addr) wires everything together
  hub.go             keeps track of connected clients and broadcasts
  service.go         chat rules: join, send a message, leave
  controller.go      routes a parsed frame to the service
  listener.go        accepts connections
  session.go         one session per connection
client/            client code: connection and terminal input/output
docker/            empty folders for MongoDB and NATS, planned for later
```

## Build

```
go build ./...
go vet ./...
```

## Status

- Server: done.
- Client: done.
- MongoDB (history) and NATS: planned, not started.
