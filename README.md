# tslite

`tslite` 是从 [tailscale.com/tsnet](https://pkg.go.dev/tailscale.com/tsnet) 裁剪而来的
内嵌 Tailscale 节点，只保留 **HTTP(S) 服务转发**（含 WebSocket）所需能力。

- 在 Go 进程里直接 `Listen`，用标准 `net/http` 提供服务，无需 tailscaled
- 支持 HTTP、HTTPS（Tailscale 签发证书或自带 `tls.Config`）
- WebSocket 透明转发（标准库 `httputil.ReverseProxy` 处理 101 Upgrade）
- 认证：AuthKey、AuthURL callback、OAuth ClientSecret
- 日志与状态存储均可依赖注入
- 默认构建即裁剪版，不需要任何 `-tags`

当前版本：**0.0.2**，上游基线为 Tailscale 最新稳定版 **v1.106.4**。

## 安装

```bash
go get github.com/cxykevin/tslite
```

模块完全自包含：`internal/` 已包含全部依赖，`go.mod` 不依赖 `tailscale.com`。
仓库中的 `.upstream/` 只是上游源码参考，作为嵌套 module 不参与编译。

## 最小用法

```go
package main

import (
	"log"
	"net/http"
	"os"

	"github.com/cxykevin/tslite"
)

func main() {
	srv := &tslite.Server{
		Hostname: "my-service",
		Dir:      "/var/lib/my-service", // 可选，默认 os.UserConfigDir()/tslite-<prog>
		AuthKey:  os.Getenv("TS_AUTHKEY"),
	}
	srv.AuthURL = func(url string) {
		log.Printf("open this URL to authenticate: %s", url)
	}
	defer srv.Close()

	ln, err := srv.Listen("tcp", ":8080")
	if err != nil {
		log.Fatal(err)
	}
	log.Fatal(http.Serve(ln, http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		w.Write([]byte("hello from tslite\n"))
	})))
}
```

完整示例：

- [`examples/http-server`](examples/http-server/main.go)：HTTP/HTTPS 反向代理，支持 WebSocket
- [`examples/custom-tls`](examples/custom-tls/main.go)：使用自带证书的 HTTPS 监听

## HTTPS

```go
// 使用 Tailscale 签发的证书（需在后台开启 MagicDNS 和 HTTPS）
ln, err := srv.ListenTLS("tcp", ":443")

// 或使用自带证书
ln, err := srv.ListenTLSConfig("tcp", ":443", &tls.Config{
	Certificates: []tls.Certificate{cert},
})
```

## 认证

按优先级：

1. `Server.AuthKey`
2. `TS_AUTHKEY` / `TS_AUTH_KEY`
3. OAuth ClientSecret（`Server.ClientSecret` 或 `TS_CLIENT_SECRET`）
4. `Server.AuthURL` callback
5. 交互式登录 URL（回退到 `UserLogf`）

已登录状态下 AuthKey 会被忽略；设置 `TSNET_FORCE_LOGIN=1` 可强制重新登录。

## fake-IP / TUN 代理环境

如果本机默认路由被 mihomo/Clash 等 fake-IP TUN 接管，tslite 默认的 `netns`
拨号会绑定物理网卡，控制平面连接可能卡在 `SYN-SENT`。把 `Server.SystemDial`
换成普通 `net.Dialer`，让内核按路由表走代理即可：

```go
srv.SystemDial = func(ctx context.Context, network, address string) (net.Conn, error) {
	return (&net.Dialer{}).DialContext(ctx, network, address)
}
```

## 日志与状态存储

```go
srv.SetLogger(log.Default())        // 同时设置 Logf 和 UserLogf
srv.Logf = log.Printf               // 也可以单独设置
srv.UserLogf = log.Printf
srv.Store = myStore                 // 实现 ipn.StateStore 即可
```

- `Logf` 默认 `logger.Logf`（即 `log.Printf`）
- `Store` 为 nil 时使用 `Dir/tailscaled.state` 文件存储
- `Dir` 默认为 `os.UserConfigDir()/tslite-<程序名>`

## tslite 自有配置

`Server.TSLite` 集中放置 tslite 专有配置，零值保持原有行为：

```go
srv := &tslite.Server{
	Hostname:   "my-service",
	ControlURL: "https://headscale.example.com",
	AuthKey:    os.Getenv("TS_AUTHKEY"),
	TSLite: tslite.TSLiteConfig{
		UserAgent:      "my-service",                // hostinfo 上报包名，默认 "tslite"
		TrustedDomains: []string{"example.com"},     // 默认 tailscale.com / tailscale.io
		LoginURL:       "https://login.example.com", // 额外信任的登录主机
		DERPMap:        myDERPMap,                   // 覆盖控制平面下发的 DERP map
	},
}
```

- `TrustedDomains`：同时作用于 DERP bootstrap DNS 和登录跳转 URL 校验，自建控制平面时填自己的域名。
- `LoginURL`：只把该主机加入登录跳转白名单，不改变实际的 `ControlURL`。
- `DERPMap`：完全自建 DERP 时注入，避免依赖控制平面下发。
- `UserAgent`：会覆盖进程级的 hostinfo 包名，多个 `Server` 实例时应保持一致。

## 与 tsnet 的差异

已删除：Funnel、Tailscale Services、SSH、UDP 监听、Taildrop、Taildrive、
Serve 配置、Web 客户端、App Connector、Route Check、logtail 上传、
Tailnet Lock、portmapper、系统策略等。

保留：`Listen`、`Dial`、`HTTPClient`、`LocalClient`、`ListenTLS`、
`ListenTLSConfig`、`Up`/`Start`/`Close`、`LookupIP`、`TailscaleIPs`、
`CertDomains`。

## 体积

`CGO_ENABLED=0` + `-s -w` + `-trimpath` + UPX `--best --lzma`：

| 版本 | 原始 | UPX |
|---|---:|---:|
| 完整 tsnet | 21.92 MiB | 6.42 MiB |
| tslite（默认构建） | 17.39 MiB | **5.07 MiB** |

详见 [`BENCH.md`](BENCH.md)。

## 文档

- [`PLAN.md`](PLAN.md)：裁剪计划、依赖分级、阶段验收
- [`BENCH.md`](BENCH.md)：体积基准
- [`UPSTREAM.md`](UPSTREAM.md)：上游同步与包映射

## 许可

BSD-3-Clause。包含来自 Tailscale Inc. 的代码，见 [`LICENSE`](LICENSE) 与 [`NOTICE`](NOTICE)。
本项目与 Tailscale Inc. 无隶属关系。
