package main

import (
	"sync"
)

var (
	SETs   = map[string]string{}
	SETsMu = sync.RWMutex{}
)

var handler = map[string]func(args) string{
	"GET":    get,
	"POST":   post,
	"DELETE": delete,
	"PUT":    put,
	"PING":   ping,
}

func ping(args []Value) string {
	if len(args) == 0 {
		return Value{"string", "pong"}
	}
	return Value{"string", args[0].bulk}
}

func set(args []Value) Value {
	if len(args) != 2 {
		return Value{"error", "ERR wrong number of arguments for 'set' command"}
	}

	key := args[0].bulk
	value := args[1].bulk

	SETsMu.Lock()
	SETs[key] = value
	SETsMu.Unlock()

	return Value{"string", "OK"}
}

func get(args []Value) Value {
	if len(args) != 1 {
		return Value{"error", "ERR wrong number of arguments for 'get' command"}
	}

	key := args[0].bulk

	SETsMu.RLock()
	value, ok := SETs[key]
	SETsMu.RUnlock()

	if !ok {
		return Value{"null"}
	}

	return Value{"string", value}
}
