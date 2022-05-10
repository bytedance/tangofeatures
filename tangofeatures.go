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
	"errors"

	"github.com/bytedance/tangofeatures/internal"
)

// Name of tango features.
const (
	FeatureBalancedgc = internal.FeatureBalancedgc
	FeatureMaxheap    = internal.FeatureMaxheap
	FeatureGab        = internal.FeatureGab
	FeatureBeastmode  = internal.FeatureBeastmode
	FeatureAdaptsched = internal.FeatureAdaptsched
	FeatureDynconf    = internal.FeatureDynconf
	FeatureMemstats   = internal.FeatureMemstats
	FeatureBversion   = internal.FeatureBversion
	FeatureTangoinfo  = internal.FeatureTangoinfo
	// The newly added features should add the name directly,
	// it should no longer rely on the information in the internal.

	FeatureGCAdaptive = "gcadaptive"
)

var (
	ErrNotSupport        = errors.New("feature not supported")
	ErrNeedUpdateVersion = errors.New("version update required")
)

// IsTango returns whether the current go is tango or standard go.
func IsTango() bool {
	return internal.GetInstance().BVersion() != ""
}

// GetTangoVersion returns tango version which is same to `go bversion`.
// If current is not tango, it will return empty.
func GetTangoVersion() string {
	return internal.GetInstance().BVersion()
}

// IsSupport returns whether the current tango version supports this feature.
func IsSupport(feature string) bool {
	_, ok := internal.GetInstance().AllFeatures()[feature]
	return ok
}

// Feature contains common methods for each feature.
type Feature interface {
	Name() string
	Version() string
	Enabled() bool
	// Description() string
	SetAttr(name string, val interface{}) error
	GetAttr(name string) interface{}
}

// GetFeature returns an instance of the specified feature.
// When the specified feature is not supported, it will return ErrNotSupport.
// When the instance cannot be asserted as a feature interface, an error
// ErrNeedUpdateVersion will be reported, and an updated version may be required.
func GetFeature(name string) (Feature, error) {
	instance := internal.GetInstance()
	feature, ok := instance.AllFeatures()[name]
	if !ok {
		return nil, ErrNotSupport
	}
	if ins, ok := feature.(Feature); ok {
		return ins, nil
	}
	return nil, ErrNeedUpdateVersion
}

// GetAllFeatures returns the instance of all features, It returns a map,
// the key is the name of the feature, and the value is the instance of the feature.
// When the instance cannot be asserted as a feature interface, an error
// ErrNeedUpdateVersion will be reported, and an updated version may be required.
func GetAllFeatures() (map[string]Feature, error) {
	allFeatures := internal.GetInstance().AllFeatures()
	ret := make(map[string]Feature, len(allFeatures))
	for key, value := range allFeatures {
		if feature, ok := value.(Feature); !ok {
			return nil, ErrNeedUpdateVersion
		} else {
			ret[key] = feature
		}
	}
	return ret, nil
}
