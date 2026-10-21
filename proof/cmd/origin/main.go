package main

import (
	"log"
	"os"

	"shield/proof/cmd/origin/server"
)

func main() {
	if err := server.ListenAndServe(":7000", os.Stdout); err != nil {
		log.Fatal(err)
	}
}
