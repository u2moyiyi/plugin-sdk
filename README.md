# plugin-sdk

EleAdmin 插件开发 SDK。用于开发 EleAdmin v2 后台管理系统的插件。

## 使用方法

```go
package main

import (
    "context"
    "github.com/u2moyiyi/plugin-sdk"
)

type MyPlugin struct {
    sdk.BasePlugin
}

func (p *MyPlugin) HandleRequest(ctx context.Context, req *sdk.Request) *sdk.Response {
    switch {
    case req.Path == "/hello" && req.Method == "GET":
        return sdk.JSON(map[string]string{"message": "hello"})
    default:
        return sdk.NotFound()
    }
}

func main() {
    plugin := &MyPlugin{}
    // 初始化（加载 plugin.toml）
    plugin.Init("plugin.toml")
    // 启动插件服务
    sdk.Serve(plugin)
}
```

## 构建

```bash
go build -o plugin .
```
