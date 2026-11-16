# TangoFeatures

[中文文档](README-ch.md)

tangofeatures is a library that can query current Tango version, which features are supported, and dynamically set certain features.

## Background

There are already many features in [Tango](https://github.com/bytedance/tango), some of which need to be enabled at compile time, and some of which can be dynamically enabled at runtime.  
From the perspective of compatibility and isolation, Tango is very careful to provide external export apis to avoid the problem of compilation failure or running error caused when changing build versions due to calling the specific API in Tango.  
Generally, it is controlled and isolated through build tags or environment variables. This method also makes it impossible to simply obtain the features supported by the current version and to dynamically set them through third-party libraries.

Specifically, compatibility includes:
- Compilation issues when using different Go versions
- Compilation issues when using different Tango versions

tangofeatures is a library that can get the feature support of the current version and make dynamic settings without breaking the above conditions.
It can be compiled successfully in different Go versions. For unsupported features, when getting and calling them, an error will be returned instead of panic.
At the same time, you do not need to upgrade the tangofeatures library with Go version upgrades.
For new features, tangofeatures will provide a more convenient way of calling, and you can upgrade as needed.

## Install

```bash
go get github.com/bytedance/tangofeatures
```

## How to use
1. Check whether the Go used is Tango or standard Go
```go
package main

import (
	"fmt"

	"github.com/bytedance/tangofeatures"
)

func main() {
	fmt.Println(tangofeatures.IsTango())
}
```

2. Get the current tango version
```go
package main

import (
	"fmt"

	"github.com/bytedance/tangofeatures"
)

func main() {
	fmt.Println(tangofeatures.GetTangoVersion())
}
```

3. Get the version and enablement of a specified feature
```go
package main

import (
	"fmt"

	"github.com/bytedance/tangofeatures"
)

func main() {
	if isSupported := tangofeatures.IsSupport(tangofeatures.FeatureMaxheap); !isSupported {
		return
	}
	fea, err := tangofeatures.GetFeature(tangofeatures.FeatureMaxheap)
	if err != nil {
		fmt.Println(err)
		return
	}
	fmt.Println(fea.Name(), fea.Version(), fea.Enabled())
}
```

4. Get all supported features and versions
```go
package main

import (
	"fmt"

	"github.com/bytedance/tangofeatures"
)

func main() {
	features, err := tangofeatures.GetAllFeatures()
	if err != nil {
		fmt.Println(err)
		return
	}
	for name, feature := range features {
		fmt.Println(name, feature.Version(), feature.Enabled())
	}
}
```

5. Set the feature
```go
package main

import (
	"fmt"

	"github.com/bytedance/tangofeatures"
)

func main() {
	prev, err := tangofeatures.SetMaxHeap(1024 * 1024 * 1024)
	fmt.Println(prev, err)
}
```

## `conv` Package

`github.com/bytedance/tangofeatures/conv` provides struct/map-to-`map[string]interface{}` conversion (`ToStringMap`) and value copying/conversion between compatible types (`TypeToType`). When built with Tango, it uses the runtime implementation in `tango/conv`; when built with standard Go, it falls back to a reflection-based implementation.

```go
package main

import (
	"fmt"

	"github.com/bytedance/tangofeatures/conv"
)

type Source struct {
	Name  string `json:"name"`
	Count int    `json:"count"`
}

type Target struct {
	Name  string `json:"name"`
	Count int64  `json:"count"`
}

func main() {
	c := &conv.Converter{}

	m, err := c.ToStringMap(Source{Name: "demo", Count: 3})
	fmt.Println(m, err)

	var dst Target
	err = c.TypeToType(Source{Name: "demo", Count: 3}, &dst)
	fmt.Println(dst, err)
}
```

## Notes

Open-source Tango starts with Go 1.26. Feature availability and support for changing settings at runtime depend on the Tango version.
