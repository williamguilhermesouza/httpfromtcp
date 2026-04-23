package main

import (
	"net"
	"bufio"
	"fmt"
	"os"
)

func main() {
	udpAddr, err := net.ResolveUDPAddr("udp", "localhost:42069")
	if err != nil {
		fmt.Println("error resolving local udp addr")
	}

	con, err := net.DialUDP("udp", nil, udpAddr)
	if err != nil {
		fmt.Println("error opening connection")
	}
	defer con.Close()

	reader := bufio.NewReader(os.Stdin)

	for {
		fmt.Print(">")
		line, err := reader.ReadString('\n')
		if err != nil {
			fmt.Println("error while reading")
		}

		_, err = con.Write([]byte(line))
		if err != nil {
			fmt.Println("error writing to udp client")
		}
	}
}

