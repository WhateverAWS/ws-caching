package main

import "ws-caching/internal/server"

func main() {
	if err := server.Start(); err != nil {
		panic(err)
	}
}