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

//go:build !bytedance_tango || !go1.19
// +build !bytedance_tango !go1.19

package conv

import (
	"bytes"
	"encoding"
	"encoding/json"
	"fmt"
	"reflect"
	"sort"
	"strconv"
	"strings"
	"sync"
)

const (
	toOrig = iota
	toFloat64
	toJSONNumber
)

var (
	jsonNumberType = reflect.TypeOf(json.Number(""))
	interfaceType  = reflect.TypeOf([0]interface{}{}).Elem()
	float64Type    = reflect.TypeOf(float64(0))
)

func toStringMap(from interface{}, preferredNumberKind reflect.Type, deepCopy bool) (map[string]interface{}, error) {
	if from == nil {
		return nil, argumentError(0)
	}

	if data, typ := tcDereferencePtr(from); typ.Kind() != reflect.Struct && typ.Kind() != reflect.Map {
		return nil, argumentTypeError(0)
	} else if !data.IsValid() || (typ.Kind() == reflect.Map && data.IsNil()) {
		return nil, nil
	}

	c := getConverter().(*converter)
	switch preferredNumberKind {
	case interfaceType, nil:
		c.numberKind = toOrig
	case jsonNumberType:
		c.numberKind = toJSONNumber
	case float64Type:
		c.numberKind = toFloat64
	default:
		return nil, unsupportedConvertError(preferredNumberKind.String())
	}
	c.deepCopy = deepCopy
	var (
		ie  interface{}
		err error
	)

	// Sometimes a type does not implement json.Marshaler itself, but its pointer type implements json.Marshaler,
	// such as math/big.Int. At this time, when a value is a pointer type, we should pass the value itself to convertAny
	// instead of the dereferenced value.
	ie, err = c.convertAny(reflect.ValueOf(from), nil)
	putConverter(c)
	if err != nil {
		return nil, err
	}
	tm, ok := ie.(map[string]interface{})
	if !ok {
		return nil, fmt.Errorf("struct converting to map[string]interface{} failed")
	}
	return tm, nil
}

func convertNumber(p reflect.Value) interface{} {
	switch p.Type().Kind() {
	case reflect.Int:
		return int(p.Int())
	case reflect.Int8:
		return int8(p.Int())
	case reflect.Int16:
		return int16(p.Int())
	case reflect.Int32:
		return int32(p.Int())
	case reflect.Int64:
		return int64(p.Int())
	case reflect.Uint:
		return uint(p.Uint())
	case reflect.Uint8:
		return uint8(p.Uint())
	case reflect.Uint16:
		return uint16(p.Uint())
	case reflect.Uint32:
		return uint32(p.Uint())
	case reflect.Uint64:
		return uint64(p.Uint())
	case reflect.Uintptr:
		return uintptr(p.Uint())
	case reflect.Float64:
		return float64(p.Float())
	case reflect.Float32:
		return float32(p.Float())
	}
	return 0
}

func convertInt(c *converter, p reflect.Value) (interface{}, error) {
	if c.numberKind == toOrig {
		return convertNumber(p), nil
	}
	return c.convertToJSONObject(p.Interface())
}

func convertUint(c *converter, p reflect.Value) (interface{}, error) {
	if c.numberKind == toOrig {
		return convertNumber(p), nil
	}
	return c.convertToJSONObject(p.Interface())
}

func convertFloat(c *converter, p reflect.Value) (interface{}, error) {
	if c.numberKind == toOrig {
		return convertNumber(p), nil
	}
	return c.convertToJSONObject(p.Interface())
}

// maxExpand bounds how many times one embedded struct type is expanded, so
// self-referencing embedded pointers cannot recurse forever.
const maxExpand = 30

// structInfo lists the convertible fields of a struct type, shallowest first.
// keyPos maps an output key to the first (shallowest) entry using it.
type structInfo struct {
	fields []field
	keyPos map[string]int
}

// field describes one leaf field reached from the top-level struct.
type field struct {
	omitEmpty  bool
	export     bool
	typ        reflect.Type
	structType reflect.Type
	index      []int // path of field numbers from the top-level struct
	key        string
	depth      int
}

func indexToOffset(t reflect.Type, index []int) (reflect.Type, reflect.Type) {
	belonging := t
	for _, i := range index {
		for t.Kind() == reflect.Ptr {
			t = t.Elem()
			belonging = t // belonging must be struct type.
		}
		f := t.Field(i)
		t = f.Type
	}
	return belonging, t
}

func (c *converter) typeFastMapConvFields(t reflect.Type) *structInfo {
	fields := collectFields(t)
	info := &structInfo{fields: fields, keyPos: make(map[string]int, len(fields))}
	for i := range fields {
		f := &info.fields[i]
		f.structType, f.typ = indexToOffset(t, f.index)
		// Fields are ordered by depth, so the first entry for a key is the
		// shallowest one, which is the one Go field selection would pick.
		if _, dup := info.keyPos[f.key]; !dup {
			info.keyPos[f.key] = i
		}
	}
	return info
}

