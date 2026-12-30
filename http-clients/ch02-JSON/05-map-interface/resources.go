package main

import (
	"encoding/json"
	"fmt"
	"net/http"
	"sort"
)

func getResources(url string) ([]map[string]any, error) {
	var resources []map[string]any

	res, err := http.Get(url)
	if err != nil {
		return resources, err
	}

	defer res.Body.Close()

	decoder := json.NewDecoder(res.Body)

	if err := decoder.Decode(&resources); err != nil{
		return nil, fmt.Errorf("")
	}
	return resources, nil



}

func logResources(resources []map[string]any) {
	var formattedStrings []string

	for _, resource := range resources{
		for x, item := range resource{
			appendStrings := fmt.Sprintf("Key: %s - Value: %v", x, item)
		formattedStrings = append(formattedStrings, appendStrings)
			
		}
			
	}

	

	sort.Strings(formattedStrings)

	for _, str := range formattedStrings {
		fmt.Println(str)
	}
}
