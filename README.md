# TCP Chat

A simple TCP server and client using a length-prefixed frame format:

```
| 2 bytes | x bytes |
| length  | payload |
```

Payload is UTF-8 JSON of the following message schema:

```json
{
  "type": "hello|broadcast|direct|system|error",
  "from": "clientID or server",
  "to": ["recipientIDs..."],
  "body": "message text"
}
```

The server sends an initial `hello` message with the assigned client ID.

## Features
- "Unique" 8-char client IDs (In the real-world, UID could be used)
- Broadcast to all clients
- Direct message to selected clients
- Dockerfiles + docker-compose for quick start

## Run locally (no Docker)

In one terminal:
```bash
go run ./cmd/server -host 127.0.0.1 -port 9000
```

In another terminal, start two clients:
```bash
go run ./cmd/client -addr 127.0.0.1:9000 -mode interactive
go run ./cmd/client -addr 127.0.0.1:9000 -mode interactive
```

Then use commands inside each client:
```
/b Hello everyone!
/d <otherID> Hi directly!
/quit
```

## Run with Docker

```bash
docker compose up --build
```

Two interactive clients (`client1` and `client2`) will connect to the server.
Attach to a client by type commands:

```bash
# In another shell:
docker compose attach client1
# or
docker compose attach client2
```

Send a broadcast:
```
/b Hello from client1
```

Send a direct message (replace `<ID>` with the target shown in the other client's prompt):
```
/d <ID> secret message
```

## Message examples (raw frames)

- `msg1`: `[00 02 41 42]` => length 2, payload `AB`
- `msg2`: `[00 03 41 42 41]` => length 3, payload `ABA`

This project uses the same length-prefix for framing, but the payload is structured JSON to carry routing metadata.
