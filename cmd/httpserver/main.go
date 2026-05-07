package main

import (
	"crypto/sha256"
	"fmt"
	"io"
	"log"
	"net/http"
	"os"
	"os/signal"
	"strings"
	"syscall"

	"github.com/williamguilhermesouza/httpfromtcp/internal/headers"
	"github.com/williamguilhermesouza/httpfromtcp/internal/request"
	"github.com/williamguilhermesouza/httpfromtcp/internal/response"
	"github.com/williamguilhermesouza/httpfromtcp/internal/server"
)

const port = 42069

func main() {
	server, err := server.Serve(port, VideoHandler)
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

func VideoHandler(w *response.Writer, req *request.Request) *server.HandlerError {
	if !strings.Contains(req.RequestLine.RequestTarget, "video") {
		return nil
	}

	file, err := os.ReadFile("assets/vim.mp4")

	if err != nil {
		code := response.StatusCode(500)
		log.Println(err.Error())
		return &server.HandlerError{
			StatusCode: code,
			Message:    "failed reading file" + err.Error(),
		}
	}

	resHeaders := response.GetDefaultHeaders(len(file))
	delete(resHeaders, "content-length")
	resHeaders["transfer-encoding"] = "chunked"
	resHeaders["content-type"] = "video/mp4"

	w.WriteStatusLine(200)
	w.WriteHeaders(resHeaders)
	//w.WriteBody(file)
	w.WriteChunkedBody(file)
	w.WriteChunkedBodyDone()
	w.WriteTrailers(headers.NewHeaders())

	return nil
}

func BinProxyHandler(w *response.Writer, req *request.Request) *server.HandlerError {
	if !strings.HasPrefix(req.RequestLine.RequestTarget, "/httpbin/") {
		return nil
	}

	getValue := strings.TrimPrefix(req.RequestLine.RequestTarget, "/httpbin/")

	url := "https://httpbin.org/" + getValue

	resHeaders := response.GetDefaultHeaders(0)
	delete(resHeaders, "content-length")
	resHeaders["transfer-encoding"] = "chunked"

	if getValue == "html" {
		resHeaders["trailer"] = "X-Content-SHA256, X-Content-Length"
	}

	res, err := http.Get(url)
	if err != nil {
		code := response.StatusCode(res.StatusCode)
		return &server.HandlerError{
			StatusCode: code,
			Message:    "failed getting from httpbin with err" + err.Error(),
		}
	}

	buffer := make([]byte, 1024)
	resBody := make([]byte, 0)

	err = w.WriteStatusLine(response.StatusOK)
	if err != nil {
		code := response.StatusCode(res.StatusCode)
		return &server.HandlerError{
			StatusCode: code,
			Message:    "failed writing status line" + err.Error(),
		}
	}

	err = w.WriteHeaders(resHeaders)
	if err != nil {
		code := response.StatusCode(res.StatusCode)
		return &server.HandlerError{
			StatusCode: code,
			Message:    "failed writing headers" + err.Error(),
		}
	}

	for {
		n, readErr := res.Body.Read(buffer)

		if n > 0 {
			resBody = append(resBody, buffer[:n]...)
			log.Printf("chunked bytes read: %v\n", n)
			_, readErr = w.WriteChunkedBody(buffer[:n])
			if readErr != nil {
				code := response.StatusCode(res.StatusCode)
				return &server.HandlerError{
					StatusCode: code,
					Message:    readErr.Error(),
				}
			}
		}

		if readErr == io.EOF {
			break
		}

		if readErr != nil {
			code := response.StatusCode(res.StatusCode)
			return &server.HandlerError{
				StatusCode: code,
				Message:    readErr.Error(),
			}
		}
	}

	_, err = w.WriteChunkedBodyDone()
	if err != nil {
		code := response.StatusCode(res.StatusCode)
		return &server.HandlerError{
			StatusCode: code,
			Message:    err.Error(),
		}
	}

	trailers := headers.NewHeaders()
	hashsum := sha256.Sum256(resBody)
	contentLen := len(resBody)
	trailers["x-content-sha256"] = fmt.Sprintf("%x", hashsum)
	trailers["x-content-length"] = fmt.Sprintf("%d", contentLen)

	err = w.WriteTrailers(trailers)
	if err != nil {
		code := response.StatusCode(res.StatusCode)
		return &server.HandlerError{
			StatusCode: code,
			Message:    err.Error(),
		}
	}

	return nil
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