// splitJSONTag returns the name part of a json tag and its options.
func splitJSONTag(tag string) (name, opts string) {
	if i := strings.IndexByte(tag, ','); i >= 0 {
		return tag[:i], tag[i+1:]
	}
	return tag, ""
}

func hasJSONOption(opts, want string) bool {
	for opts != "" {
		option, remaining := splitJSONTag(opts)
		if option == want {
			return true
		}
		opts = remaining
	}
	return false
}

// collectFields walks t and the struct types embedded in it and returns the
// leaf fields ordered by embedding depth; fields at the same depth keep their
// declaration order.
func collectFields(t reflect.Type) []field {
	var out []field
	expanded := make(map[reflect.Type]int)
	var walk func(st reflect.Type, path []int, depth int)
	walk = func(st reflect.Type, path []int, depth int) {
		if expanded[st] > maxExpand {
			return
		}
		expanded[st]++
		for i, n := 0, st.NumField(); i < n; i++ {
			sf := st.Field(i)
			name, opts := splitJSONTag(sf.Tag.Get("json"))
			exported := sf.PkgPath == ""
			if name == "-" {
				name, exported = sf.Name, false
			}
			idx := append(append(make([]int, 0, len(path)+1), path...), i)
			et := sf.Type
			if et.Kind() == reflect.Ptr && et.Name() == "" {
				et = et.Elem()
			}
			if sf.Anonymous && name == "" && et.Kind() == reflect.Struct {
				// Untagged embedded struct: its fields are promoted.
				walk(et, idx, depth+1)
				continue
			}
			if name == "" {
				name = sf.Name
			}
			out = append(out, field{
				omitEmpty: hasJSONOption(opts, "omitempty"),
				export:    exported,
				index:     idx,
				key:       name,
				depth:     depth,
			})
		}
	}
	walk(t, nil, 0)
	sort.SliceStable(out, func(i, j int) bool { return out[i].depth < out[j].depth })
	return out
}

var jsonConvCache sync.Map // map[reflect.Type]*structInfo

func (c *converter) cachedTypeFastMapConvFields(t reflect.Type) *structInfo {
	if f, ok := jsonConvCache.Load(t); ok {
		return f.(*structInfo)
	}
	sf := c.typeFastMapConvFields(t)
	f, _ := jsonConvCache.LoadOrStore(t, sf)
	return f.(*structInfo)
}

func loadFieldAddr(p reflect.Value, f *field) reflect.Value {
	for _, i := range f.index {
		if p.Kind() == reflect.Ptr {
			if p.IsNil() {
				return reflect.Value{}
			}
			p = p.Elem()
		}
		p = p.Field(i)
	}
	return p
}

// omitted reports whether a field tagged omitempty should be dropped:
// false, 0, a nil pointer or interface, and an empty array, slice, map or string.
func omitted(v reflect.Value) bool {
	k := v.Kind()
	switch {
	case k == reflect.String || k == reflect.Slice || k == reflect.Map || k == reflect.Array:
		return v.Len() == 0
	case k == reflect.Ptr || k == reflect.Interface:
		return v.IsNil()
	case k == reflect.Bool:
		return !v.Bool()
	case k >= reflect.Int && k <= reflect.Int64:
		return v.Int() == 0
	case k >= reflect.Uint && k <= reflect.Uintptr:
		return v.Uint() == 0
	case k == reflect.Float32 || k == reflect.Float64:
		return v.Float() == 0
	}
	return false
}

func convertStruct(c *converter, p reflect.Value) (interface{}, error) {
	res := make(map[string]interface{})
	fmcStruct := c.cachedTypeFastMapConvFields(p.Type())
	for i := range fmcStruct.fields {
		f := &fmcStruct.fields[i]
		if !f.export {
			continue
		}
		fp := loadFieldAddr(p, f)
		if !fp.IsValid() {
			continue
		}
		if f.omitEmpty && omitted(fp) {
			continue
		}
		o, err := c.convertAny(fp, f.typ)
		if err != nil {
			return reflect.Value{}, err
		}
		res[f.key] = o
	}
	return res, nil
}

var trueStr = "true"
var falseStr = "false"

func boolToString(fp reflect.Value) string {
	if fp.Bool() {
		return trueStr
	}
	return falseStr
}

func intToString(fp reflect.Value) string {
	i := fp.Int()
	return strconv.FormatInt(i, 10)
}

func uintToString(fp reflect.Value) string {
	i := fp.Uint()
	return strconv.FormatUint(i, 10)
}

func (c *converter) convertAnyToString(from reflect.Value) (string, error) {
	if !from.IsValid() {
		return "", nil
	}
	switch from.Kind() {
	case reflect.String:
		return from.String(), nil
	case reflect.Bool:
		return boolToString(from), nil
	case reflect.Int, reflect.Int8, reflect.Int16, reflect.Int32, reflect.Int64:
		return intToString(from), nil
	case reflect.Uint, reflect.Uint8, reflect.Uint16, reflect.Uint32, reflect.Uint64, reflect.Uintptr:
		return uintToString(from), nil
	case reflect.Interface, reflect.Ptr:
		return c.convertAnyToString(from.Elem())
	default:
		return "", unsupportedConvertError(fmt.Sprintf("%s to string", from.Type().String()))
	}
}

