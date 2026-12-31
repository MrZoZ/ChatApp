# ChatApp

A simple group chat written in Go over plain HTTP, using only the standard library.

## Requirements

- Go 1.26 or newer

## Run the server

```
go run ./cmd/server
```

It listens on port `9000`. Press Ctrl+C to stop it. Messages are kept in memory and are lost when it stops.

## Run the client

```
go run ./cmd/client alice
```

Type a message and press Enter. Type `/quit` to leave.

## API

| Request | Meaning | Success | Errors |
|---|---|---|---|
| `POST /messages` with `{"user":"alice","text":"hello"}` | alice sends a message | `204` | `400` bad or too large body |
| `GET /messages?after=0` | read messages, skipping the first `after` | `200`, JSON array | `400` bad `after` |

The client asks for new messages once a second.

## Project layout

```
cmd/server/        starts the server and handles Ctrl+C
cmd/client/        command-line client
models/            data structs shared by server and client (Message)
models/server/     data structs used by the server
server/            the server package, one file per job:
  server.go          Run(addr) starts the HTTP server
  controller.go      HTTP routes and handlers
  service.go         stores and returns messages
client/            client code: HTTP requests and terminal input/output
```

## Build

```
go build ./...
go vet ./...
```

## Status

- Server: done.
- Client: done.
