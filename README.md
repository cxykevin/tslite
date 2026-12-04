# tslite

`tslite` 是从 [tailscale.com/tsnet](https://pkg.go.dev/tailscale.com/tsnet) 裁剪而来的
内嵌 Tailscale 节点，只保留 **HTTP(S) 服务转发**（含 WebSocket）所需能力。

> 状态：正在裁剪中。当前仓库包含上游基线、裁剪计划与体积基准；
> 可编译的 `tslite` 包在 `internal/` 迁移完成后提供。

## 目标

- 在 Go 程序里内嵌一个 Tailscale 节点，`Listen` 后直接 `http.Serve`
- 支持 HTTP、HTTPS（Tailscale 签发证书或自带 `tls.Config`）
- WebSocket 透明转发
- 认证支持 AuthKey、AuthURL callback、OAuth ClientSecret
- 状态存储与日志均可依赖注入
- 默认构建即裁剪版，不依赖额外 `-tags`

## 最小用法（裁剪完成后）

```go
srv := &tslite.Server{
    Hostname: "my-service",
    Dir:      "/var/lib/my-service",
    AuthKey:  os.Getenv("TS_AUTHKEY"),
}
defer srv.Close()

ln, err := srv.Listen("tcp", ":8080")
if err != nil {
    log.Fatal(err)
}
log.Fatal(http.Serve(ln, handler))
```

完整示例见 [`examples/http-server`](examples/http-server/main.go)。

## 文档

- [`PLAN.md`](PLAN.md)：裁剪计划、依赖分级、阶段验收
- [`BENCH.md`](BENCH.md)：裁前体积基准（完整版 vs 极限标签 vs UPX）
- [`UPSTREAM.md`](UPSTREAM.md)：上游同步与包映射

## 许可

BSD-3-Clause。包含来自 Tailscale Inc. 的代码，见 [`LICENSE`](LICENSE) 与 [`NOTICE`](NOTICE)。
本项目与 Tailscale Inc. 无隶属关系。
