package main

import (
	"cal-server/server"
)

func main() {
	r := server.InitRouter()
	r.Run(":8080")
}