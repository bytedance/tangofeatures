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
	"fmt"
	"io/ioutil"
	"math"
	"math/rand"
	"os"
	"os/exec"
	"path/filepath"
	"reflect"
	"strconv"
	"strings"
	"testing"
	"time"
	"unsafe"
)

var defaultConvert = &Converter{}

func expectEqual(t *testing.T, from, to interface{}, msg ...interface{}) {
	if !reflect.DeepEqual(to, from) {
		if len(msg) == 0 {
			t.Fatal("Should be equal")
		} else {
			t.Fatal(msg...)
		}
	}
}

func expectNotEqual(t *testing.T, from, to interface{}, msg ...interface{}) {
	if reflect.DeepEqual(to, from) {
		if len(msg) == 0 {
			t.Fatal("Should not be equal")
		} else {
			t.Fatal(msg...)
		}
	}
}

func deepCopyWithoutErr(t *testing.T, args ...interface{}) interface{} {
	var from, to interface{}
	switch len(args) {
	case 1:
		from = args[0]
		to = reflect.Zero(reflect.TypeOf(from)).Interface()
	case 2:
		from, to = args[0], args[1]
	}
	err := defaultConvert.TypeToType(from, &to)
	expectEqual(t, err == nil, true, err)
	return to
}

func testStructToStructType(t *testing.T, st reflect.Type) {
	sv := createValue(t, st)
	from := sv.Interface()
	to := deepCopyWithoutErr(t, from)
	expectEqual(t, reflect.DeepEqual(from, to), true, "struct to struct failed")
}

func testStructToStruct(t *testing.T, from interface{}) {
	to := deepCopyWithoutErr(t, from)
	expectEqual(t, reflect.DeepEqual(from, to), true, "struct to struct failed")
}

func TestMultiNestStruct(t *testing.T) {
	type B struct {
		F1 int
	}
	type C struct {
		F2 float64
	}
	type A struct {
		*B
		*C
	}
	testStructToStruct(t, A{&B{1}, &C{2.0}})
}

func TestStructToStructRandom(t *testing.T) {
	r.Seed(testConfig.Seed)
	for i := 0; i < testConfig.TestIteration; i++ {
		st := randomNewStruct()
		testStructToStructType(t, st)
	}
}

func TestInterfaceInStruct(t *testing.T) {
	type phase uint8
	type source struct {
		Label      string
		Generation *int64
		Payload    string
		Phase      phase
	}
	type destination struct {
		Label      *string
		Generation int64
		Payload    interface{}
		Phase      interface{}
	}
	generation := int64(42)
	for _, tc := range []struct {
		name       string
		generation *int64
		want       int64
	}{
		{name: "populated_pointer", generation: &generation, want: generation},
		{name: "nil_pointer"},
	} {
		t.Run(tc.name, func(t *testing.T) {
			input := source{
				Label: "sample", Generation: tc.generation,
				Payload: "ready", Phase: phase(3),
			}
			output := destination{Payload: "previous"}
			if err := (&Converter{}).TypeToType(input, &output); err != nil {
				t.Fatalf("TypeToType failed: %v", err)
			}
			if output.Label == nil || *output.Label != input.Label {
				t.Fatalf("string-to-pointer conversion failed: %v", output.Label)
			}
			if output.Generation != tc.want {
				t.Errorf("pointer-to-value conversion: got %d, want %d", output.Generation, tc.want)
			}
			if output.Payload != input.Payload {
				t.Errorf("existing interface: got %#v, want %#v", output.Payload, input.Payload)
			}
			if output.Phase != input.Phase {
				t.Errorf("named value to interface: got %#v, want %#v", output.Phase, input.Phase)
			}
		})
	}
}

func TestDirectMap(t *testing.T) {
	from := map[int]int{1: 2, 2: 3}
	to := deepCopyWithoutErr(t, from)

	expectEqual(t, reflect.DeepEqual(from, to), true)
}

func TestBasePtr(t *testing.T) {
	from := 1
	to := deepCopyWithoutErr(t, from, (*int)(nil)).(*int)

	expectEqual(t, reflect.DeepEqual(from, *to), true)
}

type struct3 struct {
	F1 int
	F2 interface{}
}

func (s struct3) test() {}

func TestEfaceIface(t *testing.T) {
	type tt struct {
		F1 int
		F2 i1
	}
	from := struct3{F1: 1, F2: struct2{1}}
	to := deepCopyWithoutErr(t, from, tt{}).(tt)

	expectEqual(t, from.F1, to.F1)
	expectEqual(t, from.F2.(struct2).F, to.F2.(struct2).F)
}

