package main

import "log"

func must[T any](t T, err error) T {
	if err != nil {
		log.Fatal(err)
	}
	return t
}
