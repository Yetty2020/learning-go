package main

func addEmailsToQueue(emails []string) chan string {

	emailLen := len(emails)
	ch := make(chan string, emailLen)

	// for i := 0; i < emailLen; i ++{
	// 	ch <- emails[i]
	// }

	for _, email := range emails{
		ch <- email
	}

	return ch


	// ?
}