func TestIfaceEface(t *testing.T) {
	type ft struct {
		F1 int
		F2 i1
	}
	from := ft{F1: 1, F2: struct2{1}}
	to := deepCopyWithoutErr(t, from, struct3{}).(struct3)

	expectEqual(t, from.F1, to.F1)
	expectEqual(t, from.F2.(struct2).F, to.F2.(struct2).F)

	from1 := ft{F1: 1, F2: nil}
	to1 := deepCopyWithoutErr(t, from1, struct3{}).(struct3)

	expectEqual(t, from1.F1, to1.F1)
	expectEqual(t, from1.F2 == to1.F2, true)

	from2 := ft{F1: 1, F2: &struct2{1}}
	to2 := deepCopyWithoutErr(t, from2, struct3{}).(struct3)

	expectEqual(t, from2.F1, to2.F1)
	expectEqual(t, from2.F2.(*struct2).F, to2.F2.(*struct2).F)

	from3 := struct3{F1: 1, F2: nil}
	to3 := deepCopyWithoutErr(t, from3, ft{}).(ft)

	expectEqual(t, from3.F1, to3.F1)
	expectEqual(t, from3.F2 == to3.F2, true)
}

func TestInterfaceMap(t *testing.T) {
	type tt struct {
		F1 int
		F2 map[interface{}]interface{}
	}
	from := struct3{F1: 1, F2: map[int]int{1: 2}}
	to := deepCopyWithoutErr(t, from, tt{}).(tt)

	expectEqual(t, from.F1, to.F1)
	expectEqual(t, from.F2.(map[int]int)[1] == to.F2[1], true)
}

type struct4 struct {
	F directStruct
}

func (s struct4) test() {}

func TestStructInterface(t *testing.T) {
	type ft struct {
		F1 int
		F2 struct2
	}
	type ft1 struct {
		F1 int
		F2 struct4
	}
	type tt struct {
		F1 int
		F2 i1
	}
	from := ft{F1: 1, F2: struct2{1}}
	to := deepCopyWithoutErr(t, from, tt{}).(tt)

	expectEqual(t, from.F1, to.F1)
	expectEqual(t, from.F2.F, to.F2.(struct2).F)

	from1 := ft1{F1: 1, F2: struct4{directStruct{map[int]int{1: 2}}}}
	to1 := deepCopyWithoutErr(t, from1, tt{}).(tt)

	expectEqual(t, from1.F1, to1.F1)
	expectEqual(t, reflect.DeepEqual(from1.F2.F, to1.F2.(struct4).F), true)
}

func TestSliceInterface(t *testing.T) {
	type tt struct {
		F1 int
		F2 i1
	}
	type ft struct {
		F1 int
		F2 []struct2
	}
	from := ft{F1: 1, F2: []struct2{{1}}}
	to := deepCopyWithoutErr(t, from, struct3{}).(struct3)

	expectEqual(t, from.F1, to.F1)
	expectEqual(t, from.F2[0].F, to.F2.([]struct2)[0].F)

	from1 := ft{F1: 1, F2: []struct2{{1}}}
	var to1 tt
	err := defaultConvert.TypeToType(from1, &to1)
	expectNotEqual(t, err == nil, true)

	expectEqual(t, from1.F1, to1.F1)
	expectEqual(t, to1.F2 == nil, true)
}

func TestArrayInterface(t *testing.T) {
	type ft struct {
		F1 int
		F2 [1]struct2
	}
	type tt struct {
		F1 int
		F2 i1
	}
	from := ft{F1: 1, F2: [1]struct2{{1}}}
	to := deepCopyWithoutErr(t, from, struct3{}).(struct3)

	expectEqual(t, from.F1, to.F1)
	expectEqual(t, from.F2[0].F, to.F2.([1]struct2)[0].F)

	from1 := ft{F1: 1, F2: [1]struct2{{1}}}
	var to1 tt
	err := defaultConvert.TypeToType(from1, &to1)
	expectNotEqual(t, err == nil, true)

	expectEqual(t, from1.F1, to1.F1)
	expectEqual(t, to1.F2 == nil, true)
}

func TestConst(t *testing.T) {
	var a = 1
	var b = 2
	b = *deepCopyWithoutErr(t, a, &b).(*int)
	expectEqual(t, b, 1)
}

