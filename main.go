package main

import (
	"log"
	"net/http"
	"order-service/route"
)

func main() {

	r := route.Route()
	log.Default().Println("main - Init Route")

	port := ":8075"
	log.Printf("Server starting on %s", port)

	if err := http.ListenAndServe(port, r); err != nil {
		log.Fatal(err)
	}
}
