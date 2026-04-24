package main

import (
	"fmt"
	"io"
	"strings"
	"net"
)

func main() {
	ln, err := net.Listen("tcp", ":42069")

	if err != nil {
		fmt.Println("Failed starting listener")
		return
	}
	defer ln.Close()

	for {
		conn, err := ln.Accept()
		if err != nil {
			fmt.Println("Failed accepting conn")
			return
		}

		fmt.Println("accepted connection")

		lineChan := getLinesChannel(conn)
		for line := range lineChan {
			fmt.Printf("%v\n", line)
		}

		fmt.Println("connection closed")
	}
}

func getLinesChannel(f io.ReadCloser) <-chan string {
	lineChan := make(chan string)

	go func() {
		buffer := make([]byte, 8)
		var line string

		for {
			size, err := f.Read(buffer)

			if err == io.EOF {
				break
			} else if err != nil {
				fmt.Print("unexpected error")
				break
			}

			line += string(buffer[:size])
			splited := strings.Split(line, "\n")
			if len(splited) > 1 {
				lineChan<-splited[0]
				line = splited[1]
			}
		}
		lineChan<-line
		close(lineChan)
	}()

	return lineChan
}

