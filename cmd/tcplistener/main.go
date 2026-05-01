package main

import (
	"fmt"
	"net"

	"github.com/williamguilhermesouza/httpfromtcp/internal/request"
)

func main() {
	ln, err := net.Listen("tcp", ":42069")

	if err != nil {
		fmt.Println("failed starting listener")
		return
	}
	defer ln.Close()

	for {
		conn, err := ln.Accept()
		if err != nil {
			fmt.Println("failed accepting conn")
			return
		}

		fmt.Println("accepted connection")

		request, err := request.RequestFromReader(conn)
		if err != nil {
			fmt.Println("failed parsing request")
			return
		}

		requestLine := request.RequestLine
		fmt.Println("Request line:")
		fmt.Printf("- Method: %v\n", requestLine.Method)
		fmt.Printf("- Target: %v\n", requestLine.RequestTarget)
		fmt.Printf("- Version: %v\n", requestLine.HTTPVersion)

		headers := request.Headers

		fmt.Println("Headers:")
		for k,v := range headers {
			fmt.Printf("- %v: %v\n", k, v)
		}

		fmt.Println("Body:")
		fmt.Println(string(request.Body))

		fmt.Println("connection closed")
	}
}
