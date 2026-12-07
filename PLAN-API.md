# tslite 自有配置 API 计划

> 已确认：Q1 = d+e，Q2 = c+d，Q3 = ac，Q4 = 在 `Server` 上增加 `TSLite` 结构体。

## 1. 目标

在不改变 tsnet 风格 API 的前提下，增加一组 tslite 自有配置：

- 自定义上报包名 / UserAgent（默认 `tslite`）
- 自定义可信 DNS 后缀（默认 `tailscale.com`、`tailscale.io`）
- 自定义登录 URL 白名单（用于 Headscale 等自建控制平面）
- 注入自定义 DERP map（不依赖控制平面下发）

## 2. API

```go
type Server struct {
    // ... 现有字段 ...
    TSLite TSLiteConfig
}

type TSLiteConfig struct {
    // UserAgent 是 hostinfo 上报的包名，默认 "tslite"。
    UserAgent string

    // TrustedDomains 是视为控制平面的 DNS 后缀列表。
    // 同时用于 DERP bootstrap DNS 和登录跳转 URL 校验。
    // 默认 ["tailscale.com", "tailscale.io"]。
    TrustedDomains []string

    // LoginURL 是额外信任的登录地址（主机名），用于自建控制平面。
    LoginURL string

    // DERPMap 非 nil 时覆盖控制平面下发的 DERP map。
    DERPMap *tailcfg.DERPMap
}
```

零值行为与当前一致，不破坏已有调用。

## 3. 实现点

| 配置 | 注入位置 |
|---|---|
| `UserAgent` | `tslite.go` 的 `hostinfo.SetPackage`，默认改为 `tslite` |
| `TrustedDomains` | `fallbacknames.IsTrustedHost` + 全局 `SetTrustedDomains`；`ipnlocal.LocalBackend.SetTrustedDomains` |
| `LoginURL` | `ipnlocal.LocalBackend.SetLoginURL`，仅用于 `validPopBrowserURLLocked` 白名单，不改变控制平面地址 |
| `DERPMap` | `ipnlocal.LocalBackend.SetDERPMap`，在 `setNetMapLocked` 中浅拷贝 netmap 后替换 `DERPMap` |

`fallbacknames` 保留 `IsTailscaleHost` 作为默认包装，新增 `IsTrustedHost(host, domains)`；`dnsfallback` 的现有调用链无需改签名。

## 4. 测试

- `fallbacknames`：默认值、自定义后缀、大小写/尾点、非法域名。
- `tslite`：`TSLiteConfig` 默认值与零值行为。
- 集成测试沿用 `-tags=integration`。

## 5. 文档

README 增加“自建控制平面”小节，给出 `ControlURL` + `TSLite` 的组合示例。
