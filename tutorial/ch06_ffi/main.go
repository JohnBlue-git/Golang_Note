package main

/*
#cgo CXXFLAGS: -std=c++17
#include <stdlib.h>
#include "native.h"
*/
import "C"

import (
	"errors"
	"fmt"
	"log"
	"unsafe"
)

func addThroughC(left, right int64) (int64, error) {
	var result C.int64_t
	if C.c_add_i64(C.int64_t(left), C.int64_t(right), &result) == 0 {
		return 0, errors.New("C addition overflow")
	}
	return int64(result), nil
}

func manhattanThroughC(x, y int32) int64 {
	point := C.c_point{x: C.int32_t(x), y: C.int32_t(y)}
	return int64(C.c_manhattan(point))
}

func cStringByteLength(value string) int {
	cString := C.CString(value)
	defer C.free(unsafe.Pointer(cString))
	return int(C.c_string_byte_length(cString))
}

func addThroughCpp(left, right int64) (int64, error) {
	var result C.int64_t
	if C.cpp_add_i64(C.int64_t(left), C.int64_t(right), &result) == 0 {
		return 0, errors.New("C++ addition overflow")
	}
	return int64(result), nil
}

func manhattanThroughCpp(x, y int32) int64 {
	point := C.c_point{x: C.int32_t(x), y: C.int32_t(y)}
	return int64(C.cpp_manhattan(point))
}

func cppStringByteLength(value string) int {
	cString := C.CString(value)
	defer C.free(unsafe.Pointer(cString))
	return int(C.cpp_string_byte_length(cString))
}

func main() {
	sumC, err := addThroughC(2, 3)
	if err != nil {
		log.Fatal(err)
	}
	fmt.Println("sum via C:", sumC)
	fmt.Println("Manhattan distance via C:", manhattanThroughC(-3, 4))
	fmt.Println("C string byte length:", cStringByteLength("Go界"))
	sumCpp, err := addThroughCpp(2, 3)
	if err != nil {
		log.Fatal(err)
	}
	fmt.Println("sum via C++:", sumCpp)
	fmt.Println("Manhattan distance via C++:", manhattanThroughCpp(-3, 4))
	fmt.Println("C++ string byte length:", cppStringByteLength("Go界"))
}