func TestConstCrash(t *testing.T) {
	c := &Converter{}
	err := c.TypeToType(1, 2)
	expectEqual(t, strings.Contains(err.Error(), "TypeToType: the second argument should be a pointer"), true, err)
}

func TestArrayCrash(t *testing.T) {
	var a = []byte("string")
	s := "000000"
	var b []byte
	slice := (*reflect.SliceHeader)(unsafe.Pointer(&b))
	str := (*reflect.StringHeader)(unsafe.Pointer(&s))
	slice.Data = str.Data
	slice.Len = str.Len
	slice.Cap = str.Len

	b = *deepCopyWithoutErr(t, a, &b).(*[]byte)
	expectEqual(t, string(b), "string")
}

func TestNotCopyZeroValue(t *testing.T) {
	type ft struct {
		Prop  []string `json:"prop,omitempty"`
		Prop1 int      `json:"prop1,omitempty"`
	}

	type tt struct {
		Prop  *[]string `json:"prop,omitempty"`
		Prop1 *int      `json:"prop1,omitempty"`
	}
	from := ft{}
	to := deepCopyWithoutErr(t, from, tt{}).(tt)

	expectEqual(t, to.Prop == nil, true)
	expectEqual(t, to.Prop1 == nil, true)
}

var fieldList = []string{"F1", "F2", "F3", "F4", "F5", "F6", "F7", "F8", "F9", "F10", "F11", "F12", "F13"}
var typeList = []string{"*int8", "*int16", "*int32", "*int64", "*int", "*float32", "*float64",
	"*uint8", "*uint16", "*uint32", "*uint64", "*uint", "*uintptr"}
var tpl = `package mapconv_test

import (
	"testing"
    "github.com/bytedance/tangofeatures/conv"
)

type Source struct {
%s
}

const intSize = 32 << (^uint(0) >> 63)

func getMaxInt8() int8 {
	return 1<<7 - 1
}

func getMaxInt16() int16 {
	return 1<<15 - 1
}

func getMaxInt32() int32 {
	return 1<<31 - 1
}

func getMaxInt64() int64 {
	return 1<<63 - 1
}

func getMaxInt() int {
	return 1<<(intSize-1) - 1
}

func getMaxUint8() uint8 {
	return 1<<8 - 1
}

func getMaxUint16() uint16 {
	return 1<<16 - 1
}

func getMaxUint32() uint32 {
	return 1<<32 - 1
}

func getMaxUint64() uint64 {
	return 1<<64 - 1
}

func getMaxUint() uint {
	return 1<<intSize - 1
}

func getMaxUintptr() uintptr {
	return 1<<intSize - 1
}

func getMaxFloat32() float32 {
	return 0x1p127 * (1 + (1 - 0x1p-23))
}

func getMaxFloat64() float64 {
	return 0x1p1023 * (1 + (1 - 0x1p-52))
}

%s
var from = Source{
%s
}

type Target struct {
%s
}

func TestNumberConvert(t *testing.T) {
  to := Target{}
  c := &conv.Converter{}
  c.TypeToType(&from, &to)
%s
}
`

func prepareSource(t *testing.T, filename, content string) string {
	t.Helper()
	moduleDir, err := filepath.Abs("..")
	expectEqual(t, err == nil, true, err)
	workdir, err := ioutil.TempDir("", "tangofeatures-conv-")
	expectEqual(t, err == nil, true, err)
	t.Cleanup(func() {
		if err := os.RemoveAll(workdir); err != nil {
			t.Error(err)
		}
	})
	module := fmt.Sprintf("module tangofeatures-conv-test\n\ngo 1.14\n\nrequire github.com/bytedance/tangofeatures v0.0.0\n\nreplace github.com/bytedance/tangofeatures => %s\n", strconv.Quote(moduleDir))
	err = ioutil.WriteFile(filepath.Join(workdir, "go.mod"), []byte(module), 0644)
	expectEqual(t, err == nil, true, err)

	fullPath := filepath.Join(workdir, filename)
	err = ioutil.WriteFile(fullPath, []byte(content), 0644)
	expectEqual(t, err == nil, true, err)
	return workdir
}

