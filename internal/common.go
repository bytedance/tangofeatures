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

package internal

import (
	"sync"
)

const (
	FeatureBalancedgc = "balancedgc"
	FeatureMaxheap    = "maxheap"
	FeatureGab        = "gab"
	FeatureBeastmode  = "beastmode"
	FeatureAdaptsched = "adaptsched"
	FeatureDynconf    = "pprof/dynconf"
	FeatureMemstats   = "pprof/memstats"
	FeatureBversion   = "bversion"
	FeatureTangoinfo  = "tangoinfo"
)

type tangoFeatures interface {
	Version() string
	BVersion() string
	AllFeatures() map[string]interface{}
}

var (
	instance     tangoFeatures = nil
	instanceOnce sync.Once
)

func GetInstance() tangoFeatures {
	instanceOnce.Do(func() {
		instance = newInstance()
	})
	// should always return not nil.
	if instance == nil {
		panic("nil instance")
	}
	return instance
}

type dummyInstance struct{}

func (d dummyInstance) Version() string {
	return ""
}

func (d dummyInstance) BVersion() string {
	return ""
}

func (d dummyInstance) AllFeatures() map[string]interface{} {
	return map[string]interface{}{}
}
