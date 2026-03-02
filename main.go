package main

import (
	"fmt"
	"io"
	"net"
	"os"
)

func main() {
	// create a new server
	l, err := net.Listen("tcp", ":6379")
	if err != nil {
		fmt.Println(err)
		return
	}

	// Listen for incoming connections.
	conn, err := l.Accept()
	if err != nil {
		fmt.Println(err)
		return
	}

	defer conn.Close()

	talk(conn, err)
}

func talk(conn net.Conn, err error) {
	for {
		buf := make([]byte, 1024)

		// read messages from the client
		_, err = conn.Read(buf)
		if err != nil {
			if err == io.EOF {
				break
			}
			fmt.Println("err reading from client", err.Error())
			os.Exit(1)
		}

		// ignore the request and just send pong
		conn.Write([]byte("+PONG\r\n"))

	}
}
