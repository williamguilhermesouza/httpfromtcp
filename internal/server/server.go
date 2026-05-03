// Package server is the http server
package server

import (
	"fmt"
	"net"
	"sync/atomic"

	"github.com/williamguilhermesouza/httpfromtcp/internal/response"

)

type Server struct {
	Port     int
	listener net.Listener
	IsClosed atomic.Bool
}

func Serve(port int) (*Server, error) {
	listener, err := net.Listen("tcp", fmt.Sprintf(":%v", port))
	if err != nil {
		return nil, err
	}

	server := &Server{
		Port:     port,
		listener: listener,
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
	response.WriteStatusLine(conn, 200)

	defaultHeaders := response.GetDefaultHeaders(0)
	response.WriteHeaders(conn, defaultHeaders)

	defer conn.Close()
}
