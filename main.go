package main

import (
	"log"
	"mc-server-controller/internal"
)

func main() {

	servers, err := internal.LoadServers("/home/mcserver/mc-server-controller/config/server.json")

	if err != nil {
		log.Fatal(err)
		return
	}

	for _, server := range servers {
		log.Println(server)
	}

}
