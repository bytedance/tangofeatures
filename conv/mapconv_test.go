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
	"encoding/json"
	"fmt"
	"math/rand"
	"reflect"
	"strings"
	"testing"
)

var r = rand.New(rand.NewSource(99))

func convertToMapJson(from interface{}, c *Converter) (map[string]interface{}, error) {
	var m = make(map[string]interface{})
	jsonContextData, err := json.Marshal(from)
	if err != nil {
		return nil, err
	}
	dec := json.NewDecoder(strings.NewReader(string(jsonContextData)))
	dec.UseNumber()
	if err = dec.Decode(&m); err != nil {
		return nil, err
	}
	return m, nil
}

func testRandomMap(t *testing.T, total int, fn func(c *Converter, from interface{}) (map[string]interface{}, error)) {
	if total == 0 {
		total = 1
	}
	initSize := r.Intn(total)
	var from = make(map[string]interface{}, initSize)
	for i := 0; i < total; i++ {
		from[fmt.Sprintf("k%d", i)] = float64(i)
	}

	to, err := fn(&Converter{DeepCopy: true}, from)
	expectEqual(t, err == nil, true, err)
	expectEqual(t, reflect.DeepEqual(from, to), true)
}

func createStringInterfaceMap(total int) map[string]interface{} {
	var m = make(map[string]interface{}, total)
	for i := 0; i < total; i++ {
		m[fmt.Sprintf("k%d", i)] = float64(i)
	}
	return m
}

func testRandomMapMap(t *testing.T, total int, fn func(c *Converter, from interface{}) (map[string]interface{}, error)) {
	if total == 0 {
		total = 1
	}
	initSize := r.Intn(total)
	var from = make(map[string]interface{}, initSize)
	for i := 0; i < total; i++ {
		from[fmt.Sprintf("k%d", i)] = createStringInterfaceMap(i)
	}

	to, err := fn(&Converter{DeepCopy: true}, from)
	expectEqual(t, err == nil, true, err)
	expectEqual(t, reflect.DeepEqual(from, to), true)
}

func TestEmptyStringFast(t *testing.T) {
	a := make(map[string]interface{})
	a["aa"] = json.Number("1")
	a["bb"] = json.Number("2")
	c := &Converter{NumKind: reflect.TypeOf(json.Number(""))}
	checkJSONEqual(t, c, a)
}

func TestEmptyString(t *testing.T) {
	a := make(map[string]interface{})
	a["aa"] = json.Number("1")
	a["bb"] = json.Number("2")
	c := &Converter{NumKind: reflect.TypeOf(json.Number("")), DeepCopy: true}
	checkJSONEqual(t, c, a)
}

func TestRandomMap(t *testing.T) {
	for i := 0; i < 1000; i++ {
		testRandomMap(t, r.Intn(100), (*Converter).ToStringMap)
		testRandomMapMap(t, r.Intn(100), (*Converter).ToStringMap)
	}
}

func BenchmarkRandomMap(t *testing.B) {
	from := createInterfaceMap(100)
	t.ResetTimer()
	for i := 0; i < t.N; i++ {
		c := &Converter{DeepCopy: true}
		c.ToStringMap(from)
	}
}

func createInterfaceMap(total int) map[interface{}]interface{} {
	var from = make(map[interface{}]interface{}, total)
	for i := 0; i < total; i++ {
		from[fmt.Sprintf("k%d", i)] = i
	}
	return from
}

var T = 27

func BenchmarkCreateAndConvertToInterfaceMap(b *testing.B) {
	from := createInterfaceMap(T)
	c := &Converter{DeepCopy: true}
	b.ResetTimer()
	for i := 0; i < b.N; i++ {
		c.ToStringMap(from)
	}
}

func BenchmarkCreateAndConvertToInterfaceMapDirectly(b *testing.B) {
	from := createInterfaceMap(T)
	b.ResetTimer()
	for i := 0; i < b.N; i++ {
		var to = make(map[interface{}]interface{}, T)
		for k, v := range from {
			to[k] = v
		}
	}
}

