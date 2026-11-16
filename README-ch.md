# TangoFeatures

[English Document](README.md)

tangofeatures 是一个可以查询当前使用的 Tango 版本、所支持的特性、以及动态设置某些特性的库。

## 背景

[Tango](https://github.com/bytedance/tango) 中当前已经有了很多的特性，部分需要在编译期开启，部分可以在运行时动态开启。  
从兼容性和隔离性考虑，Tango 很谨慎的提供对外导出接口，避免由于调用了 Tango 中特有的 API 在切换版本导致编译失败或运行错误的问题， 
一般是通过编译选项或者环境变量来控制和隔离的，这种方式也导致了无法简单获取当前版本所支持的特性，以及无法通过三方库进行动态设置。    

具体来说，兼容性包括：
- 使用不同 Go 版本时的编译问题
- 使用不同 Tango 版本时的编译问题

tangofeatures 是一个可以在不破坏上述条件的前提下，获取当前版本的特性支持情况以及进行动态设置的库。在不同的 Go 版本中可以编译成功，
对于不支持的特性，对其进行获取和调用时，会返回 error 而不会 panic。 同时，你也不需要跟随 Go 版本的升级而升级 tangofeatures 库。  
对于新特性，tangofeatures 会提供更便捷的调用方式，这时候你可以按需升级。

## 安装

```bash
go get github.com/bytedance/tangofeatures
```

## 使用  
1. 检查当前使用的 go 是 tango 还是标准 go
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

2. 获取当前使用的 tango 版本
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

3. 获取某个指定特性的版本号和开启情况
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

4. 获取所有支持的特性以及版本号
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

5. 设置某个特性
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

## `conv` 子包

`github.com/bytedance/tangofeatures/conv` 提供结构体/Map 转 `map[string]interface{}`（`ToStringMap`）以及兼容类型之间的拷贝与转换（`TypeToType`）。使用 Tango 编译时会调用 `tango/conv` 运行时实现；使用标准 Go 编译时自动回退到反射实现。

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

## 注意事项

开源 Tango 从 Go 1.26 起提供。特性及其动态设置能力取决于所用的 Tango 版本。
