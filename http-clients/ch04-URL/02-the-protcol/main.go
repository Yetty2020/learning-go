package main

import "fmt"

func getMailtoLinkForEmail(email string) string {
	mail := fmt.Sprintf("mailto:%s", email)
	return mail
	
}
