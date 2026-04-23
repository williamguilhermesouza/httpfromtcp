package main

import (
	"fmt"
	"io"
	// "os"
	"strings"
	"net"
)

func main() {
	// f, err := os.Open("messages.txt")
	// if err != nil {
	// 	fmt.Printf("Failed opening file")
	// 	return
	// }
	// defer f.Close()
	//
	// lineChan := getLinesChannel(f)
	// for line := range lineChan {
	// 	fmt.Printf("read: %v\n", line)
	// }
	ln, err := net.Listen("tcp", ":42069")
	if err != nil {
		fmt.Printf("Failed starting listener")
		return
	}
	defer ln.Close()
	for {
		conn, err := ln.Accept()
		if err != nil {
			fmt.Printf("Failed accepting conn")
			return
		}
		fmt.Print("accepted connection")
		lineChan := getLinesChannel(conn)
		for line := range lineChan {
			fmt.Printf("%v\n", line)
		}
		fmt.Printf("connection closed")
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
		close(lineChan)
	}()

	return lineChan
}

