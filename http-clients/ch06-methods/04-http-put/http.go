package main

import (
	"bytes"
	"encoding/json"
	"net/http"
	"fmt"
)

func updateUser(baseURL, id, apiKey string, data User) (User, error) {
	fullURL := baseURL + "/" + id
	// add id to the url, so it knows which user to update 

	//encode the object to json
	encodedData, err := json.Marshal(data)
	if err != nil{
		return User{}, fmt.Errorf("cannot encode data: %w", err)
	}

	// to create the put request
	req, err := http.NewRequest("PUT", fullURL, bytes.NewBuffer(encodedData))
	if err != nil{
		return User{}, fmt.Errorf("cannot create request: %w", err)
	}

	// to modify the request header

	req.Header.Set("Content-Type", "application/json")
	req.Header.Set("X-API-Key", apiKey)

	// to create the Client, without timeout 
	client := &http.Client{}

	// to send the request to the client

	res, err := client.Do(req)
	if err != nil{
		return User{}, fmt.Errorf("cannot send request: %w", err)
	}

	// to close the connection

	defer res.Body.Close()


	// to decode the response i.e to convert it from json to object

	// create the object
	var decodedData User

	// create the decoder
	decoder := json.NewDecoder(res.Body)

	//to fill in the decoded variables in each struct

	if err := decoder.Decode(&decodedData); err != nil{
		return User{}, fmt.Errorf("cannot decode data: %w", err)
	}
	return decodedData, nil




	
}

func getUserById(baseURL, id, apiKey string) (User, error) {
	fullURL := baseURL + "/" + id

	// create a new request
	req, err := http.NewRequest("GET", fullURL, nil)
	if err != nil{
		return User{}, fmt.Errorf("cannot create request: %w", err)
	}

	// to modify the header request
	req.Header.Set("X-API-Key", apiKey)

	// to create the Client, without timeout because we are updating and not fetching
	client := &http.Client{}

	// to send the request to the client

	res, err := client.Do(req)
	if err != nil{
		return User{}, fmt.Errorf("cannot send request: %w", err)
	}

	// to close the connection

	defer res.Body.Close()

	// to decode the response i.e to convert it from json to object

	// create the object
	var decodedData User

	// create the decoder
	decoder := json.NewDecoder(res.Body)

	//to fill in the decoded variables in each struct

	if err := decoder.Decode(&decodedData); err != nil{
		return User{}, fmt.Errorf("cannot decode data: %w", err)
	}
	return decodedData, nil



	
}
