package main

import (
	"fmt"
	"log"
	"net/http"
)

func Home(w1 http.ResponseWriter, r1 *http.Request){
	fmt.Fprintf(w1, "Welcome to home !!!!")
} 

func ReturnContact(w1 http.ResponseWriter, r1 *http.Request) {
	fmt.Fprintf(w1, "Email: support@educative.io")
}

func handleRequests() {
	//Routing rules
	http.HandleFunc("/", Home)
	http.HandleFunc("/return_contact", ReturnContact)

	log.Println("Running http server at port 8082")

	err := http.ListenAndServe(":8082",nil)

	if err != nil {
		log.Fatal(err)
	}
}

func main() {
	handleRequests()
}