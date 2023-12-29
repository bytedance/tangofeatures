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

//go:generate go run gen.go

import (
	"fmt"
	"math"
	"reflect"
	"sync"
	"unsafe"
)

const convVersion = "reflect"

func (c *converter) handleInterface(from, to reflect.Value, ft reflect.Type) error {
	te := to.Elem()
	if !te.IsValid() || !te.CanSet() {
		var newTo reflect.Value
		// Here is to get the type of "to".
		if tt := reflect.TypeOf(to.Interface()); tt != nil {
			newTo = reflect.New(tt).Elem()
			newTo.Set(te)
		} else {
			newTo = reflect.New(ft).Elem()
		}
		if err := c.typeToType(from, newTo, ft, newTo.Type()); err != nil {
			return err
		}
		to.Set(newTo)
		return nil
	}
	return c.typeToType(from, to.Elem(), ft, to.Elem().Type())
}

func handlePtr(t reflect.Type, p reflect.Value) (reflect.Type, reflect.Value) {
	pe := p.Elem()
	if !pe.IsValid() || !pe.CanSet() {
		p.Set(reflect.New(t.Elem()))
	}
	return t.Elem(), p.Elem()
}

func (c *converter) baseToBase(from, to reflect.Value, ft, tt reflect.Type) error {
	tk := tt.Kind()
	switch tk {
	case reflect.Bool:
		if ft.Kind() != tt.Kind() {
			return nil
		}
		*(*bool)(unsafe.Pointer(to.Addr().Pointer())) = from.Bool()
	case reflect.Interface:
		return c.handleInterface(from, to, ft)
	case reflect.Ptr:
		tt, to = handlePtr(tt, to)
		return c.typeToType(from, to, ft, tt)
	case reflect.String:
		if ft.Kind() != tt.Kind() {
			return nil
		}
		*(*string)(unsafe.Pointer(to.Addr().Pointer())) = from.String()
	default:
		fk := ft.Kind()
		if fk > reflect.Float64 || tk > reflect.Float64 {
			return nil
		}
		setNumber(to, from)
	}
	return nil
}

func (c *converter) interfaceToInterface(from, to reflect.Value, tt reflect.Type) error {
	fe := from.Elem()
	if !fe.IsValid() {
		return nil
	}
	switch tt.Kind() {
	case reflect.Interface:
		return c.handleInterface(fe, to, fe.Type())
	default:
		return c.typeToType(fe, to, fe.Type(), tt)
	}
}

type structToStructAddress struct {
	from     *structInfo
	to       *structInfo
	toToFrom [][2]int
}

var structToStructCache sync.Map // map[[2]*_type]*structToStructAddress

func (c *converter) cachedStructToStructIndex(ft, tt reflect.Type) *structToStructAddress {
	if f, ok := structToStructCache.Load([2]reflect.Type{ft, tt}); ok {
		return f.(*structToStructAddress)
	}
	var sts structToStructAddress
	ffmc := c.cachedTypeFastMapConvFields(ft)
	tfmc := c.cachedTypeFastMapConvFields(tt)
	sts.from = ffmc
	sts.to = tfmc
	if ft != tt {
		for i := range tfmc.fields {
			tf := &tfmc.fields[i]
			if idx, ok := ffmc.keyPos[tf.key]; ok {
				sts.toToFrom = append(sts.toToFrom, [2]int{i, idx})
			}
		}
	} else {
		for i := range tfmc.fields {
			sts.toToFrom = append(sts.toToFrom, [2]int{i, i})
		}
	}
	structToStructCache.LoadOrStore([2]reflect.Type{ft, tt}, &sts)
	return &sts
}

func loadFieldAddrWithNewObject(p reflect.Value, f *field) reflect.Value {
	for _, i := range f.index {
		if p.Kind() == reflect.Ptr {
			if p.IsNil() {
				*(*unsafe.Pointer)(unsafe.Pointer(p.Addr().Pointer())) = unsafe.Pointer(reflect.New(f.structType).Pointer())
			}
			p = p.Elem()
		}
		p = p.Field(i)
	}
	return p
}

func (c *converter) structToStruct(from, to reflect.Value, ft, tt reflect.Type) error {
	switch tt.Kind() {
	case reflect.Struct:
		sts := c.cachedStructToStructIndex(ft, tt)
		for i := range sts.toToFrom {
			ff := &sts.from.fields[sts.toToFrom[i][1]]
			tf := &sts.to.fields[sts.toToFrom[i][0]]
			if !c.deepCopy && !(ff.export && tf.export) {
				continue
			}
			fp := loadFieldAddr(from, ff)
			if !fp.IsValid() {
				continue // embedded pointer field is nil
			}
			tp := loadFieldAddrWithNewObject(to, tf)
			if !c.deepCopy && fp.IsZero() {
				continue
			}
			if err := c.typeToType(fp, tp, ff.typ, tf.typ); err != nil {
				return err
			}
		}
	case reflect.Interface:
		return c.handleInterface(from, to, ft)
	case reflect.Ptr:
		tt, to = handlePtr(tt, to)
		return c.typeToType(from, to, ft, tt)
	default:
		// Ignore conversions we cannot handle; do not return an error.
		return nil
	}
	return nil
}

