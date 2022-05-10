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

//go:build bytedance_tango
// +build bytedance_tango

package internal

import (
	_ "unsafe"

	_ "tango/features" // keep it alive.
)

//go:linkname getTangoFeatures tango/features.getTangoFeatures
func getTangoFeatures() interface{}

func newInstance() tangoFeatures {
	ins := getTangoFeatures()
	if tf, ok := ins.(tangoFeatures); ok {
		return tf
	}
	panic("Unexpected return type, does not implement the tangoFeatures interface")
}
