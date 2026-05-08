# httpfromtcp

`httpfromtcp` is a small Go project for learning how HTTP/1.1 works below the standard library. It parses requests from a raw `net.Conn`, writes responses manually, and exposes a simple TCP-backed HTTP server that demonstrates status lines, headers, bodies, chunked transfer encoding, and trailers.

This repo is not a production web server. It is a focused exercise in understanding the wire format and request/response lifecycle.

## What it does

- Parses an HTTP/1.1 request line manually.
- Parses headers incrementally from an `io.Reader`.
- Supports request bodies when `Content-Length` is present.
- Writes HTTP responses without using `net/http` for the server side.
- Demonstrates chunked responses and trailers.
- Includes tests for request and header parsing.

## Project layout

- `cmd/httpserver`: main demo server on TCP port `42069`.
- `cmd/tcplistener`: low-level TCP listener that accepts a connection and prints the parsed request.
- `cmd/udpsender`: simple UDP stdin sender; separate from the HTTP flow.
- `internal/request`: streaming HTTP request parser.
- `internal/headers`: header parsing and normalization.
- `internal/response`: manual HTTP response writer.
- `internal/server`: TCP accept loop and handler wiring.
- `assets/vim.mp4`: file served by the video endpoint.

## Requirements

- Go `1.26.2` or compatible with the module configuration in [go.mod](/home/bill/Documentos/projetos/httpfromtcp/go.mod:1)

## Running

Start the HTTP server:

```bash
go run ./cmd/httpserver
```

The server listens on `localhost:42069`.

Useful requests:

```bash
curl -i http://localhost:42069/
curl -i http://localhost:42069/yourproblem
curl -i http://localhost:42069/myproblem
curl -i http://localhost:42069/video -o /tmp/vim.mp4
```

To inspect a raw parsed request with the TCP listener:

```bash
go run ./cmd/tcplistener
```

Then send a request from another terminal:

```bash
printf 'GET / HTTP/1.1\r\nHost: localhost:42069\r\n\r\n' | nc localhost 42069
```

## HTTP server behavior

Current behavior in [cmd/httpserver/main.go](/home/bill/Documentos/projetos/httpfromtcp/cmd/httpserver/main.go:1):

- `/` returns `200 OK` with a small HTML success page.
- `/yourproblem` returns `400 Bad Request` with an HTML page.
- `/myproblem` returns `500 Internal Server Error` with an HTML page.
- Any path containing `video` streams `assets/vim.mp4` using `Transfer-Encoding: chunked`.

There is also a `BinProxyHandler` in the codebase that proxies `https://httpbin.org/...` and writes chunked responses with trailers, but it is not wired into `main()` right now.

## Implementation notes

### Request parsing

The request parser in [internal/request/request.go](/home/bill/Documentos/projetos/httpfromtcp/internal/request/request.go:1) reads from an `io.Reader` in chunks, grows its buffer as needed, and progresses through these states:

- request line
- headers
- body
- done

Current parser constraints:

- Only HTTP `1.1` is accepted.
- Methods must be uppercase.
- Headers are stored case-insensitively in lowercase form.
- Duplicate headers are concatenated with commas.
- Request bodies are read only when `Content-Length` is present.
- Chunked request bodies are not supported.

### Response writing

The response writer in [internal/response/response.go](/home/bill/Documentos/projetos/httpfromtcp/internal/response/response.go:1) enforces write order through a simple internal state machine:

1. status line
2. headers
3. body or chunked body
4. trailers

Default headers include:

- `Content-Length`
- `Connection: close`
- `Content-Type: text/plain`

## Testing

Run the full test suite with:

```bash
go test ./...
```

Current coverage is concentrated in:

- [internal/request/request_test.go](/home/bill/Documentos/projetos/httpfromtcp/internal/request/request_test.go:1)
- [internal/headers/headers_test.go](/home/bill/Documentos/projetos/httpfromtcp/internal/headers/headers_test.go:1)

These tests validate request-line parsing, header normalization, duplicate headers, body handling, and malformed input detection.

## Limitations

- No persistent connections; responses default to `Connection: close`.
- No routing layer beyond the single handler function.
- No support for chunked request parsing.
- No support for HTTP/2 or TLS.
- The `httpbin` proxy path exists in code but is not currently registered.
- `cmd/udpsender` is unrelated to the HTTP server path and appears to be a separate networking experiment.

## Why this project is useful

If you want to understand what frameworks usually hide, this repo is a good place to inspect:

- how an HTTP request is delimited on a TCP stream
- how `Content-Length` affects body parsing
- how chunked transfer encoding is written on the wire
- how a server can be built from `net.Listener` upward
