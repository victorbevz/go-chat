# Go Chat

Go Chat is a real-time chat backend in early development. The current version
runs a local HTTP server with a single health check endpoint. Chat rooms,
message history, and live messaging over WebSocket are planned.

## Run locally

Use Go 1.27.5 or later. The server uses only the Go standard library.

From the project root, run

```sh
go run .
```

The server listens on `127.0.0.1:8080`. Keep the terminal open while you
check the endpoint. Press Ctrl+C to stop the server.

## Check the server

Open [http://127.0.0.1:8080/health](http://127.0.0.1:8080/health) in a
browser or run the following command in a second terminal.

```sh
curl -i http://127.0.0.1:8080/health
```

In Windows PowerShell, use `curl.exe` in place of `curl`.

A successful `GET /health` request returns `200 OK` with the plain text
body `ok`.
