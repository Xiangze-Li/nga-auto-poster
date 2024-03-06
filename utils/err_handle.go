package utils

import "log"

func ExitOnError(err error) {
	if err != nil {
		log.Fatalln(err)
	}
}

func Must[T any](x T, err error) T {
	ExitOnError(err)
	return x
}

func Must0(err error) {
	ExitOnError(err)
}
