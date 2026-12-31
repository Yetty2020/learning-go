package main

import (
	"encoding/json"
	"fmt"
	
	"net/http"
	"time"
)

func getUsers(url string) ([]User, error) {

	// create a client with timeout

	client := &http.Client{
		Timeout: time.Second * 10,
	}
	

	//build the request
	req, err := http.NewRequest("GET", url, nil)
	if err != nil{
		return nil, fmt.Errorf("cannot request data: %w", err)
	}

	//send the request using our client
	res, err := client.Do(req)
	if err != nil{
		return nil, fmt.Errorf("cannot send request: %w", err)
	}

	// to close the connection once res is valid

	defer res.Body.Close()

	// parse the data, convert the bytes of data from json to objects by decoding it

	var users []User

	// create the decoder

	decoder := json.NewDecoder(res.Body)

	// fill in the variables with decoder

	if err := decoder.Decode(&users); err != nil{
		return nil, fmt.Errorf("cannot decode data: %w", err)
	}
	return users, nil



	
}
