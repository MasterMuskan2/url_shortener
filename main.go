package main

import (
	"fmt"
	"log"
	"net/http"
	"url/router"
)

func main() {
	fmt.Println("!!! Welcome to the URL Shortener Application !!!")

	r := router.Router()

	log.Fatal(http.ListenAndServe(":2000", r))

}
