package main

import (
	"log"
	"os"

	"shield/proof/cmd/honeypot/server"
)

func main() {
	// ListenAndServe only returns on error (successful run blocks forever).
	log.Fatal(server.ListenAndServe(":7001", os.Stdout))
}
