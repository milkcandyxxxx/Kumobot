# Kumobot

![OneBot-11](https://img.shields.io/badge/OneBot-11-black)

## 起源

long long ago，一位传奇的少女...；好的不扯了。奶糖最早用的机器人是 [Yunzai-Bot](https://github.com/yoimiya-kokomi/miao-plugin)，中文名是云崽（一开始是专注于原神的相关功能，后续逐步扩展业务）。Kumo 在日语中有云的意思。所以直译过来是云机器人，不过我更想称之为"云宝"。

## 用途

本项目采用 go 语言编写(支持 1.24 及以上，低版本未测试)，用于接入各种协议的实现，进行各类聊天软件的插件开发及使用。

在尽可能保持功能完整的情况下尽可能的使插件的开发变的简单（目前仅实现 onebot11，onebot12 还在补）。

> **注意事项**
>
> 本人也是 go 初学者，bug、漏洞等可能会比较多。所以也希望大家在使用后，可以多提出一点修改建议，奶糖会尽可能修复！

## 快速开始

先说明一件事：云宝是个**库**，不是能直接双击跑的程序。所以用法是——你自己的项目把它拉下来，然后自己写 main.go 和 config.yaml。

（顺带提一句：`go install` 只能装可执行程序，拉库要用 `go get`，写 `go install` 会报 `package is not a main package`）

### 1. 建个自己的项目

```bash
mkdir mybot
cd mybot
go mod init mybot
go get github.com/milkcandyxxxx/Kumobot@master
```

> **注**：现在必须写 `@master`。`v0.0.5` 及以前的 tag 还是旧版写法，和下面的代码对不上。等下个版本打了 tag 就能改回 `@latest` 了。

### 2. 配置文件 config.yaml

丢在项目根目录就行（框架会在 `./` 和 `./config/` 下面找）：

```yaml
agreement:
  onebot11:
    websocket:
      ws_url: "ws://127.0.0.1:3001"
      token: ""
```

`ws_url` 填 OneBot 实现端的正向 WS 地址，`token` 对面设了就填，没设就留空。

### 3. main.go

```go
package main

import (
	"log"

	"github.com/milkcandyxxxx/Kumobot/adapter"
	"github.com/milkcandyxxxx/Kumobot/adapter/onebot11"
	"github.com/milkcandyxxxx/Kumobot/bot"

	"mybot/plugins/ping" // 你自己的插件
)

func main() {
	// 读配置
	if err := adapter.LoadConfig(); err != nil {
		log.Fatal("加载配置失败: ", err)
	}

	// 建 bot，选协议
	b := bot.NewBot(&adapter.GlobalConfig)
	b.SetAdapter(&onebot11.Adapter{
		AdapterInfo: adapter.InitializeAdapterInformation("onebot11"),
	})

	// 注册插件
	b.RegisterPlugin(ping.Ping{})

	// 把收到的消息交给调度器
	b.OnEvent(func(ev *adapter.Event) {
		b.Dispatch(ev)
	})

	// 连上并开始收消息
	b.Runbot()
	log.Println("已启动")

	select {} // 别让主协程退出
}
```

### 4. 跑起来

```bash
go mod tidy
go run .
```

日志里看到 `ws连接成功` 就通了。

要是没看到这行，说明地址填错了或者 OneBot 那边没开。这时候程序还是会打印"已启动"，但其实啥也不干，别被骗了，先查这个。

## 连接方式

目前只支持**正向 WebSocket**。

先用一个 OneBot 11 的实现端（[NapCat](https://github.com/NapNeko/NapCatQQ)、[LLOneBot](https://github.com/LLOneBot/LLOneBot)、go-cqhttp 都行），在那边开正向 WS，然后把地址和 token 填进 config.yaml。

## 插件的创建

plugins/ 下，一个文件夹就是一个插件。插件本质就是一个实现了 `Register(b *bot.Bot)` 的结构体。

```text
mybot
│  config.yaml
│  go.mod
│  main.go
│
└─plugins
    │
    └─ping
            ping.go
```

## 插件的基础格式

```go
package ping

import (
	"github.com/milkcandyxxxx/Kumobot/bot"
	"github.com/milkcandyxxxx/Kumobot/bot/ON11"
	"github.com/milkcandyxxxx/Kumobot/bot/rule"
)

type Ping struct{}

func (Ping) Register(b *bot.Bot) {
	p := b.OnPlugin(&bot.PluginInfo{
		Name:     "ping",
		Version:  "1.0.0",
		Author:   "milk",
		Help:     "回复 pong",
		Priority: 1,
	})

	ON11.OnMessage(p, func(ctx *ON11.Ctx) {
		ctx.Send("pong")
	}).OnRule(rule.OnCommand("ping"))
}
```

然后 main.go 里 `b.RegisterPlugin(ping.Ping{})` 注册一下就行了。

> **注**：一定要用 `ON11.OnMessage`、`ON11.OnChat` 这些，别用 `p.OnMessage`。后者 handler 拿到的是 `*bot.Ctx`，里面没有 `Send` 之类的发送方法，发不了消息（只有 `ON11.*` 帮你包了一层）。

`PluginInfo` 里的字段：`Name`、`Version`、`Author`、`Help`、`Priority`（数字大的先跑）、`Exclusive`（设成 true 就不再往下走别的插件了）。

## 三种响应器

### OnMessage 单次回复

```go
ON11.OnMessage(p, func(ctx *ON11.Ctx) {
	ctx.Send("pong")
}).OnRule(rule.OnCommand("ping"))
```

### OnChat 多轮会话

同一个人的后续消息都走 `ctx.Ch`，handler 一 return 会话就结束。

```go
ON11.OnChat(p, func(ctx *ON11.Ctx) {
	randNum := rand.Intn(100) + 1
	ctx.Send("请输入 1-100 的数字")

	for {
		ev := <-ctx.Ch
		if ev == nil { // 会话被外部结束时是 nil
			return
		}
		n, err := strconv.Atoi(strings.TrimSpace(ev.AltMessage))
		if err != nil {
			ctx.Send("请输入数字")
			continue
		}
		switch {
		case n > randNum:
			ctx.Send("大了")
		case n < randNum:
			ctx.Send("小了")
		default:
			ctx.Send("猜对了！")
			return
		}
	}
}).OnRule(rule.OnCommand("猜数字"))
```

### OnCron 定时任务

```go
ON11.OnCron(p, "0 0 8 * * *", func(ctx *ON11.CronCtx) {
	// 每天早上 8 点
	ctx.SendGroupMessage("123456789", "早安")
})
```

cron 是 6 位的（秒 分 时 日 月 周）。

### 几个容易踩的坑

- `OnChat` 不写 `OnRule`，每条消息都会开一个会话
- 定时任务里**没有** Event，所以 `ctx.Send()` 和 `ctx.SendGroupMessageAt()` 会空指针，得自己指定群号用 `ctx.SendGroupMessage`
- `OnRule` 目前是覆盖不是追加，一次要把规则传完；要"或"就用 `rule.AnyRule(...)` 包一下
- 规则一条都不写 = 每条消息都触发，一定要写

## 规则 Rule

规则就是个 `func(ctx *bot.Ctx) bool`，返回 true 就算命中。

- `rule.OnCommand(cmd)` 消息以 cmd 开头
- `rule.OnRegex(regex)` 正则匹配
- `rule.OnlyGroup()` 只在群里触发
- `rule.Group(groupID)` 指定群
- `rule.User(userID)` 指定人
- `rule.AllRule(a, b, ...)` 全都要满足
- `rule.AnyRule(a, b, ...)` 满足一个就行

也能直接写匿名函数：

```go
ON11.OnMessage(p, func(ctx *ON11.Ctx) {
	ctx.Send("早安")
}).OnRule(func(ctx *bot.Ctx) bool {
	return ctx.Event.AltMessage == "早安"
})
```

## 群里 @ 之后就不响应了？

这个是最容易踩的坑，奶糖自己也被坑过。

`rule.OnCommand` 比的是消息原文开头，但群里 @ 机器人之后，原文会变成这样：

```text
[CQ:at,qq=123456789] ping
```

以 `[` 开头，当然匹配不到 "ping"。

想要"必须 @ 我才响应"，得自己看消息段里有没有 at 自己：

```go
func atMe(ctx *bot.Ctx) bool {
	self := strconv.FormatInt(ctx.Event.SelfID, 10)
	for _, seg := range ctx.Event.Message {
		if seg.Type != "at" {
			continue
		}
		switch v := seg.Data["qq"].(type) {
		case string:
			if v == self {
				return true
			}
		case float64: // json 解出来是 float64
			if strconv.FormatInt(int64(v), 10) == self {
				return true
			}
		}
	}
	return false
}
```

拿文本的时候也别直接用 `AltMessage`（可能带 CQ 码），自己拼 text 段稳一点：

```go
func textOf(ev *adapter.Event) string {
	var sb strings.Builder
	for _, seg := range ev.Message {
		if seg.Type == "text" {
			if s, ok := seg.Data["text"].(string); ok {
				sb.WriteString(s)
			}
		}
	}
	return strings.TrimSpace(sb.String())
}
```

## 消息的基础格式

```go
type Event struct { // 共用字段
    Time       int64            // 事件时间戳
    SelfID     int64            // 机器人自己账号
    MessageID  string           // 消息唯一ID
    Message    []MessageSegment // 消息段数组
    UserID     string           // 发送者账号
    GroupID    string           // 群组账号
    AltMessage string           // OB11 的 raw_message，可能带 CQ 码
    DetailType string           // 事件细分类型，OB11 为 private / group
    Sender     OB11Sender       // 发送者详情
    // OneBot12 专属
    ID      string
    Self    BotSelf
    Type    string
    GuildID string
}
```

消息段长这样：`{Type: "text" / "image" / "at" / ..., Data: map[string]any}`。

## 具体方法介绍

### Ctx

消息上下文，`*ON11.Ctx` 里这些方法都能直接用：

- `ctx.Send(msg)` 一键回复，私聊回私聊，群聊自动 @ 对方
- `ctx.SendPrivateMessage(userID int64, msg)` 发私聊
- `ctx.SendGroupMessage(groupID string, msg)` 发群
- `ctx.SendGroupMessageAt(groupID, msg)` 发群并 @ 事件发送者
- `ctx.DeleteMsg(msgID int64)` 撤回
- `ctx.SendLike(userID int64, times int)` 点赞
- `ctx.SetGroupBan(groupID, userID int64, duration int64)` 禁言
- `ctx.SetGroupKick(groupID, userID int64, reject bool)` 踢人
- `ctx.GetGroupInfo(groupID string, noCache bool)` 查群信息
- `ctx.GetGroupMemberInfo(groupID, noCache, userID)` 查群成员
- `ctx.GetFriendList()` / `ctx.GetLoginInfo()` / `ctx.GetStatus()` 这几个

### Ctx.Event

就是上面那个 Event，比如 `ctx.Event.AltMessage`。

### Ctx.Ch

多轮会话的通道，要配合 `OnChat` 用：`ev := <-ctx.Ch`。

## 项目结构

```text
Kumobot
│  main.go          本仓库自带的调试入口
│  config.yaml      本地配置（别提交到仓库）
│
├─adapter           协议适配层
│  │  adapter.go      Adapter 接口
│  │  config.go       viper 读配置
│  │  event.go        统一事件模型
│  ├─onebot11        OneBot 11 实现（正向 WS）
│  └─onebot12        OneBot 12（还没写完）
│
├─bot               调度内核
│  │  bot.go           Bot 实例和生命周期
│  │  dispatcher.go    插件匹配和分发
│  │  plugin.go        插件/响应器注册
│  │  responder.go     响应器执行流程
│  │  ctx.go           上下文
│  ├─rule              规则库
│  ├─ON11              OneBot 11 的便捷包装（插件用这个）
│  └─general           协议无关层（还没写）
│
├─plugins           示例插件
│  │  ping.go         最简示例 + 猜数字
│  └─quxiang          假期去向（比较完整的例子，可以对着抄）
│
└─cmd               脚手架工具（还没弄好，先别用）
```

## 已知问题

还在写，这些是明确还没做的：

- 只支持 onebot11 的正向 WS，反向 WS 和 HTTP 都还没有
- onebot11 的公开 api 没铺全，`send_msg`、`can_send_record`、`get_version_info`、`get_group_honor_info` 这几个还没写
- 没有权限/管理员的体系，插件对所有人开放
- 没有存储封装，要存数据的插件得自己写文件（可以看 `plugins/quxiang`）
- 多轮会话没有超时，只能靠 handler 自己 return
- 只处理了 message 事件，notice（撤回、入群、戳一戳）、request（加好友、加群）、meta（心跳）都还没接
- cmd/ 那个脚手架工具的模板还是旧写法，生成出来的工程编译不过，先手动建项目吧
- 测试基本没有

## 开发

```bash
go build ./...
go vet ./...
gofmt -l .
```

提交之前保证 `go build ./...` 和 `go vet ./...` 是干净的就行。

## 鸣谢

- [Yunzai-Bot](https://github.com/yoimiya-kokomi/miao-plugin) 灵感来源
- [NapCat](https://github.com/NapNeko/NapCatQQ)、[go-cqhttp](https://github.com/Mrs4s/go-cqhttp) OneBot 实现端
- [OneBot 11 标准](https://github.com/botuniverse/onebot-11)
- [robfig/cron](https://github.com/robfig/cron)、[spf13/viper](https://github.com/spf13/viper)、[gorilla/websocket](https://github.com/gorilla/websocket)、[excelize](https://github.com/xuri/excelize)
