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

package conv

import (
	"encoding"
	"encoding/json"
	"math/big"
	"reflect"
	"strconv"
	"testing"
)

// Each type below implements json.Marshaler or encoding.TextMarshaler on
// either the value or the pointer receiver, so the tests can check that
// ToStringMap honors the same method sets as encoding/json.

type jsonByValue struct{ n int }

func (v jsonByValue) MarshalJSON() ([]byte, error) {
	return json.Marshal(map[string]int{"byValue": v.n})
}

type jsonByPtr struct{ n int }

func (p *jsonByPtr) MarshalJSON() ([]byte, error) {
	if p == nil {
		return []byte(`"nil jsonByPtr"`), nil
	}
	return json.Marshal([]int{p.n, p.n * 2})
}

type textByValue uint8

func (v textByValue) MarshalText() ([]byte, error) {
	return []byte("text-value-" + strconv.Itoa(int(v))), nil
}

type textByPtr string

func (p *textByPtr) MarshalText() ([]byte, error) {
	if p == nil {
		return []byte("nil textByPtr"), nil
	}
	return []byte("text-ptr-" + string(*p)), nil
}

func TestStructMarshaler(t *testing.T) {
	type st struct {
		F interface{}
	}
	testStructToMapFast(t, st{big.NewInt(1235612351325)})
}

func TestMarshalerReceivers(t *testing.T) {
	tp := textByPtr("x")
	in := struct {
		JV  jsonByValue
		JVP *jsonByValue
		JP  jsonByPtr
		JPP *jsonByPtr
		TV  textByValue
		TVP *textByValue
		TP  textByPtr
		TPP *textByPtr
	}{
		JV:  jsonByValue{1},
		JVP: &jsonByValue{2},
		JP:  jsonByPtr{3},
		JPP: &jsonByPtr{4},
		TV:  5,
		TVP: new(textByValue),
		TP:  "y",
		TPP: &tp,
	}
	testStructToMapFast(t, in)
}

func TestMarshalerSpecialCharacters(t *testing.T) {
	type wrap struct {
		A interface{}
		B interface{}
	}
	testStructToMapFast(t, wrap{jsonByValue{-7}, textByValue(255)})
	s := textByPtr(`<a href="&">`)
	testStructToMapFast(t, wrap{&s, &jsonByPtr{0}})
}

func TestNilMarshalers(t *testing.T) {
	cases := []interface{}{
		struct{ J json.Marshaler }{},
		struct{ T encoding.TextMarshaler }{},
		struct{ J json.Marshaler }{(*jsonByPtr)(nil)},
		struct{ T encoding.TextMarshaler }{(*textByPtr)(nil)},
		struct{ I interface{} }{(*jsonByPtr)(nil)},
		struct{ I interface{} }{(*textByPtr)(nil)},
		struct{ I interface{} }{textByPtr("")},
	}
	for _, c := range cases {
		testStructToMapFast(t, c)
	}
}

type objectString int

func (*objectString) MarshalJSON() ([]byte, error) {
	return []byte(`{"aa":"bb"}`), nil
}

func TestEmptyMarshaler(t *testing.T) {
	var s = struct {
		V3 *objectString
	}{
		V3: new(objectString),
	}
	testStructToMapFast(t, s)
}

func TestMarshalText(t *testing.T) {
	var s = big.NewInt(123)
	c := &Converter{NumKind: reflect.TypeOf(json.Number(""))}
	m1, _ := convertToMapJson(s, defaultConvert)
	m2, _ := c.ToStringMap(s)
	expectEqual(t, reflect.DeepEqual(m1, m2), true)
}
