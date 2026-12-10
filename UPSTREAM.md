# 上游同步说明

- 上游仓库：`https://github.com/tailscale/tailscale`
- 上游版本：`v1.106.4`（最新稳定版，2026-12-03）
- 基线提交：`495fc46e0376ace00c2c941cafd9d43a7be01e73`（2026-12-03）
- 对应 tslite 版本：`0.0.2`
- 基线位置：`.upstream/tailscale`（已入库，作为嵌套 Go module，不参与根模块编译）
- 根模块完全自包含：`internal/` 已包含全部依赖，`go.mod` 不 require `tailscale.com`
- 许可：BSD-3-Clause，见 `LICENSE` 与 `NOTICE`

## 包映射

```
tailscale.com/<path>  ->  github.com/cxykevin/tslite/internal/<path>
tailscale.com/tsnet   ->  github.com/cxykevin/tslite        (根包 tslite)
```

## 同步流程

1. 在临时目录 `git clone https://github.com/tailscale/tailscale` 到新提交，
   删除其 `.git` 后覆盖 `.upstream/tailscale`
2. 运行 `python3 tools/fork.py` 重新拷贝依赖闭包并重写 import
3. 运行 `python3 tools/fixbuildtags.py` 固化本项目的默认裁剪开关
4. （如需）重新应用根包的 API 裁剪与文档修改
5. `go build ./... && go test .`
6. 人工审查 diff，重点看 `control/`、`ipn/`、`wgengine/` 的协议变化

## 裁剪原则

- 只保留 HTTP(S) 转发所需路径：`Server`、`Listen`、`Dial`、`HTTPClient`、
  `LocalClient`、`ListenTLS`、`LookupIP`、`Up`/`Start`/`Close`。
- 删除 Funnel、Services、SSH、UDP、Loopback、Pcap、WebClient、Taildrive、
  Taildrop、Serve、AppConnector、RouteCheck、logtail 上传等。
- 保留 AuthKey、AuthURL callback、OAuth ClientSecret 认证。
- 默认构建即裁剪版：不依赖外部 `-tags`，构建开关固化在源码中。
