package main

import (
	"net/url"
	"fmt"
)

func getDomainNameFromURL(rawURL string) (string, error) {
	parsedURl, err := url.Parse(rawURL)
	if err != nil{
		
		return "", fmt.Errorf("error parsing url: %w", err)
	}
	return parsedURl.Hostname(), nil
}
