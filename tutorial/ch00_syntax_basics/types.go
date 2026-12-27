package main

import "unicode/utf8"

const DefaultPort = 8080

type UserID uint64
type Temperature float64

func increment(value *int) {
	(*value)++
}

func fahrenheit(celsius Temperature) Temperature {
	return celsius*9/5 + 32
}

func byteLength(text string) int {
	return len(text)
}

func runeLength(text string) int {
	return utf8.RuneCountInString(text)
}
