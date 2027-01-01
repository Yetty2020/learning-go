package main

import (
	"bytes"
	"encoding/json"
	"fmt"
	"net/http"
)

func createUser(url, apiKey string, data User) (User, error) {

	// to encode the data using json marshal
	encodedData, err := json.Marshal(data)
	if err != nil{
		return User{}, fmt.Errorf("cannot encode data: %w", err)
	}
	// to create a request
	req, err := http.NewRequest("POST", url, bytes.NewBuffer(encodedData))
	if err != nil{
		return User{}, fmt.Errorf("failed to create request: %w", err)
	}

	//to modify the header request
	req.Header.Set("Content-Type", "application/json")
	req.Header.Set("X-API-Key", apiKey)

	// create the client
	client := &http.Client{}

	// to send the request

	res, err := client.Do(req)
	if err != nil{
		return User{}, fmt.Errorf("failed to send request: %w", err)
	}
	defer res.Body.Close()

	//decode to return the response
	var decodedData User
	// create the decoder
	 decoder := json.NewDecoder(res.Body)
	 // fill in the varibles of each decoder
	 if err:= decoder.Decode(&decodedData); err != nil{
		return User{}, fmt.Errorf("cannot decode data:%w", err)
	 }

	 return decodedData, nil
	
}
