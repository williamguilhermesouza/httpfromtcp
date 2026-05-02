// Package server is the http server
package server

import (
	"fmt"
	"net"
	"sync/atomic"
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
	response := "HTTP/1.1 200 OK\r\nContent-Type: text/plain\r\nContent-Length: 13\r\n\r\nHello World!"
	_, err := conn.Write([]byte(response))
	if err != nil {
		fmt.Println("error writing response", err)
	}
	err = conn.Close()
	if err != nil {
		fmt.Println("error closing connection", err)
	}
}
