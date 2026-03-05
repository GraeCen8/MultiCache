package main

import (
	"fmt"
	"net"
	"strings"
)

func main() {
	// create a new server
	l, err := net.Listen("tcp", ":6379")
	if err != nil {
		fmt.Println(err)
		return
	}

	aof, err := NewAof("aof.dat")
	if err != nil {
		fmt.Println(err)
		return
	}
	defer aof.Close()

	err = aof.Read(func(value Value) {
		command := strings.ToUpper(value.array[0].bulk)
		args := value.array[1:]

		handler, ok := Handlers[command]
		if !ok {
			fmt.Println("Invalid command: ", command)
			return
		}
		handler(args)
	})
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

	talk(conn, aof)
}

func talk(conn net.Conn, aof *Aof) {
	for {
		resp := NewResp(conn)
		value, err := resp.Read()
		if err != nil {
			fmt.Println(err)
			return
		}

		if value.typ != "array" {
			fmt.Println("Invalid request, expected array")
			continue
		}

		if len(value.array) == 0 {
			fmt.Println("Invalid request, expected array length > 0")
			continue
		}

		command := strings.ToUpper(value.array[0].bulk)
		args := value.array[1:]

		writer := NewWriter(conn)

		handler, ok := Handlers[command]
		if !ok {
			fmt.Println("Invalid command: ", command)
			writer.Write(Value{typ: "string", str: ""})
			continue
		}
		if command == "SET" || command == "HSET" || command == "DELETE" {
			aof.Write(value)
		}

		result := handler(args)
		writer.Write(result)
	}
}
