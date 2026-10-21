package main

import (
	"log"
	"os"

	"shield/proof/cmd/honeypot/server"
)

func main() {
	if err := server.ListenAndServe(":7001", os.Stdout); err != nil {
		log.Fatal(err)
	}
}
