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

//go:build bytedance_tango && go1.19
// +build bytedance_tango,go1.19

package conv

import (
	"reflect"
	"tango/conv"
)

const convVersion = "runtime"

func toStringMap(from interface{}, preferredNumberKind reflect.Type, deepCopy bool) (map[string]interface{}, error) {
	// Tango's tcDereferencePtr can dereference a nil pointer before checking
	// for nil, e.g. a nil **T (where T is a struct) or a nil *map[K]V.
	// Inspect only the top-level pointer chain, not struct fields or map elements.
	// If the chain contains a nil pointer and its final static type is a struct
	// or map, return (nil, nil), matching the reflection implementation.
	// Delegate all other inputs, including a nil interface, to tango/conv so
	// its argument and conversion checks still apply.
	value := reflect.ValueOf(from)
	for value.IsValid() && value.Kind() == reflect.Ptr {
		if value.IsNil() {
			typ := value.Type().Elem()
			for typ.Kind() == reflect.Ptr {
				typ = typ.Elem()
			}
			if typ.Kind() == reflect.Struct || typ.Kind() == reflect.Map {
				return nil, nil
			}
			break
		}
		value = value.Elem()
	}
	c := &conv.Converter{NumKind: preferredNumberKind, DeepCopy: deepCopy}
	return c.ToStringMap(from)
}

func typeToType(from, to interface{}, deepCopy bool) error {
	c := &conv.Converter{DeepCopy: deepCopy}
	return c.TypeToType(from, to)
}
