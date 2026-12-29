# ChatApp

A simple group chat written in Go over plain HTTP, using only the standard library.

## Requirements

- Go 1.26 or newer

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

## API

| Request | Meaning | Success | Errors |
|---|---|---|---|
| `GET /events?user=alice` | alice joins and receives the chat | `200`, event stream | `400` invalid name, `409` name taken |
| `POST /messages` with `{"user":"alice","text":"hello"}` | alice sends a message | `204` | `400` bad body, `403` not joined, `413` body over 4 KB |

Each event is a `data:` line holding JSON, followed by a blank line:

```
data: {"type":"msg","user":"alice","text":"hello","time":"2026-12-29T18:00:00Z"}
```

`type` is `join`, `msg` or `exit`. Lines starting with `:` are keep-alives and can be ignored.

## Project layout

```
cmd/server/        starts the server and handles Ctrl+C
cmd/client/        command-line client
models/            data structs shared by server and client (Message)
models/server/     data structs used by the server
server/            the server package, one file per job:
  server.go          Run(ctx, addr) wires everything together
  controller.go      HTTP routes and handlers
  service.go         chat rules: join, send a message, leave
  hub.go             keeps track of connected clients and broadcasts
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
