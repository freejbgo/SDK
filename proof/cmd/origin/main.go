package main

import (
	"log"
	"os"

	"shield/proof/cmd/origin/server"
)

func main() {
	// ListenAndServe only returns on error (successful run blocks forever).
	log.Fatal(server.ListenAndServe(":7000", os.Stdout))
}
