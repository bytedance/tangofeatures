// Copyright (c) 2024 ByteDance Ltd. and/or its affiliates
//
// Licensed under the Apache License, Version 2.0 (the "License");
// you may not use this file except in compliance with the License.
// You may obtain a copy of the License at
//
//     http://www.apache.org/licenses/LICENSE-2.0
//
// Unless required by applicable law or agreed to in writing, software
// distributed under the License is distributed on an "AS IS" BASIS,
// WITHOUT WARRANTIES OR CONDITIONS OF ANY KIND, either express or implied.
// See the License for the specific language governing permissions and
// limitations under the License.

// Package conv converts structs and maps to map[string]interface{} and copies
// values between compatible types. With Tango it uses the runtime implementation
// in tango/conv; with the standard Go toolchain it falls back to reflection.
package conv

import (
	"reflect"
)

// Converter is used to control the behavior of data conversion.
// NumKind controls how numeric values are converted by ToStringMap.
// By default (nil), numeric values retain their original types.
// Set NumKind to reflect.TypeOf(float64(0)) or reflect.TypeOf(json.Number(""))
// to convert numeric values to float64 or json.Number, respectively.
// DeepCopy specifies whether to copy the data even though it already satisfies the requirements of the output format.
// Default value of DeepCopy is false which means we skip some conversion of elements when doing []interface{} -> []interface{},
// map[string]interface{} -> map[string]interface{}, bool -> bool, floatX -> floatX, intX -> intX, uintX -> uintX, string -> string,
// and we will get less cpu and memory usage.
type Converter struct {
	NumKind  reflect.Type
	DeepCopy bool
}

// ToStringMap does a data conversion. It converts argument to be map[string]interface{}.
// API specification:
// 1.Arguments should be struct types, map types, or pointers to them.
// 2.Fields or elements should not be complex64, complex128, chan, func, or unsafePointer.
// e.g.
//
//	type A struct {
//	  F1 complex64
//	  F2 complex128
//	  F3 chan int
//	  F4 func()
//	  F5 unsafe.Pointer
//	}
//
// Arguments shouldn't be types of struct A.
//
//	type B struct {
//	  F1  bool
//	  F2  int
//	  F3  int8
//	  F4  int16
//	  F5  int32
//	  F6  int64
//	  F7  uint
//	  F8  uint8
//	  F9  uint16
//	  F10 uint32
//	  F11 uint64
//	  F12 uintptr
//	  F13 float32
//	  F14 float64
//	  F15 [5]int
//	  F16 []int
//	  F17 interface{}
//	  F18 map[int]string
//	  F19 *int
//	  F20 string
//	  F21 C
//	}
//
//	type C struct { F1 string }
//
// Arguments can be types of struct B.
// 3.We convert int8, uint8, int16, uint16, int32, uint32, int64, uint64,
// int, uint, uintptr, float32, and float64 to the original type, which means
// int8 -> int8, int16 -> int16... by default, not all to float64 as encoding/json.
// You can change this by setting NumKind to reflect.TypeOf(float64(0)) or reflect.TypeOf(json.Number("")).
// 4.The argument is guaranteed by the caller to have no circular references.
// e.g., the following should not happen:
// type A struct { B1 *B }
// type B struct { A1 *A }
// Arguments shouldn't be types of struct A or struct B.
// 5.The key type of map can only be bool, int, int8, int16, int32, int64, uint, uint8, uint16,
// uint32, uint64, uintptr, string, interface to them, or pointer to them.
func (c *Converter) ToStringMap(from interface{}) (map[string]interface{}, error) {
	return toStringMap(from, c.NumKind, c.DeepCopy)
}

// TypeToType does a deep copy or converts one type to another.
// API specification:
// 1.TypeToType doesn't copy un-exported field or field tagged as json:"-" by default,
// but you can set Converter.DeepCopy true to copy all field.
// 2.Instead of reporting an error, TypeToType ignores it if we do an incorrect type conversion.
// e.g., type of "from" is map[string]interface{} and type of "to" is int.
// TypeToType does nothing and no error return.
// 3.The current legal conversions are as follows:
// structX1 -> structX2
// map[X1]['X1] -> map[X2]['X2]
// slice[X1] -> slice[X2]
// array[X1] -> array[X2]
// interfaceX1 -> interfaceX2
// pointerX1 -> pointerX2
// X1 -> X2, X1 can be pointer type whose element type is X2, interface type whose dynamic type is X2, or same as X2.
// X2 can be intX, uintX, floatX, structX, sliceX, arrayX, mapX, or interfaceX.
// 4.Bidirectional conversion of numeric types(such as int32 <-> int64, float32 <-> float64) will occur promotion or truncation.
// The result is equivalent to the following code in golang code:
// var from Y
// var to X = X(from)
// X, Y can be any of uint8, uint16, uint32, uint64, int, int8, int16, int32, int64, uint, uintptr, float32, float64.
// 5.The second argument should be pointer type.
func (c *Converter) TypeToType(from interface{}, to interface{}) error {
	return typeToType(from, to, c.DeepCopy)
}
