package main

/*
#cgo CXXFLAGS: -std=c++17
#include <stdlib.h>
#include "native.h"
*/
import "C"

import (
	"fmt"
	"unsafe"
)

func addThroughC(left, right int64) int64 {
	return int64(C.c_add_i64(C.int64_t(left), C.int64_t(right)))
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

func addThroughCpp(left, right int64) int64 {
	return int64(C.cpp_add_i64(C.int64_t(left), C.int64_t(right)))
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
	fmt.Println("sum via C:", addThroughC(2, 3))
	fmt.Println("Manhattan distance via C:", manhattanThroughC(-3, 4))
	fmt.Println("C string byte length:", cStringByteLength("Go界"))
	fmt.Println("sum via C++:", addThroughCpp(2, 3))
	fmt.Println("Manhattan distance via C++:", manhattanThroughCpp(-3, 4))
	fmt.Println("C++ string byte length:", cppStringByteLength("Go界"))
}