func (c *converter) mapToMap(from, to reflect.Value, ft, tt reflect.Type) error {
	switch tt.Kind() {
	case reflect.Map:
		if from.IsNil() {
			return nil
		}
		if to.IsNil() {
			to.Set(reflect.MakeMap(tt))
		}
		for _, k := range from.MapKeys() {
			v := from.MapIndex(k)
			tk := reflect.New(tt.Key()).Elem()
			te := reflect.New(tt.Elem()).Elem()
			if err := c.typeToType(k, tk, k.Type(), tk.Type()); err != nil {
				return err
			}
			if err := c.typeToType(v, te, v.Type(), te.Type()); err != nil {
				return err
			}
			to.SetMapIndex(tk, te)
		}
	case reflect.Interface:
		return c.handleInterface(from, to, ft)
	case reflect.Ptr:
		tt, to = handlePtr(tt, to)
		return c.typeToType(from, to, ft, tt)
	default:
		// Ignore conversions we cannot handle; do not return an error.
		return nil
	}
	return nil
}

func (c *converter) sliceToSlice(from, to reflect.Value, ft, tt reflect.Type) error {
	switch tt.Kind() {
	case reflect.Slice:
		// slice may be nil,
		// we should make interface to be nil.
		if from.IsNil() {
			return nil
		}
		var oldTo reflect.Value
		if to.Len() != 0 {
			oldTo = reflect.MakeSlice(tt, to.Len(), to.Cap())
			reflect.Copy(oldTo, to)
			to.Set(reflect.MakeSlice(tt, to.Len(), to.Cap()))
		} else {
			to.Set(reflect.MakeSlice(tt, from.Len(), from.Cap()))
		}
		l := int(math.Min(float64(to.Len()), float64(from.Len())))
		for i := 0; i < l; i++ {
			fe := from.Index(i)
			te := to.Index(i)
			if err := c.typeToType(fe, te, ft.Elem(), tt.Elem()); err != nil {
				return err
			}
		}
		if to.Len() <= from.Len() {
			return nil
		}
		for i := l; i < to.Len(); i++ {
			fe := oldTo.Index(i)
			te := to.Index(i)
			te.Set(fe)
		}
	case reflect.Interface:
		return c.handleInterface(from, to, ft)
	case reflect.Ptr:
		tt, to = handlePtr(tt, to)
		return c.typeToType(from, to, ft, tt)
	default:
		// Ignore conversions we cannot handle; do not return an error.
		return nil
	}
	return nil
}

func (c *converter) arrayToArray(from, to reflect.Value, ft, tt reflect.Type) error {
	switch tt.Kind() {
	case reflect.Array:
		l := int(math.Min(float64(from.Len()), float64(to.Len())))
		for i := 0; i < l; i++ {
			fe := from.Index(i)
			te := to.Index(i)
			if err := c.typeToType(fe, te, ft.Elem(), tt.Elem()); err != nil {
				return err
			}
		}
	case reflect.Interface:
		return c.handleInterface(from, to, ft)
	case reflect.Ptr:
		tt, to = handlePtr(tt, to)
		return c.typeToType(from, to, ft, tt)
	default:
		// Ignore conversions we cannot handle; do not return an error.
		return nil
	}
	return nil
}

func (c *converter) ptrToPtr(from, to reflect.Value, ft, tt reflect.Type) error {
	switch tt.Kind() {
	case reflect.Ptr:
		from = from.Elem()
		if !from.IsValid() {
			return nil
		}
		te := to.Elem()
		if !te.IsValid() {
			to.Set(reflect.New(tt.Elem()))
		}
		return c.typeToType(from, to.Elem(), ft.Elem(), tt.Elem())
	default:
		ft, from = handlePtr(ft, from)
		return c.typeToType(from, to, ft, tt)
	}
}

func removeFlagRO(rv reflect.Value) reflect.Value {
	type reflectValue struct {
		_    unsafe.Pointer
		_    unsafe.Pointer
		flag uintptr
	}
	const (
		flagStickyRO uintptr = 1 << 5
		flagEmbedRO  uintptr = 1 << 6
		flagRO       uintptr = flagStickyRO | flagEmbedRO
	)
	rvp := (*reflectValue)(unsafe.Pointer(&rv))
	rvp.flag &= ^flagRO
	return rv
}

func (c *converter) typeToType(from, to reflect.Value, ft, tt reflect.Type) error {
	from = removeFlagRO(from)
	to = removeFlagRO(to)
	kind := ft.Kind()
	if kind <= reflect.Float64 {
		return c.baseToBase(from, to, ft, tt)
	}
	switch kind {
	case reflect.String:
		return c.baseToBase(from, to, ft, tt)
	case reflect.Interface:
		return c.interfaceToInterface(from, to, tt)
	case reflect.Struct:
		return c.structToStruct(from, to, ft, tt)
	case reflect.Map:
		return c.mapToMap(from, to, ft, tt)
	case reflect.Slice:
		return c.sliceToSlice(from, to, ft, tt)
	case reflect.Array:
		return c.arrayToArray(from, to, ft, tt)
	case reflect.Ptr:
		return c.ptrToPtr(from, to, ft, tt)
	default:
		return unsupportedConvertError(ft.Name())
	}
}

func typeToType(from, to interface{}, deepCopy bool) (res error) {
	defer func() {
		if err := recover(); err != nil {
			res = fmt.Errorf("%v", err)
		}
	}()

	if from == nil || to == nil {
		return argumentError(0)
	}
	tv := reflect.ValueOf(to)
	if tv.Type().Kind() != reflect.Ptr {
		return argumentTypeError(1)
	}
	c := getConverter().(*converter)
	c.deepCopy = deepCopy
	fv := reflect.ValueOf(from)
	err := c.typeToType(fv, tv, fv.Type(), tv.Type())
	putConverter(c)
	if err != nil {
		return err
	}
	return nil
}
