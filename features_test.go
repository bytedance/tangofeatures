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
	"regexp"
	"runtime"
	"strings"
	"testing"
)

func TestVersion(t *testing.T) {
	if !IsTango() {
		t.Skip("skip TestVersion in non-tango environment")
	}
	bVersion := GetTangoVersion()
	if bVersion == "" {
		t.Error("tango version is nil")
	}
	bVersionPattern := "go[123]\\.\\d+\\.((\\d{1,2}\\.))*bm\\.\\d\\.\\d\\.(devel |\\d).*"
	if matched, err := regexp.MatchString(bVersionPattern, bVersion); err == nil {
		if !matched {
			t.Errorf("BVersion %s does not match pattern %s\n", bVersion, bVersionPattern)
		}
	} else {
		t.Errorf("Error matching %s to pattern %s", bVersion, bVersionPattern)
	}
}

type description interface {
	Description() string
}

func TestAllFeatures(t *testing.T) {
	allFeatures, err := GetAllFeatures()
	if err != nil {
		t.Errorf("Error when GetAllFeatures %s", err)
	}
	for feaName, feature := range allFeatures {
		if name := feature.Name(); name == "" || name != feaName {
			t.Errorf("Feature %s name is wrong, get %s", feaName, name)
		}
		if ver := feature.Version(); ver == "" {
			t.Errorf("Feature %s version is wrong, get %s", feaName, ver)
		}
		// Test not panic.
		feature.Enabled()

		desc, ok := feature.(description)
		if ok {
			desc.Description()
		}

		feature.SetAttr("", nil)
		feature.SetAttr("XXX", nil)
		feature.SetAttr(attrDetail, nil)
		feature.SetAttr(attrHeapLimit, nil)

		feature.GetAttr("")
		feature.GetAttr("XXX")
		feature.GetAttr(attrDetail)
		feature.GetAttr(attrHeapLimit)
	}
}

func TestGetFeatures(t *testing.T) {
	var getFeature = func(t *testing.T, feature string) {
		_, err := GetFeature(feature)
		if err != nil && err != ErrNotSupport {
			t.Errorf("GetFeature[%s] return unexpect error:%s", feature, err)
		}
	}
	getFeature(t, FeatureBalancedgc)
	getFeature(t, FeatureMaxheap)
	getFeature(t, FeatureGCAdaptive)
	getFeature(t, FeatureGab)
	getFeature(t, FeatureBeastmode)
	getFeature(t, FeatureAdaptsched)
	getFeature(t, FeatureDynconf)
	getFeature(t, FeatureMemstats)
	getFeature(t, FeatureBversion)
	getFeature(t, FeatureTangoinfo)
}

func TestFeaturesMaxheap(t *testing.T) {
	_, err := GetFeature(FeatureMaxheap)
	if err == ErrNotSupport {
		t.Skip("skipping TestFeaturesMaxheap in versions that don't support the feature")
	}
	prev, err := SetMaxHeap(-1)
	if err != nil {
		if err == ErrNeedUpdateVersion {
			t.Skip("skipping TestFeaturesMaxheap in versions that don't support setAttr/getAttr")
		}
		t.Errorf("unexpect error:%s", err)
	}

	defer SetMaxHeap(prev)

	_, err = SetMaxHeap(10 * 1024 * 1024)
	if err != nil {
		t.Errorf("unexpect error:%s", err)
	}
	runtime.GC()

	currMaxHeap, err := SetMaxHeap(-1)
	if err != nil {
		t.Errorf("unexpect error:%s", err)
	}
	if currMaxHeap != 10*1024*1024 {
		t.Errorf("SetMaxHeap return wrong value, get %d, want %d", currMaxHeap, 10*1024*1024)
	}

	_, err = SetMaxHeap(20 * 1024 * 1024)
	if err != nil {
		t.Errorf("unexpect error:%s", err)
	}
	runtime.GC()

	currMaxHeap, err = SetMaxHeap(-1)
	if err != nil {
		t.Errorf("unexpect error:%s", err)
	}
	if currMaxHeap != 20*1024*1024 {
		t.Errorf("SetMaxHeap return wrong value, get %d, want %d", currMaxHeap, 20*1024*1024)
	}
}

func TestFeaturesDynconf(t *testing.T) {
	_, err := GetFeature(FeatureDynconf)
	if err == ErrNotSupport {
		t.Skip("skipping TestFeaturesDynconf in versions that don't support the feature")
	}
	res, err := ListDynconf("")
	if err != nil {
		if err == ErrNeedUpdateVersion {
			t.Skip("skipping TestFeaturesDynconf in versions that don't support attrDynconfCmdList")
		}
		t.Errorf("unexpect list error:%s", err)
	}
	nameSpace := "Test"
	value := "1"
	t.Run("RegisterDynconf", func(t *testing.T) {
		expectItem := fmt.Sprintf("config(ro): %s.AAA=%s", nameSpace, value)
		if strings.Contains(res, expectItem) {
			t.Fatalf("unexpected dynconf item: %s", expectItem)
		}
		if err := RegisterDynconf(nameSpace, "AAA", value); err != nil {
			t.Fatalf("unexpected register error: %s", err)
		}
		listed, err := ListDynconf("all")
		if err != nil {
			t.Fatalf("unexpected list error: %s", err)
		}
		if !strings.Contains(listed, expectItem) {
			t.Errorf("register dynconf failed: missing %s", expectItem)
		}
	})
	res, err = ListDynconf("all")
	if err != nil {
		t.Fatalf("unexpected list error: %s", err)
	}
	nameSpace = "runtime"
	key := "gctrace"
	previous, err := GetDynconf(nameSpace, key)
	if err != nil {
		t.Fatalf("get initial gctrace: %v", err)
	}
	t.Cleanup(func() {
		if _, err := SetDynconf(nameSpace, key, previous); err != nil {
			t.Errorf("restore gctrace: %v", err)
		}
	})
	expectItem := fmt.Sprintf("config(rw): %s.%s=%s", nameSpace, key, previous)
	if !strings.Contains(res, expectItem) {
		t.Fatalf("gctrace missing from list: %s", expectItem)
	}
	value = "1"
	if previous == value {
		value = "0"
	}
	res, err = SetDynconf(nameSpace, key, value)
	if err != nil || !strings.Contains(res, "Successful") {
		t.Fatalf("set gctrace: result %q, error %v", res, err)
	}
	res, err = GetDynconf(nameSpace, key)
	if err != nil {
		t.Fatalf("get updated gctrace: %v", err)
	}
	if res != value {
		t.Errorf("gctrace: got %q, want %q", res, value)
	}
}
