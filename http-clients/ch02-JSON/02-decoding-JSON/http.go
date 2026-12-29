package main

import (
	"fmt"
	"net/http"
	"encoding/json"
)

func getIssues(url string) ([]Issue, error) {
	var issues []Issue
	res, err := http.Get(url)
	if err != nil {
		return nil, fmt.Errorf("error creating request: %w", err)
	}
	defer res.Body.Close()

	decoder := json.NewDecoder(res.Body)
	
	if err := decoder.Decode(&issues); err != nil{
		return nil, fmt.Errorf("error decoding response body: %w", err)
	}
	
	return issues, nil

	
}
