# Go Chat

Go Chat is an HTTP API built with Go's standard library. Clients can create
rooms, post messages, and read each room's history. The server assigns IDs
and UTC timestamps to rooms and messages.

Each in-memory store uses a mutex to protect its data and ID counter.
Restarting the server clears all rooms and messages and resets both
ID counters to 1.

## Run locally

Install Go 1.27.5 or later. From the project root, run

```sh
cd backend
go run .
```

The server defaults to `http://127.0.0.1:8080` when `SERVER_ADDR` is unset
or empty. Keep it running and open a second terminal for the requests
below. Press Ctrl+C to stop it.

### Use a different address

Set `SERVER_ADDR` to a host and port before starting the server from
`backend/`. For example, to use port 9090 in PowerShell, run

```powershell
$env:SERVER_ADDR = "127.0.0.1:9090"
go run .
```

Use port 9090 in the examples below. After stopping the server, run
`Remove-Item Env:SERVER_ADDR` to restore the default for the next launch.

## HTTP API

| Method | Path | Successful response |
| --- | --- | --- |
| GET | `/health` | `200 OK` with the plain text body `ok` |
| POST | `/rooms` | `201 Created` with the new room |
| GET | `/rooms` | `200 OK` with all rooms in creation order |
| GET | `/rooms/{id}` | `200 OK` with the requested room |
| POST | `/rooms/{id}/messages` | `201 Created` with the saved message |
| GET | `/rooms/{id}/messages` | `200 OK` with that room's messages in insertion order |
| POST | `/messages` | `201 Created` with a message outside any room (`room_id: 0`) |
| GET | `/messages` | `200 OK` with all messages across all rooms, including messages with `room_id: 0` |
| GET | `/messages/{id}` | `200 OK` with a single message as a JSON object |

### Check server health

```sh
curl -i http://127.0.0.1:8080/health
```

In Windows PowerShell, use `curl.exe` in place of `curl`.

### Create a room and read its history

Send a JSON object with a `name` string. The server trims surrounding
whitespace. Rooms can share a name, so use the returned ID in later requests.
These examples assume a fresh server. Run either version.

**PowerShell**

```powershell
$base = "http://127.0.0.1:8080"
$room = Invoke-RestMethod -Method Post -Uri "$base/rooms" -ContentType "application/json" -Body '{"name":"General"}'
$history = "$base/rooms/$($room.id)/messages"
Invoke-RestMethod -Uri "$base/rooms"
Invoke-RestMethod -Uri "$base/rooms/$($room.id)"
Invoke-RestMethod -Method Post -Uri $history -ContentType "application/json" -Body '{"username":"Viktor","text":"Hello!"}'
Invoke-RestMethod -Uri $history
```

**Bash** (replace `1` with the returned room ID if needed)

```bash
base=http://127.0.0.1:8080
curl -H 'Content-Type: application/json' -d '{"name":"General"}' "$base/rooms"
curl "$base/rooms"
curl "$base/rooms/1"
curl -H 'Content-Type: application/json' -d '{"username":"Viktor","text":"Hello!"}' "$base/rooms/1/messages"
curl "$base/rooms/1/messages"
```

**Example room history**

```json
[
  {
    "id": 1,
    "room_id": 1,
    "username": "Viktor",
    "text": "Hello!",
    "created_at": "2026-12-22T17:43:56Z"
  }
]
```

The URL determines the room. The server ignores any `room_id` in the JSON
body. An existing room with no messages returns `200 OK` and `[]`. An unknown
room returns `404 Not Found`. Message IDs are global, so a room's history
can contain gaps in the sequence.

### Create a message outside a room

The following examples assume a fresh server. `POST /messages` assigns
`room_id` zero. Use `GET /messages` to see these messages along with
messages from every room.

Send a JSON object with two required strings, `username` and `text`.
The server trims leading and trailing whitespace from both fields and
preserves spaces between words. The client supplies the username, so it
does not establish the sender's identity.

**Bash**

```bash
curl -i http://127.0.0.1:8080/messages \
  -H 'Content-Type: application/json' \
  --data '{"username":"  Viktor  ","text":"  Hello world  "}'
```

**PowerShell**

```powershell
'{"username":"  Viktor  ","text":"  Hello world  "}' |
  curl.exe -i http://127.0.0.1:8080/messages -H "Content-Type: application/json" --data-binary "@-"
```

**Example response** for the first message after startup

```http
HTTP/1.1 201 Created
Content-Type: application/json

{
  "id": 1,
  "room_id": 0,
  "username": "Viktor",
  "text": "Hello world",
  "created_at": "2026-12-22T17:43:56.472486Z"
}
```

### List messages

Send `GET /messages` without a request body. The response includes all
messages saved since the server started, oldest first. An empty store
returns `200 OK` with an empty JSON array (`[]`).

```sh
curl -i http://127.0.0.1:8080/messages
```

**Example response** after Viktor posts the message above and Alex replies

```http
HTTP/1.1 200 OK
Content-Type: application/json

[
  {
    "id": 1,
    "room_id": 0,
    "username": "Viktor",
    "text": "Hello world",
    "created_at": "2026-12-22T17:43:56.472486Z"
  },
  {
    "id": 2,
    "room_id": 0,
    "username": "Alex",
    "text": "Hi!",
    "created_at": "2026-12-22T17:44:02.123Z"
  }
]
```

### Get a message by ID

Use the positive integer ID returned by `POST /messages`. To retrieve the
first message created in the example above, run

```sh
curl -i http://127.0.0.1:8080/messages/1
```

```http
HTTP/1.1 200 OK
Content-Type: application/json

{
  "id": 1,
  "room_id": 0,
  "username": "Viktor",
  "text": "Hello world",
  "created_at": "2026-12-22T17:43:56.472486Z"
}
```

### Error responses

Rejected requests leave both stores and ID counters unchanged. Room and
message handlers return JSON errors. For example, requesting an unknown
message ID returns

```http
HTTP/1.1 404 Not Found
Content-Type: application/json

{"error":"Message not found"}
```

| Condition | Status | Value of `error` |
| --- | --- | --- |
| The request body cannot be decoded | 400 | `Invalid JSON` |
| Room name is missing, empty, or whitespace only | 400 | `Name is required` |
| Username is missing, empty, or whitespace only | 400 | `Username is required` |
| Text is missing, empty, or whitespace only | 400 | `Text is required` |
| The ID is invalid, such as `abc`, `0`, or `-1` | 400 | `Invalid ID` |
| No stored message has the requested positive ID | 404 | `Message not found` |
| No room has the requested positive ID | 404 | `Room not found` |

The server checks the username first. If both fields are empty, the response
contains `{"error":"Username is required"}`.

## Tests

Run the full test suite from `backend/`. It covers the in-memory
store, request validation, and HTTP responses. An integration test sends
two POST requests through a shared `ServeMux` and verifies that GET returns
both messages in order.

```sh
go test -v ./...
```

To check for data races, including during concurrent message creation, run

```sh
go test -race ./...
```

The [Go race detector](https://go.dev/doc/articles/race_detector) requires
cgo. On Windows, a compatible C compiler must be available on your PATH.

## Roadmap

The server now uses Go interfaces for room and message storage. Next, we'll
design the PostgreSQL schema and migrations, then connect the server to
PostgreSQL while keeping the in-memory stores for fast tests.

Later milestones include authentication and access control, concurrent message
delivery over WebSocket, online presence, multi-client testing, a web client,
and deployment with Docker and CI/CD.
