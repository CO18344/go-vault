package main

import (
	"encoding/json"
	"fmt"
	"io"
	"net/http"
	"time"
	"bytes"
)

func getRequest(c1 *http.Client) {
	// GET
	resp, err := c1.Get("https://go.dev/")

	if err != nil {
		fmt.Printf("Error %s", err)
		return
	}

	defer resp.Body.Close()
	
	body, err := io.ReadAll(resp.Body)

	if err != nil {
		fmt.Printf("Error parsing: %s", err)
		return
	}

	fmt.Printf("Body Get: %s", body)
}

func postRequest(c1 *http.Client,  postData []byte) {
	// POST
	resp, err := c1.Post("https://go.dev/", "application/json", bytes.NewBuffer(postData))

	if err != nil {
		fmt.Printf("Error %s", err)
		return
	}

	defer resp.Body.Close()
	
	body, err := io.ReadAll(resp.Body)

	if err != nil {
		fmt.Printf("Error parsing: %s", err)
		return
	}

	fmt.Printf("Body [Post]: %s", body)
}

func httpRequestViaDo(c1 *http.Client) {
	// GET
	req, err := http.NewRequest("GET", "https://go.dev/", nil)

	if err != nil {
		fmt.Printf("Error: %s", err)
		return
	}

	req.Header.Add("Accept","application/json")

	resp, err := c1.Do(req)

	if err != nil {
		fmt.Printf("Error: %s", err)
		return
	}

	defer resp.Body.Close()
	
	body, err := io.ReadAll(resp.Body)

	if err != nil {
		fmt.Printf("Error parsing: %s", err)
		return
	}

	fmt.Printf("Body [via DO]: %s", body)
}
func main() {
	c1 := http.Client{
		Timeout: time.Duration(2) * time.Second,
	}

	getRequest(&c1)
	
	// make data for post request
	data, err := func () ([] byte, error) {
		var jsonMapData map[string]string = map[string]string {
			"post":"boom-boom-library",
		}

		postData, err := json.Marshal(jsonMapData)

		if err != nil {
			return nil, err
		}

		return postData, nil

	}()

	if err != nil {
		fmt.Printf("Error creating json: %s", err)
		return
	}

	postRequest(&c1, data)

	httpRequestViaDo(&c1)
}