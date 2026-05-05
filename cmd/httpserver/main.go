package main

import (
	"log"
	"os"
	"os/signal"
	"syscall"

	"github.com/williamguilhermesouza/httpfromtcp/internal/request"
	"github.com/williamguilhermesouza/httpfromtcp/internal/response"
	"github.com/williamguilhermesouza/httpfromtcp/internal/server"
)

const port = 42069

func main() {
	server, err := server.Serve(port, HandlerTest)
	if err != nil {
		log.Fatalf("Error starting server: %v", err)
	}
	defer server.Close()
	log.Println("Server started on port", port)

	sigChan := make(chan os.Signal, 1)
	signal.Notify(sigChan, syscall.SIGINT, syscall.SIGTERM)
	<-sigChan
	log.Println("Server gracefully stopped")
}

func HandlerTest(w *response.Writer, req *request.Request) *server.HandlerError {
	switch req.RequestLine.RequestTarget {
	case "/yourproblem":
		w.WriteStatusLine(400)
		content := `
<html>
  <head>
	<title>400 Bad Request</title>
  </head>
  <body>
	<h1>Bad Request</h1>
	<p>Your request honestly kinda sucked.</p>
  </body>
</html>
`

		headers := response.GetDefaultHeaders(len(content))
		headers["content-type"] = "text/html"

		w.WriteHeaders(headers)
		w.WriteBody([]byte(content))
	case "/myproblem":
		w.WriteStatusLine(500)
		content := `
<html>
  <head>
	<title>500 Internal Server Error</title>
  </head>
  <body>
	<h1>Internal Server Error</h1>
	<p>Okay, you know what? This one is on me.</p>
  </body>
</html>
`

		headers := response.GetDefaultHeaders(len(content))
		headers["content-type"] = "text/html"

		w.WriteHeaders(headers)
		w.WriteBody([]byte(content))
	default:
		w.WriteStatusLine(200)
		content := `
<html>
  <head>
	<title>200 OK</title>
  </head>
  <body>
	<h1>Success!</h1>
	<p>Your request was an absolute banger.</p>
  </body>
</html>
`

		headers := response.GetDefaultHeaders(len(content))
		headers["content-type"] = "text/html"

		w.WriteHeaders(headers)
		w.WriteBody([]byte(content))
	}

	return nil
}
