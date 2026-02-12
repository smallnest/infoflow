# 如流机器人非官方 Go SDK

[百度如流](https://infoflow-commercial.baidu.com/newweb/#/)（InfoFlow）消息机器人 Go SDK。

参考文档： https://qy.baidu.com/doc/index.html#/inner_serverapi/robot

## 功能

- 消息发送：支持文本、链接、图片、Markdown、@提醒等多种消息类型
- 消息接收：支持接收和处理百度如流消息，命令路由
- 签名验证：自动验证请求签名，保证安全性
- AES 加密：支持消息内容 AES 加密传输

## 安装

```bash
go get github.com/smallnest/infoflow
```

## 快速开始

### 使用 Robot（推荐）

```go
package main

import (
    "github.com/smallnest/infoflow"
)

func main() {
    // 创建机器人，同时支持发送和接收
    robot := infoflow.NewRobot(
        "https://your-webhook-url",  // webhook 地址
        ":8080",                      // 监听地址
        "your-token",                 // 验证令牌
        "your-aes-key",               // AES 解密密钥
    )

    // 注册命令处理器
    robot.AddHandler("hello", func(cmd, fromUserID string, body infoflow.Body, msg infoflow.HiMessage) error {
        // 回复消息
        return robot.Sender.SendMsg2Group(msg.GroupID,
            infoflow.CreateText("Hello, " + fromUserID),
        )
    })

    // 启动服务
    robot.Run()
}
```

### 仅发送消息

```go
package main

import (
    "github.com/smallnest/infoflow"
)

func main() {
    // 创建发送器
    sender := infoflow.NewSender("https://your-webhook-url")

    // 发送文本消息到群组
    err := sender.SendMsg2Group(123456,
        infoflow.CreateText("Hello, 世界!"),
    )
    if err != nil {
        panic(err)
    }

    // 发送多种类型消息
    err = sender.SendMsg2Group(123456,
        infoflow.CreateText("重要通知"),
        infoflow.CreateLink("https://example.com"),
        infoflow.CreateAtAll(),
    )
}
```

### 仅接收消息

```go
package main

import (
    "github.com/smallnest/infoflow"
)

func main() {
    // 创建接收器
    receiver := infoflow.NewReceiver(":8080", "your-token", "your-aes-key")

    // 注册命令处理器
    receiver.AddHandler("hello", func(cmd, fromUserID string, body infoflow.Body, msg infoflow.HiMessage) error {
        // 处理 hello 命令
        return nil
    })

    // 设置未知命令处理器
    receiver.SetUnknownHandler(func(cmd, fromUserID string, body infoflow.Body, msg infoflow.HiMessage) error {
        // 处理未知命令
        return nil
    })

    // 启动服务
    receiver.Run()
}
```

## 消息类型

### 文本消息

```go
// 简单文本
infoflow.CreateText("Hello")

// 格式化文本
infoflow.CreateTextf("Hello, %s", name)

// 带颜色的文本
infoflow.MarkRed("红色文字")
infoflow.MarkGreen("绿色文字")
infoflow.MarkGray("灰色文字")
infoflow.MarkColor("自定义颜色", "blue")
```

### 链接消息

```go
infoflow.CreateLink("https://example.com")
```

### 图片消息

```go
// 从 image.Image 创建
img := createImage()
infoflow.CreateImage(img)

// 从 URL 创建
infoflow.CreateImageFromURL("https://example.com/image.png")

// 从文件创建
infoflow.CreateImageFromFile("/path/to/image.png")
```

### @消息

```go
// @所有人
infoflow.CreateAtAll()

// @指定用户
infoflow.CreateAtSome("user1", "user2")
```

### Markdown 消息

```go
infoflow.CreateMarkdown("**粗体** 和 *斜体*")
```

## API 参考

### Robot

| 方法 | 说明 |
|------|------|
| `NewRobot(webhook, addr, token, aesKey string) *Robot` | 创建机器人 |
| `Run()` | 启动机器人接收服务 |
| `AddHandler(cmd string, handler Handler)` | 注册命令处理器 |
| `RemoveHandler(cmd string)` | 移除命令处理器 |
| `SetUnknownHandler(handler Handler)` | 设置未知命令处理器 |

### Sender

| 方法 | 说明 |
|------|------|
| `NewSender(webhook string) *Sender` | 创建发送器 |
| `SendMsg(toIDs []int64, messages ...any) error` | 发送消息到指定接收者 |
| `SendMsg2Group(toID int64, messages ...any) error` | 发送消息到指定群组 |

### Receiver

| 方法 | 说明 |
|------|------|
| `NewReceiver(addr, token, aesKey string) *Receiver` | 创建接收器 |
| `Run()` | 启动接收器服务 |
| `AddHandler(cmd string, handler Handler)` | 注册命令处理器 |
| `RemoveHandler(cmd string)` | 移除命令处理器 |
| `SetUnknownHandler(handler Handler)` | 设置未知命令处理器 |
| `GetHandler(name string) Handler` | 获取命令处理器 |

## 许可证

MIT License
