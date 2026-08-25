package main 

import (
	"encoding/json"
	"io"
	"net/http"
	"fmt"
)

// https://jsonplaceholder.typicode.com/posts/100
type Post struct {
	UserId int `json:"userId"`
	ID int `json:"id"`
	Title string `json:"title"`
	Body string `json:"body"`
}

func main() {
	fmt.Println("Calling API....")
	postId := 50
	var url string = fmt.Sprintf("https://jsonplaceholder.typicode.com/posts/%d",postId)

	client := &http.Client{}

	req, err := http.NewRequest("GET",url,nil)

	if err != nil {
		fmt.Printf("Error: %s", err)
		return
	}

	req.Header.Add("Accept","application/json")
	req.Header.Add("Content-Type","application/json")

	resp, err := client.Do(req)

	if err != nil {
		fmt.Printf("Error: %s", err)
		return
	}

	defer resp.Body.Close()

	bodyBytes, err := io.ReadAll(resp.Body)

	if err != nil {
		fmt.Printf("Error parsing: %s", err)
		return
	}

	var responseObject Post
	json.Unmarshal(bodyBytes, &responseObject)

	// fmt.Printf("API Response as a struct %#v\n", responseObject)

	data, err := json.MarshalIndent(responseObject, "", " ")

	if err != nil {
		fmt.Printf("Error parsing: %s", err)
		return
	}

	fmt.Printf("Formatted API Response: %s\n", string(data))
}