func TestPointerCopyOnWrite(t *testing.T) {
	type record struct {
		Name  string  `thrift:"name,1" json:"name"`
		ID    string  `thrift:"id,2" json:"id"`
		Kind  string  `thrift:"kind,3" json:"kind"`
		Extra *string `thrift:"extra,4" json:"extra,omitempty"`
	}
	s1 := record{}
	var data = `{"name":"example","extra":"{\"source\":\"test\",\"enabled\":1,\"version\":2}","id":"123","kind":"sample","status_code":0,"status_message":"ok"}`
	d1 := json.NewDecoder(strings.NewReader(data))
	err := d1.Decode(&s1)
	expectEqual(t, err == nil, true, err)
	c := &Converter{DeepCopy: false, NumKind: reflect.TypeOf(json.Number(""))}
	s3, err := convertToMapJson(&s1, c)
	expectEqual(t, err == nil, true, err)
	s2, err := c.ToStringMap(s1)
	expectEqual(t, err == nil, true, err)
	s2["extra"] = s1.Extra
	s2, err = c.ToStringMap(s2)
	expectEqual(t, err == nil, true, err)
	expectEqual(t, reflect.DeepEqual(s3, s2), true)
}

func TestUserConf(t *testing.T) {
	conf := map[interface{}]interface{}{}
	conf["1234"] = "1234"
	c := &Converter{NumKind: reflect.TypeOf(json.Number(""))}
	_, err := c.ToStringMap(&conf)
	expectEqual(t, err == nil, true, err)
}

func TestEmptyMap(t *testing.T) {
	var conf map[interface{}]interface{}
	c := &Converter{NumKind: reflect.TypeOf(json.Number(""))}
	_, err := c.ToStringMap(&conf)
	if err != nil {
		t.Fatal("ConvertStructToMap failed")
	}
}

func TestArgument(t *testing.T) {
	c := &Converter{NumKind: reflect.TypeOf(json.Number(""))}
	_, err := c.ToStringMap(nil)
	if !strings.Contains(err.Error(), "The first argument is nil") {
		t.Fatal("ConvertStructToMap failed")
	}
}

func TestToStringMapPointerInputs(t *testing.T) {
	type record struct{ Value int }
	var nilRecord *record
	var nilDoubleRecord **record
	var nilTripleRecord ***record
	var nilMap map[string]int
	var nilMapPointer *map[string]int
	var nilDoubleMap **map[string]int
	value := &record{Value: 7}
	valuePointer := &value
	values := map[string]int{"Value": 7}
	valuesPointer := &values
	cases := []struct {
		name  string
		input interface{}
		want  map[string]interface{}
	}{
		{"nil_struct_pointer", nilRecord, nil},
		{"nil_double_struct_pointer", nilDoubleRecord, nil},
		{"nil_triple_struct_pointer", nilTripleRecord, nil},
		{"indirect_nil_struct_pointer", &nilRecord, nil},
		{"indirect_nil_double_struct_pointer", &nilDoubleRecord, nil},
		{"nil_map", nilMap, nil},
		{"pointer_to_nil_map", &nilMap, nil},
		{"nil_map_pointer", nilMapPointer, nil},
		{"nil_double_map_pointer", nilDoubleMap, nil},
		{"indirect_nil_map_pointer", &nilMapPointer, nil},
		{"struct_pointer", value, map[string]interface{}{"Value": 7}},
		{"double_struct_pointer", valuePointer, map[string]interface{}{"Value": 7}},
		{"triple_struct_pointer", &valuePointer, map[string]interface{}{"Value": 7}},
		{"map_pointer", valuesPointer, map[string]interface{}{"Value": 7}},
		{"double_map_pointer", &valuesPointer, map[string]interface{}{"Value": 7}},
	}
	for _, tc := range cases {
		t.Run(tc.name, func(t *testing.T) {
			for _, deepCopy := range []bool{false, true} {
				got, err := (&Converter{DeepCopy: deepCopy}).ToStringMap(tc.input)
				if err != nil || !reflect.DeepEqual(got, tc.want) {
					t.Fatalf("ToStringMap(%T), DeepCopy=%t: got (%v, %v), want (%v, nil)", tc.input, deepCopy, got, err, tc.want)
				}
			}
		})
	}
}

func TestToStringMapJSONTagOptions(t *testing.T) {
	options := []string{
		"", "omitempty", "unknown,omitempty", "omitempty,unknown",
		"notomitempty", "omitemptyOther", "prefixomitempty", "unknown,notomitempty",
	}
	for _, option := range options {
		t.Run("options="+option, func(t *testing.T) {
			typ := reflect.StructOf([]reflect.StructField{{
				Name: "Value",
				Type: reflect.TypeOf(int(0)),
				Tag:  reflect.StructTag(fmt.Sprintf(`json:"value,%s"`, option)),
			}})
			for _, value := range []int64{0, 7} {
				input := reflect.New(typ).Elem()
				input.Field(0).SetInt(value)
				for _, deepCopy := range []bool{false, true} {
					c := &Converter{NumKind: reflect.TypeOf(json.Number("")), DeepCopy: deepCopy}
					checkJSONEqual(t, c, input.Interface())
				}
			}
		})
	}
}
