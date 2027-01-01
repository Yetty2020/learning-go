package main

import (
	"fmt"
	"net/http"
)

func deleteUser(baseURL, id, apiKey string) error {
	fullURL := baseURL + "/" + id

	// create the request
	req, err := http.NewRequest("DELETE", fullURL, nil)
	if err != nil{
		return fmt.Errorf("cannot create request : %w", err)
	}

	// modiffy the header request
	req.Header.Set("X-API-Key", apiKey)

	// create the client
	client := &http.Client{}

	// make the request throught the client

	res, err := client.Do(req)
	if err != nil{
		return fmt.Errorf("cannot make request: %w", err)
	}

	// close the connection
	defer res.Body.Close()

	// successful statues code is from 0 to 299 (200 -299), which says okay, so anything above is unsuccessful
	if res.StatusCode > 299{
		return fmt.Errorf("delete user failed with status %d", res.StatusCode)
	}
	return nil


	

	// ?
}
