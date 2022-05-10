// Copyright (c) 2022 ByteDance Ltd. and/or its affiliates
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

package tangofeatures

import (
	"fmt"
	"reflect"
	"strings"
)

const (
	// The detail attribute return general status info, this information can be returned according to a custom protocol,
	// Make sure that it can be decoded correctly in the TangoFeature library.
	attrDetail = "detail"
	// The heapLimit attribute is used to set and get the current heap limit value of the featureMaxheap.
	attrHeapLimit = "heapLimit"
)

// SetMaxHeap support an API to set a soft limit on the heap size.
// It provides a new GC triggering strategy that triggers GC only when the heap memory usage is close to the threshold.
func SetMaxHeap(heapLimit int64) (int64, error) {
	if !IsSupport(FeatureMaxheap) {
		return -1, ErrNotSupport
	}
	fea, err := GetFeature(FeatureMaxheap)
	if err != nil {
		return -1, err
	}
	curr := fea.GetAttr(attrHeapLimit)
	if _, ok := curr.(int64); !ok {
		return -1, ErrNeedUpdateVersion
	}

	if heapLimit < 0 {
		return curr.(int64), nil
	}

	return curr.(int64), fea.SetAttr(attrHeapLimit, heapLimit)
}

const (
	// The following attributes are used in dynconf.
	// The register attribute returns a function that can be used to register configuration items.
	attrDynconfRegister = "register"
	// The cmdGet attribute returns a function that can be used to get configuration items.
	attrDynconfCmdGet = "cmdGet"
	// The cmdSet attribute returns a function that can be used to set configuration items.
	attrDynconfCmdSet = "cmdSet"
	// The cmdList attribute returns a function that can be used to list configuration items.
	attrDynconfCmdList = "cmdList"
)

var dynconfRegisterType func(namespace, key string, value interface{}, writable bool) error
var dynconfCommonType func(args []byte) ([]byte, error) // for set get and list

// RegisterDynconf supports registering configs into Tango Dynconf.
// When extern=namespace or extern=all is added to the list command to
// display the configuration items registered by the user.
// Its display format is config(ro): namespace.key=value.
// Note that there are some limits on the definition and count of namespace, key and value.
func RegisterDynconf(namespace, key, value string) error {
	if !IsSupport(FeatureDynconf) {
		return ErrNotSupport
	}
	fea, err := GetFeature(FeatureDynconf)
	if err != nil {
		return err
	}
	registerFunc := fea.GetAttr(attrDynconfRegister)
	if registerFunc == nil {
		return ErrNeedUpdateVersion
	}
	fnValue := reflect.ValueOf(registerFunc)
	if checkFuncType(fnValue, reflect.ValueOf(dynconfRegisterType)) {
		copierStr := value
		result := fnValue.Call([]reflect.Value{reflect.ValueOf(namespace), reflect.ValueOf(key), reflect.ValueOf(copierStr), reflect.ValueOf(false)})[0].Interface()
		if result == nil {
			return nil
		}
		if err, ok := result.(error); ok {
			return err
		}
	}
	return ErrNeedUpdateVersion
}

// ListDynconf supports list configs in Tango Dynconf.
func ListDynconf(namespace string) (string, error) {
	args := ""
	if namespace != "" {
		args = fmt.Sprintf("extern=%s", namespace)
	}
	return dynconfCommonCall(attrDynconfCmdList, args)
}

// SetDynconf supports set config in Tango Dynconf.
func SetDynconf(namespace, key, value string) (string, error) {
	args := fmt.Sprintf("%s.%s=%s", namespace, key, value)
	return dynconfCommonCall(attrDynconfCmdSet, args)
}

// GetDynconf supports get single config in Tango Dynconf.
func GetDynconf(namespace, key string) (string, error) {
	args := fmt.Sprintf("%s.%s", namespace, key)
	res, err := dynconfCommonCall(attrDynconfCmdGet, args)
	if err != nil {
		return "", err
	}
	// parse config(%s): %s=%v, return value.
	if idx := strings.Index(res, "="); idx != -1 {
		return res[idx+1:], nil
	}
	return "", ErrNeedUpdateVersion
}

func dynconfCommonCall(dynconfCmd string, args string) (string, error) {
	if !IsSupport(FeatureDynconf) {
		return "", ErrNotSupport
	}
	fea, err := GetFeature(FeatureDynconf)
	if err != nil {
		return "", err
	}
	registerFunc := fea.GetAttr(dynconfCmd)
	if registerFunc == nil {
		return "", ErrNeedUpdateVersion
	}
	fnValue := reflect.ValueOf(registerFunc)
	if checkFuncType(fnValue, reflect.ValueOf(dynconfCommonType)) {
		returnValue := fnValue.Call([]reflect.Value{reflect.ValueOf([]byte(args))})
		resultValue := returnValue[0].Interface()
		errValue := returnValue[1].Interface()
		if errValue == nil {
			if _, ok := resultValue.([]byte); ok {
				return string(resultValue.([]byte)), nil
			}
			return "", ErrNeedUpdateVersion
		} else {
			if err, ok := errValue.(error); ok {
				return "", err
			}
		}
	}
	return "", ErrNeedUpdateVersion
}

func checkFuncType(src, dst reflect.Value) bool {
	if src.Kind() != reflect.Func || dst.Kind() != reflect.Func {
		return false
	}
	numIn := src.Type().NumIn()
	numOut := src.Type().NumOut()
	if numIn != dst.Type().NumIn() || numOut != dst.Type().NumOut() {
		return false
	}
	for i := 0; i < numIn; i++ {
		if src.Type().In(i).Kind() != dst.Type().In(i).Kind() {
			return false
		}
	}
	for i := 0; i < numOut; i++ {
		if src.Type().Out(i).Kind() != dst.Type().Out(i).Kind() {
			return false
		}
	}
	return true
}