func generateNumberConvertTest(t *testing.T, fieldNumber int, assignment func(ty string) string) {
	rand.Seed(time.Now().UnixNano())
	l := len(fieldList)
	for i := 0; i < len(typeList); i++ {
		source := ""
		for j := 0; j < fieldNumber; j++ {
			source = fmt.Sprintf("%s  %s %s\n", source, fieldList[j], typeList[j])
		}
		sourceNumber := ""
		for j := 0; j < fieldNumber; j++ {
			ty := typeList[j][1:]
			sourceNumber = fmt.Sprintf("%svar n%d %s = %s\n", sourceNumber, j, ty, assignment(ty))
		}
		assign := ""
		for j := 0; j < fieldNumber; j++ {
			assign = fmt.Sprintf("%s    %s: &n%d,\n", assign, fieldList[j], j)
		}
		target := ""
		for j := 0; j < fieldNumber; j++ {
			target = fmt.Sprintf("%s  %s %s\n", target, fieldList[j], typeList[(i+j)%l])
		}
		judge := ""
		for j := 0; j < fieldNumber; j++ {
			ty := typeList[(i+j)%l][1:]
			judge = fmt.Sprintf("%s  if to.%s == nil || *to.%s != %s(n%d) {\n    t.Fatal(\"to conversion failed.\")\n  }\n",
				judge, fieldList[j], fieldList[j], ty, j)
		}
		workDir := prepareSource(t, fmt.Sprintf("number_convert%d_test.go", i),
			fmt.Sprintf(tpl, strings.Trim(source, "\n"), sourceNumber,
				strings.Trim(assign, "\n"), strings.Trim(target, "\n"), strings.Trim(judge, "\n")))
		cmd := exec.Command("go", "test")
		cmd.Dir = workDir
		out, err := cmd.CombinedOutput()
		expectEqual(t, err == nil, true, fmt.Sprintf("NumberConvert failed with %s\n", string(out)))
		expectEqual(t, os.RemoveAll(workDir), nil)
	}
}

func TestNumberConvertBound(t *testing.T) {
	generateNumberConvertTest(t, len(fieldList), func(ty string) string {
		return "getMax" + strings.ToUpper(ty[:1]) + ty[1:] + "()"
	})
}

func TestNumberConvertPositiveNumber(t *testing.T) {
	generateNumberConvertTest(t, len(fieldList), func(ty string) string {
		return strconv.Itoa(rand.Intn(math.MaxInt8))
	})
}

func TestNumberConvertNegativeNumber(t *testing.T) {
	// 7 means the first seven types(int8, int16, int32, int64, int, float32 and float64) of the typeList,
	// because uint8, uint16, uint32, uint64, uint, uintptr don't have negative number.
	generateNumberConvertTest(t, 7, func(ty string) string {
		return strconv.Itoa(-rand.Intn(math.MaxInt8))
	})
}

func TestMultiNestNilStruct(t *testing.T) {
	type C struct {
		F2 float64
	}
	type B struct {
		*C
		F1 int
	}
	type A struct {
		*B
	}
	s3 := A{&B{C: &C{2.0}, F1: 0}}
	testStructToStruct(t, s3)
}

func TestNestedStructWithSameNameField1(t *testing.T) {
	type DDD2 struct {
		EEE int
	}
	type DDD1 struct {
		*DDD2
	}
	type aaa struct {
		EEE *int
		*DDD1
		*DDD2
	}
	c := 1
	bb := aaa{&c, &DDD1{&DDD2{3}}, &DDD2{4}}
	dd := deepCopyWithoutErr(t, bb)
	expectEqual(t, reflect.DeepEqual(bb, dd), true, "TypeToType failed.")
}

func TestNestedStructWithSameNameField2(t *testing.T) {
	type DDD2 struct {
		EEE int
	}
	type DDD1 struct {
		DDD2
	}
	type aaa struct {
		EEE *int
		*DDD1
		*DDD2
	}
	c := 1
	bb := aaa{&c, &DDD1{DDD2{3}}, &DDD2{4}}
	dd := deepCopyWithoutErr(t, bb)
	expectEqual(t, reflect.DeepEqual(bb, dd), true, "TypeToType failed.")
}

