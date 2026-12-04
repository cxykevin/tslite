# 上游同步说明

- 上游仓库：`https://github.com/tailscale/tailscale`
- 基线提交：`5ad3413af4fb992231d4b9f21abffce3a9e878ef`（2026-12-03）
- 基线位置：`.upstream/tailscale`（不提交）
- 许可：BSD-3-Clause，见 `LICENSE` 与 `NOTICE`

## 包映射

```
tailscale.com/<path>  ->  github.com/cxykevin/tslite/internal/<path>
tailscale.com/tsnet   ->  github.com/cxykevin/tslite        (根包 tslite)
```

## 同步流程

1. `git -C .upstream/tailscale fetch && git -C .upstream/tailscale checkout <new-commit>`
2. 运行 `tools/genmap.sh` 重新生成 `pkgmap.tsv`
3. 运行 `tools/fork.sh` 重新拷贝依赖闭包并重写 import
4. 运行 `tools/fixbuildtags.py` 固化本项目的默认裁剪开关
5. `go build ./... && go test ./...`
6. 人工审查 diff，重点看 `control/`、`ipn/`、`wgengine/` 的协议变化；

## 裁剪原则

- 只保留 HTTP(S) 转发所需路径：`Server`、`Listen`、`Dial`、`HTTPClient`、
  `LocalClient`、`ListenTLS`、`LookupIP`、`Up`/`Start`/`Close`。
- 删除 Funnel、Services、SSH、UDP、Loopback、Pcap、WebClient、Taildrive、
  Taildrop、Serve、AppConnector、RouteCheck、logtail 上传等。
- 保留 AuthKey、AuthURL callback、OAuth ClientSecret 认证。
- 默认构建即裁剪版：不依赖外部 `-tags`，构建开关固化在源码中。
