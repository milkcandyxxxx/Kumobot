# Kumobot

![OneBot-11](https://img.shields.io/badge/OneBot-11-black) ![Go](https://img.shields.io/badge/Go-1.24%2B-00ADD8)

## 起源

long long ago，一位传奇的少女...；好的不扯了。奶糖最早用的机器人是 [Yunzai-Bot](https://github.com/yoimiya-kokomi/miao-plugin)，中文名是云崽（一开始是专注于原神的相关功能，后续逐步扩展业务）。Kumo 在日语中有云的意思。所以直译过来是云机器人，不过我更想称之为"云宝"。

## 用途

本项目采用 go 语言编写(支持 1.24 及以上，低版本未测试)，用于接入各种协议的实现，进行各类聊天软件的插件开发及使用。

在尽可能保持功能完整的情况下尽可能的使插件的开发变的简单（目前实现的是 OneBot 11，OneBot 12 还在补）。现在 QQ 和 TG 都可以通过对应的 OneBot 11 实现端来接入。

> **注意事项**
>
> 本人也是 go 初学者，bug、漏洞等可能会比较多。所以也希望大家在使用后，可以多提出一点修改建议，奶糖会尽可能修复！

## 快速开始

先说明一件事，云宝的本体是个 **go 库**，你可以用它写自己的机器人项目。如果不想自己建 main.go 和 config.yaml 了，现在也可以直接用脚手架生成。

### 1. 用脚手架建项目（推荐）

先打开一个终端，进入你打算放机器人项目的文件夹，在里面执行：

```bash
go run github.com/milkcandyxxxx/Kumobot/cmd@v0.0.8
```

然后依次填项目名称、选择协议和插件就行（空格选中插件，回车确认）。

- 项目名称可以先填 `mybot`
- 协议选 OneBot V11（其他几个奶糖还没来得及接进去）
- 插件先选 ping，用来测试机器人是否能正常收发消息

> **注**：v0.0.8 实际打包进去的插件模板目前只有 ping。选择其他插件可能报找不到模板，等后续把模板同步上去再选就行。

生成出来的文件夹大概是这样的：

```text
mybot
│  config.yaml
│  go.mod
│  main.go
│
└─plugins
    └─ping
            ping.go
```

进到 mybot 文件夹，按第 2 步的 config.yaml 示例把配置填好，然后直接看后面第 4 步。

（顺带提一句，脚手架是可执行程序，可以用 `go run`，框架本身还是用 `go get` 拉到自己的项目里。）

### 2. 不用脚手架，手动建项目也行

```bash
mkdir mybot
cd mybot
go mod init mybot
go get github.com/milkcandyxxxx/Kumobot@v0.0.8
```

现在已经打了 v0.0.8 的 tag，也可以用 `@latest` 拉最新的发布版。v0.0.5 及以前的写法和现在不太一样，建议用新版本。

在 mybot 下面创建 config.yaml，位置在项目根目录就行（框架会在 `./` 和 `./config/` 下面找）。

```yaml
agreement:
  onebot11:
    websocket:
      ws_url: "ws://127.0.0.1:3001"
      token: ""
```

`ws_url` 填 OneBot 实现端的正向 WS 地址，`token` 对面设了就填，没设就留空。记得别把地址留空，机器人得有地方连才行。

### 3. main.go

如果你是手动建的项目，main.go 可以这么写（用了脚手架的话已经帮你写好了）。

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
	b.RegisterPlugin(ping.Plugin{})

	// 把收到的消息交给调度器
	b.OnEvent(func(ev *adapter.Event) {
		b.Dispatch(ev)
	})

	// 连上并开始收消息
	b.Runbot()
	select {} // 别让主协程退出
}
```

记得在 plugins/ping 下建一个 ping.go，代码可以直接用后面「插件的基础格式」里面那个。

### 4. 跑起来

先确认 OneBot 实现端已经开了正向 WS，然后在自己的项目根目录运行：

```bash
go mod tidy
go run .
```

日志里看到 `ws连接成功` 和 `bot启动成功` 就通了。给机器人发个 ping，它回你 pong，基础的收发消息就算跑通了（注意别带 @，后面会说为什么）。

如果只看到「正在连接适配器」，然后报连接失败，就先去查地址、token 和 OneBot 实现端。现在启动的日志已经整理过了，连接不上会直接报出来。

## 连接方式

框架这一侧目前支持的是 **OneBot 11 的正向 WebSocket**。

### QQ

先用一个 OneBot 11 的实现端（[NapCat](https://github.com/NapNeko/NapCatQQ)、[LLOneBot](https://github.com/LLOneBot/LLOneBot)、go-cqhttp 等），在那边开正向 WS，然后把地址和 token 填进 config.yaml。

### Telegram（TG）

如果想把云宝接到 TG 上，也可以用 [OneBots](https://github.com/lc-cn/onebots)。在 OneBots 里面配置 Telegram 适配器，填好 BotFather 给的 Bot Token，开启 OneBot 11 和正向 WS。

之后把 OneBots 给的 WS 地址和 OneBot 11 的 access_token 填到云宝的 config.yaml 就行。比如：

```yaml
agreement:
  onebot11:
    websocket:
      ws_url: "ws://127.0.0.1:6727/telegram/my_bot/onebot/v11"
      token: "你的 OneBot 11 access_token"
```

端口、账号标识按照自己 OneBots 的配置改。TG 的 Bot Token 是填在 OneBots 那边的，云宝这里填的是网关的 token，别填混了。

这也是一开始为什么想把协议和业务分开写。接入端只要把消息转换为框架能处理的 OneBot 11 事件，插件原来的写法就还能继续用。当然平台的功能不完全一样，像 QQ 的点赞、群名片这些 api 换到 TG 上就不一定能用了。

> 两边都记得把消息上报格式设置成 array（消息段数组）。目前框架处理消息段是按数组来的。TG 的群聊 @ 也和 QQ 不完全一样，如果只是测试 TG 的消息收发，建议先从私聊 ping 开始。

## 插件的创建

自己的项目里一般把插件放在 plugins/ 下，一个文件夹就是一个插件。插件本质就是一个实现了 `Register(b *bot.Bot)` 的结构体。脚手架生成的结构体统一叫 Plugin，自己写的话取什么名字都行。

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

type Plugin struct{}

func (Plugin) Register(b *bot.Bot) {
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

然后 main.go 里 `b.RegisterPlugin(ping.Plugin{})` 注册一下就行了。

> **注**：现在注册响应器直接用 `ON11.OnMessage`、`ON11.OnChat`、`ON11.OnCron` 这几个，旧版的 `p.OnMessage` 写法就不用了。`ON11.*` 帮你把底层上下文和 OneBot 11 的适配器包了一层，所以 handler 里可以直接发消息。

`PluginInfo` 里的字段：`Name`、`Version`、`Author`、`Help`、`Priority`（数字大的先跑）、`Exclusive`（设成 true 就不再往下走后面的插件了，即使这个插件没有匹配到规则也会停止分发）。

## 三种响应器

### OnMessage 单次回复

```go
ON11.OnMessage(p, func(ctx *ON11.Ctx) {
	ctx.Send("pong")
}).OnRule(rule.OnCommand("ping"))
```

### OnChat 多轮会话

同一个人在同一个群（私聊则是同一个人）的后续消息都走 `ctx.Ch`，不需要再匹配指令，handler 一 return 会话就结束。收到的后续消息会先交给会话，这段时间其他插件就不会收到这人的这条消息了。

```go
ON11.OnChat(p, func(ctx *ON11.Ctx) {
	randNum := rand.Intn(100) + 1
	ctx.Send("请输入 1-100 的数字")

	for {
		ev := <-ctx.Ch
		if ev == nil {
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

cron 是 6 位的（秒 分 时 日 月 周），目前是在 Runbot 连接成功之后启动。定时任务的上下文是 `*ON11.CronCtx`，没有某条具体的聊天消息。

### 几个容易踩的坑

- `OnChat` 不写 `OnRule`，每条消息都有可能开一个会话，记得设置触发条件和退出条件
- 定时任务里**没有** Event，也没有 `ctx.Send()`，得自己指定群号或用户，使用 `ctx.SendGroupMessage` 或 `ctx.SendPrivateMessage`。不要在这里用依赖 Event 的 `ctx.SendGroupMessageAt()`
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
    SubType    string           // 事件子类型
    SelfID     int64            // 机器人自己账号
    MessageID  string           // 消息唯一ID
    Message    []MessageSegment // 消息段数组
    UserID     string           // 发送者账号
    GroupID    string           // 群组账号
    AltMessage string           // OB11 的 raw_message，可能带 CQ 码
    DetailType string           // 事件细分类型，OB11 为 private / group
    Sender     OB11Sender       // 发送者详情
    PostType   string           // 事件大类（OB11）
    MessageType string          // 消息类型（OB11）
    Anonymous  any              // 匿名信息
    // OneBot12 专属
    ID      string
    Self    BotSelf
    Type    string
    GuildID string
}
```

消息段的 Type 是 text、image、at 等类型，Data 是对应的 `map[string]any`。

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
- `ctx.CallAction(action, params)` 直接调用 OneBot 的 api，有些方法奶糖还没单独封装，可以先走这个（前提是实现端支持该 action）

如果没有消息上下文，但自己手里有 b，也能用 `b.ON11()` 拿到当前的 OneBot 11 适配器。

### Ctx.Event

就是上面那个 Event，比如 `ctx.Event.AltMessage`。

另外还有 `ctx.Event.GetMessageText()`，它优先返回 AltMessage，AltMessage 为空时才会拼接 text 消息段。所以需要把 @、CQ 码这些过滤掉的话，还是用上面的 textOf 写法。

### Ctx.Ch

多轮会话的通道，要配合 `OnChat` 用：`ev := <-ctx.Ch`。

## 项目结构

```text
Kumobot
│  go.mod
│  README.md
│
├─adapter           协议适配层
│  │  adapter.go      Adapter 接口
│  │  config.go       viper 读配置
│  │  event.go        统一事件模型
│  ├─onebot11        OneBot 11 实现（正向 WS）
│  └─onebot12        OneBot 12（还没写完）
│
├─bot               调度内核
│  │  bot.go           Bot 实例和生命周期、定时任务
│  │  dispatcher.go    插件匹配和分发
│  │  plugin.go        插件/响应器注册
│  │  responder.go     响应器执行流程
│  │  ctx.go           上下文
│  ├─rule              规则库
│  ├─ON11              OneBot 11 的便捷包装（插件用这个）
│  └─general           协议无关层（还没写）
│
└─cmd               脚手架工具
    │  main.go         命令行表单和项目生成
    └─templates       main、config、go.mod 和插件模板
```

平时奶糖还会在项目根目录额外放 main.go、config.yaml 和 plugins/ 来调试插件，这几个是本地机器人项目用的东西，拉框架的库本身不需要它们。

## 脚手架里的插件

目前本地准备了下面这些模板。

| 插件 | 用途 |
| --- | --- |
| ping | 发 ping 回 pong，测试连接 |
| status | 查看运行时长、内存、插件数量等 |
| echo | 消息复读 |
| sign | 每日签到 |
| weather | 天气查询（需要配置和风天气的接口） |
| chat | AI 对话（需要配置模型接口） |
| statistics | 消息统计 |
| game | 猜数字小游戏 |

其中 v0.0.8 的发布版可以先用 ping，其他模板等整理好再一起补上。天气和 AI 对话需要自己的 API 配置，别直接把 key 写在准备上传的模板里。

之前还写了个假期去向的插件（本地是 `plugins/quxiangdemo`）。用文件存学号绑定及每周记录，通过消息完成留校、外出填报，也能手动提醒未填的人和导出 Excel。算是拿云宝做实际应用的一个例子。这个插件需要自己的名单和表格模板，里面有真实信息的文件就不要往仓库传了。

## 已知问题

还在写，这些是明确还没做完的：

- 框架只实现了 onebot11 的正向 WS，反向 WS 和 HTTP 还没写，onebot12 还没接到插件调度器里
- onebot11 的公开 api 没铺全，`send_msg`、`can_send_record`、`get_version_info`、`get_group_honor_info` 这几个还没写成方法，可以先用 `CallAction` 调用实现端支持的接口
- 没有权限/管理员的体系，需要限制使用范围的插件得自己写规则
- 没有统一存储封装，要存数据的插件得自己写文件
- 多轮会话没有框架级的超时，可以在 handler 里自己控制
- 只处理了私聊和群聊的 message 事件，notice（撤回、入群、戳一戳）、request（加好友、加群）、meta（心跳）都还没接进插件流程
- WS 断开后现在会尝试重连，不过重连、动作响应超时以及并发写 WS 这块还得再完善一下
- 脚手架已经能创建项目和注册插件了，暂时只有 OneBot V11 可以选，发布版其他插件模板也还需要补
- 测试这块还没写多少，本地目前有调度器的 benchmark
- `go vet` 目前还会在 onebot11 里提示一个未导出字段写了 json tag，奶糖后面再修一下

## 开发

```bash
go build ./...
go test ./...
go vet ./...
gofmt -l .
```

如果你在本地还放了 `bot/bench_dispatch_test.go`，也可以测一下调度器：

```bash
go test ./bot -run '^$' -bench BenchmarkDispatch -benchmem
```

提交之前先 build、test 一下，顺手看看 vet 的提示。config.yaml（尤其是 token）、插件自己的数据文件和个人 API Key 这些别一起提交上去。

## 鸣谢

- [Yunzai-Bot](https://github.com/yoimiya-kokomi/miao-plugin) 灵感来源
- [NapCat](https://github.com/NapNeko/NapCatQQ)、[go-cqhttp](https://github.com/Mrs4s/go-cqhttp) OneBot 实现端
- [OneBots](https://github.com/lc-cn/onebots) 多平台的 OneBot 网关
- [OneBot 11 标准](https://github.com/botuniverse/onebot-11)
- [robfig/cron](https://github.com/robfig/cron)、[spf13/viper](https://github.com/spf13/viper)、[gorilla/websocket](https://github.com/gorilla/websocket)、[excelize](https://github.com/xuri/excelize)
