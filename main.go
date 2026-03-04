package main

import (
	"fmt"
	"net"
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

	talk(conn)
}

func talk(conn net.Conn) {
	for {
		resp := NewResp(conn)
		value, err := resp.Read()
		if err != nil {
			fmt.Println(err)
			return
		}
		fmt.Println(value)

		_ = value
		writer := NewWriter(conn)
		writer.Write(Value{typ: "string", str: "OK"})
	}
}