func generateNestedStruct(maxNest int) string {
	source := `package main
import (
  "fmt"
  %s
  "github.com/bytedance/tangofeatures/conv"
)

type C struct {
    EEE int
}
`
	if maxNest < 32 {
		source = fmt.Sprintf(source, `"reflect"`)
	} else {
		source = fmt.Sprintf(source, "")
	}
	for i := 0; i < maxNest; i++ {
		code := `type C%d struct {
    *C
}
var v%d = &C%d{&C{%d}}

`
		source = source + fmt.Sprintf(code, i, i, i, i)
	}
	code := `type aaa struct {
%s
}
`
	var field string
	for i := 0; i < maxNest; i++ {
		field = field + fmt.Sprintf("  *C%d\n", i)
	}
	source = source + fmt.Sprintf(code, field)
	code = `var v = aaa {
%s
}
`
	field = ""
	for i := 0; i < maxNest; i++ {
		field = field + fmt.Sprintf("  v%d,\n", i)
	}
	source = source + fmt.Sprintf(code, field)
	code = `func main() {
  var dd aaa
  err := (&conv.Converter{}).TypeToType(v, &dd)
  if err != nil {
    fmt.Println(err)
  }
  %s
}
`
	judge := ""
	if maxNest < 32 {
		judge = `if !reflect.DeepEqual(v, dd) {
    fmt.Println("TypeToType failed.")
  }`
	} else {
		for i := 32; i < maxNest; i++ {
			judge = judge + fmt.Sprintf(`if dd.C%d != nil {
  fmt.Println("TypeToType failed.")
  }
`, i)
		}
	}
	source = source + fmt.Sprintf(code, judge)
	return source
}

func TestNestedStructWithSameNameField3(t *testing.T) {
	fileName := "nestedstructwithsamenamefield.go"
	dir := prepareSource(t, fileName, generateNestedStruct(31))
	cmd := exec.Command("go", "run", fileName)
	cmd.Dir = dir
	out, err := cmd.CombinedOutput()
	expectEqual(t, err == nil && string(out) == "", true, fmt.Sprintf("TypeToType failed with %s.", out))
	expectEqual(t, os.RemoveAll(dir), nil)
}

func TestNestedStructWithSameNameField4(t *testing.T) {
	fileName := "nestedstructwithsamenamefield.go"
	dir := prepareSource(t, fileName, generateNestedStruct(35))
	cmd := exec.Command("go", "run", fileName)
	cmd.Dir = dir
	out, err := cmd.CombinedOutput()
	expectEqual(t, err == nil, true, fmt.Sprintf("TypeToType failed with %s.", out))
	expectEqual(t, os.RemoveAll(dir), nil)
}

func TestNestedStructWithSameNameField5(t *testing.T) {
	type DDD2 struct {
		EEE int
	}
	type DDD1 struct {
		DDD2
	}
	type aaa struct {
		EEE *int
		*DDD1
		*DDD2
	}
	type bbb struct {
		EEE *int
		*DDD1
		*DDD2
	}
	c := 1
	aa := aaa{&c, &DDD1{DDD2{3}}, &DDD2{4}}
	bb := deepCopyWithoutErr(t, aa, bbb{}).(bbb)
	expectEqual(t, *bb.EEE == 1 && bb.DDD1.EEE == 1 && bb.DDD2.EEE == 1, true, "TypeToType failed.")
}

func TestBigStructMap(t *testing.T) {
	type largeRecord struct {
		Label       string  `json:"label"`
		Summary     string  `json:"summary"`
		Sequence    int     `json:"sequence"`
		Revision    int     `json:"revision"`
		Description string  `json:"description"`
		Category    string  `json:"category"`
		Primary     *string `json:"primary"`
		Secondary   *string `json:"secondary"`
		Content     string  `json:"content"`
		Template    *string `json:"template"`
		Caption     *string `json:"caption"`
		Options     *string `json:"options"`
		Namespace   string  `json:"namespace"`
	}
	t.Run("IndirectMapEle", func(t *testing.T) {
		m := make(map[string]largeRecord, 2)
		m["aa"] = largeRecord{Label: "test1"}
		m["bb"] = largeRecord{Label: "test2"}
		res := deepCopyWithoutErr(t, m)
		expectEqual(t, reflect.DeepEqual(m, res), true, "TypeToType failed.")
	})
	t.Run("IndirectMapEleWithDeletion", func(t *testing.T) {
		m := make(map[string]largeRecord, 2)
		m["aa"] = largeRecord{Label: "test1"}
		m["bb"] = largeRecord{Label: "test2"}
		delete(m, "aa")
		res := deepCopyWithoutErr(t, m)
		expectEqual(t, reflect.DeepEqual(m, res), true, "TypeToType failed.")
	})
	t.Run("IndirectMapKey", func(t *testing.T) {
		m := make(map[largeRecord]string, 2)
		m[largeRecord{Label: "test1"}] = "aa"
		m[largeRecord{Label: "test2"}] = "bb"
		res := deepCopyWithoutErr(t, m)
		expectEqual(t, reflect.DeepEqual(m, res), true, "TypeToType failed.")
	})
	t.Run("IndirectMapKeyWithDeletion", func(t *testing.T) {
		m := make(map[largeRecord]string, 2)
		m[largeRecord{Label: "test1"}] = "aa"
		m[largeRecord{Label: "test2"}] = "bb"
		delete(m, largeRecord{Label: "test1"})
		res := deepCopyWithoutErr(t, m)
		expectEqual(t, reflect.DeepEqual(m, res), true, "TypeToType failed.")
	})
}

