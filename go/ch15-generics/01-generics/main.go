package main

func getLast[T any](s []T) T {
	var myZero T
	lastIndex := len(s) - 1

	if len(s) == 0{
		return myZero
	}

	return s[lastIndex]

}
