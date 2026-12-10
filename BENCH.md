# tslite 体积基准（裁前）

> 目的：在改动源码前，先量化「编译选项 + 构建标签 + UPX」能带来多少体积收益。
> 环境：Go 1.27.4 linux/amd64、UPX 5.2.0、`CGO_ENABLED=0`。
> 程序：`examples/http-server`（tsnet `Listen` + `http.Server` + `ReverseProxy`，支持 WebSocket）。

## 构建命令

```bash
# V0 完整版
CGO_ENABLED=0 go build -trimpath -buildvcs=false -ldflags="-s -w" -o tslite-v0 ./server
# V1 极限 omit 标签
CGO_ENABLED=0 go build -tags "$(cat tags.txt)" -trimpath -buildvcs=false \
    -ldflags="-s -w" -o tslite-v1 ./server
# 压缩
upx --best --lzma tslite-v0
```

`tags.txt` 为 68 个 `ts_omit_*`，保留 `acme`、`netstack`、`dns`、`nattraversal`、
`udptransport`、`ipnbus`、`conn25`、`connreject`、`bakedroots`、`gro`。

## 结果

> 下列体积数据在 v1.107 基线上测得。0.0.2 已降级到上游 v1.106.4，
> 本版仅验证编译与测试，未重新测量二进制体积。

| 版本 | 说明 | 原始 | UPX LZMA | 相对 V0 |
|---|---|---:|---:|---:|
| V0 | 完整 tsnet（未裁剪） | 22,737,056 B（21.68 MiB） | **6,721,852 B（6.41 MiB）** | 100% |
| V1 | 68 个 `ts_omit_*` 标签 | 17,903,776 B（17.07 MiB） | **5,271,136 B（5.03 MiB）** | 78.4% |
| V2 | V1 + 删 6 个 feature 注册 | 17,891,488 B（17.06 MiB） | **5,266,428 B（5.02 MiB）** | 78.3% |
| Fork 基线 | 本仓库，254 包（未裁剪） | 22,986,912 B（21.92 MiB） | 6,726,460 B（6.42 MiB） | 100.0% |
| buildfeatures 固化 | 68 个 feature 默认关闭（保留 oauth） | 21,278,880 B（20.29 MiB） | 6,289,908 B（6.00 MiB） | 93.5% |
| 文件级 tag 固化 | 默认构建即裁剪版，无需 `-tags` | 18,243,744 B（17.40 MiB） | **5,320,360 B（5.07 MiB）** | 79.1% |
| P2 API 裁剪 | 删 Funnel/Services/SSH/UDP/Loopback 等 | 18,235,552 B（17.39 MiB） | **5,318,484 B（5.07 MiB）** | 79.1% |

- 符号裁剪 + `-trimpath` + `CGO_ENABLED=0`（未 UPX）：
  V0 从默认构建约 30 MiB 降到 21.7 MiB。
- UPX `--best --lzma` 压缩率稳定在 **29.4%–29.6%**。
- 极限标签相比完整版：raw **-21.3%**，UPX **-21.6%**。
- 删 feature 注册相比 V1：raw **-0.07%**（12 KB），UPX **-0.09%**（4.7 KB），
  边际收益接近 0：`ts_omit_*` 已让这些包不进入二进制。

## 结论

1. **最划算的是编译选项 + UPX**：21.7 MiB → 6.4 MiB，不需要改一行代码。
2. **极限标签再省 1.45 MiB（-21%）**，代价是关闭日志上传、Taildrive、
   Funnel/Serve、SSH、Taildrop、Web 客户端、Tailnet Lock、portmapper 等，
   与 tslite 的目标一致，可以直接采用。
3. **源码层面删 feature import 对体积无意义**，后续裁剪只应针对
   `ipnlocal` 等仍被链接的大包做文件级删除。
4. 剩余 5.0 MiB 的主体是 gVisor（userspace netstack）、wireguard-go、
   magicsock、controlclient、net/dns；这些无法通过删 API 去掉。

## 注意

- UPX 会增加启动时的解压开销，并可能被部分安全策略（IMA/SELinux）拒绝加载；
  发布版可提供 upx 与非 upx 两个产物。
- UPX 后 `go version -m`、pprof 符号会失效；`-s -w` 已去掉 DWARF 调试信息。
- 未跑 `upx --ultra-brute`（收益通常 <1%，耗时很长）。

## 可复现产物（临时目录）

`/tmp/tslite-v0`、`/tmp/tslite-v1`、`/tmp/tslite-v2` 及对应 `.upx` 文件。
`/tmp/tslite-tags.txt` 保存了标签列表。
