package main

import (
	"go-CRUD/config"
	"go-CRUD/controllers/homecontroller"
	"log"
	"net/http"
)

func main() {
	config.ConnectDB()
	
	// 1.Home Page
	http.HandleFunc("/", homecontroller.Welcome)

	log.Println("Server running on port 8080")
	http.ListenAndServe(":8080", nil)
}