// convert map into map[string]interface{}
// no conversion if the input map is a map[string]interface{}
func convertMap(c *converter, p reflect.Value) (interface{}, error) {
	if p.IsNil() {
		return nil, nil
	}
	res := make(map[string]interface{}, p.Len())
	for _, k := range p.MapKeys() {
		v := p.MapIndex(k)
		o, err := c.convertAny(v, nil)
		if err != nil {
			return nil, err
		}
		str, err := c.convertAnyToString(k)
		if err != nil {
			return nil, err
		}
		res[str] = o
	}
	return res, nil
}

// p points to a slice
// p is the start of the array
func convertSeq(c *converter, p reflect.Value) (interface{}, error) {
	if p.Kind() == reflect.Slice && p.IsNil() {
		return nil, nil
	}
	l := p.Len()
	a := make([]interface{}, l)
	for i := 0; i < l; i++ {
		e := p.Index(i)
		o, err := c.convertAny(e, nil)
		if err != nil {
			return nil, err
		}
		a[i] = o
	}
	return a, nil
}

var (
	marshalerType     = reflect.TypeOf((*json.Marshaler)(nil)).Elem()
	textMarshalerType = reflect.TypeOf((*encoding.TextMarshaler)(nil)).Elem()
)

func (c *converter) convertAny(ptr reflect.Value, typ reflect.Type) (interface{}, error) {
	if !ptr.IsValid() {
		return nil, nil
	}
	if typ == nil {
		typ = ptr.Type()
	}
	if typ.Implements(marshalerType) && (ptr.Kind() != reflect.Ptr || !ptr.IsNil()) {
		if o, ok := ptr.Interface().(json.Marshaler); ok {
			return c.convertToJSONObject(&o)
		}
		var o json.Marshaler = nil
		return c.convertToJSONObject(&o)
	}
	if typ.Implements(textMarshalerType) && (ptr.Kind() != reflect.Ptr || !ptr.IsNil()) {
		if o, ok := ptr.Interface().(encoding.TextMarshaler); ok {
			return c.convertToJSONObject(&o)
		}
		var o encoding.TextMarshaler = nil
		return c.convertToJSONObject(&o)
	}

	switch typ.Kind() {
	case reflect.Bool:
		return ptr.Bool(), nil
	case reflect.Int, reflect.Int8, reflect.Int16, reflect.Int32, reflect.Int64:
		return convertInt(c, ptr)
	case reflect.Uint, reflect.Uintptr, reflect.Uint8, reflect.Uint16, reflect.Uint32, reflect.Uint64:
		return convertUint(c, ptr)
	case reflect.Float32, reflect.Float64:
		return convertFloat(c, ptr)
	case reflect.String:
		return c.convertToJSONObject(ptr.Interface())
	case reflect.Interface, reflect.Ptr:
		return c.convertAny(ptr.Elem(), nil)
	case reflect.Struct:
		return convertStruct(c, ptr)
	case reflect.Map:
		return convertMap(c, ptr)
	case reflect.Slice, reflect.Array:
		return convertSeq(c, ptr)
	default:
		return nil, unsupportedTypeError(typ.Name())
	}
}

func (c *converter) convertToJSONObject(ptr interface{}) (interface{}, error) {
	b, err := json.Marshal(ptr)
	if err != nil {
		return reflect.Value{}, err
	}
	var res interface{}
	d := json.NewDecoder(bytes.NewReader(b))
	if c.numberKind == toJSONNumber {
		d.UseNumber()
	}
	if err = d.Decode(&res); err != nil {
		return reflect.Value{}, err
	}
	return res, nil
}

func tcDereferencePtr(to interface{}) (ptr reflect.Value, typ reflect.Type) {
	ptr = reflect.ValueOf(to)
	typ = ptr.Type()
	for typ.Kind() == reflect.Ptr {
		if ptr.IsValid() {
			ptr = ptr.Elem()
		}
		typ = typ.Elem()
	}
	return
}

type converter struct {
	numberKind uint8
	deepCopy   bool
}

var convertPool = sync.Pool{New: newConverter}

func getConverter() interface{} {
	return convertPool.Get()
}

func putConverter(c interface{}) {
	convertPool.Put(c)
}

func newConverter() interface{} {
	c := new(converter)
	return c
}

type argumentError int
type argumentTypeError int
type unsupportedTypeError string
type unsupportedConvertError string

var tcNum = []string{"first", "second"}

func (err argumentError) Error() string {
	n := int(err)
	if 0 <= n && n < len(tcNum) {
		return "The " + tcNum[n] + " argument is nil"
	}
	return "Argument is nil"
}

func (err argumentTypeError) Error() string {
	if int(err) == 0 {
		return "Argument is not struct type, map type or pointer to them"
	} else if int(err) == 1 {
		return "TypeToType: the second argument should be a pointer"
	}
	return ""
}

func (err unsupportedTypeError) Error() string {
	return "Unsupported type: " + string(err)
}

func (err unsupportedConvertError) Error() string {
	return "Unsupported NumKind: " + string(err)
}
