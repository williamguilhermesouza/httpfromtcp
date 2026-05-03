// Package server is the http server
package server

import (
	"bytes"
	"fmt"
	"io"
	"net"
	"sync/atomic"

	"github.com/williamguilhermesouza/httpfromtcp/internal/request"
	"github.com/williamguilhermesouza/httpfromtcp/internal/response"
)

type Server struct {
	Port     int
	listener net.Listener
	IsClosed atomic.Bool
	Handler  Handler
}

type Handler func(w io.Writer, req *request.Request) *HandlerError

type HandlerError struct {
	StatusCode response.StatusCode
	Message    string
}

func Serve(port int, handler Handler) (*Server, error) {
	listener, err := net.Listen("tcp", fmt.Sprintf(":%v", port))
	if err != nil {
		return nil, err
	}

	server := &Server{
		Port:     port,
		listener: listener,
		Handler:  handler,
	}
	go server.listen()

	return server, nil
}

func (s *Server) Close() error {
	s.IsClosed.Store(true)
	return s.listener.Close()
}

func (s *Server) listen() {
	for !s.IsClosed.Load() {
		conn, err := s.listener.Accept()
		if err != nil {

			if s.IsClosed.Load() {
				return
			}

			fmt.Println("accept error:", err)
			continue
		}

		go s.handle(conn)
	}
}

func (s *Server) handle(conn net.Conn) {
	defer conn.Close()

	req, err := request.RequestFromReader(conn)
	if err != nil {
		fmt.Println("failed parsing request ", err)
		return
	}

	buffer := bytes.Buffer{}

	hErr := s.Handler(&buffer, req)
	if hErr != nil {
		WriteHandlerError(conn, hErr)
		return
	}

	headers := response.GetDefaultHeaders(buffer.Len())
	response.WriteStatusLine(conn, 200)
	response.WriteHeaders(conn, headers)
	conn.Write(buffer.Bytes())
}

func WriteHandlerError(w io.Writer, e *HandlerError) error {
	headers := response.GetDefaultHeaders(0)
	err := response.WriteStatusLine(w, e.StatusCode)
	if err != nil {
		return err
	}
	err = response.WriteHeaders(w, headers)
	return err
}