func TestDestNotPointer(t *testing.T) {
	type aaa struct {
		B int
	}
	dd := aaa{}
	err := defaultConvert.TypeToType(aaa{1}, dd)
	expectEqual(t, strings.Contains(err.Error(), "TypeToType: the second argument should be a pointer"), true, err)
}

func TestSpecialJsonTag(t *testing.T) {
	type aaa struct {
		F1 string `json:"-"`
		F2 string `json:"-"`
		F3 string
		F4 string
	}
	type bbb struct {
		F1 string `json:"-"`
		F2 string
		F3 string `json:"-"`
		F4 string
	}
	t.Run("CopyWithSkipUnexportedFieldAndSpecialJsonTag", func(t *testing.T) {
		aa := aaa{"F1", "F2", "F3", "F4"}
		bb := deepCopyWithoutErr(t, aa, bbb{}).(bbb)
		expectEqual(t, bb.F1 == "" && bb.F2 == "" && bb.F3 == "" && bb.F4 == "F4", true, "TypeToType failed.")
	})
	t.Run("CopyWithoutSkipUnexportedFieldAndSpecialJsonTag", func(t *testing.T) {
		aa := aaa{"F1", "F2", "F3", "F4"}
		var bb bbb
		err := (&Converter{DeepCopy: true}).TypeToType(aa, &bb)
		expectEqual(t, err == nil, true, err)
		expectEqual(t, bb.F1 == "F1" && bb.F2 == "F2" && bb.F3 == "F3" && bb.F4 == "F4", true, "TypeToType failed.")
	})
}

func TestDeepCopyUnExportedField(t *testing.T) {
	_ = time.Local.String()
	type Data struct {
		Time time.Time
	}
	src := &Data{
		Time: time.Unix(123, 456),
	}
	dst := new(Data)
	c := Converter{DeepCopy: true}
	err := c.TypeToType(src, dst)
	expectEqual(t, err == nil, true, err)
	expectEqual(t, src, dst)
	expectEqual(t, dst.Time, time.Unix(123, 456), dst.Time)
}

func TestDeepCopyBasicTypeAlias(t *testing.T) {
	type RuleStatusEnum string
	type Ok bool
	type RuleInfo struct {
		RuleStatus *string
		ID         bool
	}
	type RuleEntity struct {
		RuleStatus RuleStatusEnum
		ID         Ok
	}
	dst := new(RuleEntity)
	rs := "success"
	src := RuleInfo{
		RuleStatus: &rs,
		ID:         true,
	}
	c := Converter{DeepCopy: true}
	err := c.TypeToType(src, dst)
	expectEqual(t, err == nil, true, err)
	expectEqual(t, string(dst.RuleStatus), rs)
	expectEqual(t, bool(dst.ID), true)
}

type CommonEntity interface {
	GetEntityType() string
}

type User struct {
	ID int64
}

func (u *User) GetEntityType() string {
	return "user"
}

func TestInterfaceAssign(t *testing.T) {
	source := map[int64]CommonEntity{
		1: &User{
			ID: 1,
		},
	}
	dst1 := make(map[int64]CommonEntity)
	deepCopier := Converter{
		DeepCopy: true,
	}
	err := deepCopier.TypeToType(source, &dst1)
	if err != nil {
		t.Fatal(err)
	}

	// When the types of map elements are different, first use DFS to resolve the pointers and interfaces of "from",
	// and then resolve the pointers and interfaces of "to". Since only *User implements CommonEntity,
	// but User does not implement CommonEntity, an error will occur when obtaining itab.
	// This situation is relatively rare and difficult to support,
	// so it will not be supported for the time being.
	dst2 := make(map[int64]*CommonEntity)
	err = deepCopier.TypeToType(source, &dst2)
	if err == nil {
		t.Fatal("expected failed")
	}
}
