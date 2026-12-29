package main

import (
	"encoding/json"
	"fmt"
)

func marshalAll[T any](items []T) ([][]byte, error) {

	s := make([][]byte, 0, len(items))
	for _, data := range items{
		bytes, err := json.Marshal(data)
		if err != nil{
			return nil, fmt.Errorf("error marshalling request: %w", err)
			
		}
		
		s = append(s, bytes)
	}
	return s, nil

}
