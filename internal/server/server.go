// Package server is the http server
package server

import (
	"fmt"
	"net"
	"sync/atomic"

	"github.com/williamguilhermesouza/httpfromtcp/internal/request"
	"github.com/williamguilhermesouza/httpfromtcp/internal/response"
)

type Server struct {
	listener net.Listener
	IsClosed atomic.Bool
	handler  Handler
}

type Handler func(w *response.Writer, req *request.Request) *HandlerError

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
		listener: listener,
		handler:  handler,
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

	writer := &response.Writer{
		Writer:	conn,
		WriterState: 0,
	}

	hErr := s.handler(writer, req)
	if hErr != nil {
		WriteHandlerError(writer, hErr)
		return
	}
}

func WriteHandlerError(w *response.Writer, e *HandlerError) error {
	headers := response.GetDefaultHeaders(0)
	err := w.WriteStatusLine(e.StatusCode)
	if err != nil {
		return err
	}
	err = w.WriteHeaders(headers)
	return err
}
