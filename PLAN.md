# tslite 裁剪计划

## 执行状态（已完成）

| 阶段 | 状态 | 结果 |
|---|---|---|
| P0 仓库与工具 | 完成 | https://github.com/cxykevin/tslite；`tools/fork.py`、`tools/fixbuildtags.py` |
| P1 机械 fork | 完成 | 254 包 / 1143 文件迁入 `internal/`，`go build ./...` 通过 |
| P2 根包裁剪 | 完成 | 2550 → 1537 行；AuthURL callback、SetLogger、Dir 默认、ListenTLSConfig |
| P3 固化 omit | 完成 | buildfeatures 与文件级 tag 写入源码，默认构建即裁剪，保留 OAuth |
| P4 测试 | 完成 | `tslite_test.go` + `integration_test.go`（`-tags=integration`） |
| P5 文档与示例 | 完成 | README、`examples/http-server`、`examples/custom-tls` |

体积：完整 6.42 MiB → tslite 5.07 MiB（UPX，详见 `BENCH.md`）。

---


> 目标：把 `tailscale.com/tsnet` 及相关内部包 fork 到 `github.com/cxykevin/tslite`，
> 只保留「内嵌 HTTP(S) 服务转发（含 WebSocket）」所需能力。
>
> 仓库：https://github.com/cxykevin/tslite（已创建并推送初始提交）
>
> 上游基线：`tailscale/tailscale@5ad3413af4fb992231d4b9f21abffce3a9e878ef`（2026-12-03）
> 本地副本：`.upstream/tailscale`（40MB，1845 个非测试 .go 文件）

---

## 1. 已确认的需求

| 项 | 决定 |
|---|---|
| API 风格 | tsnet 风格，不改调用方式 |
| 认证 | AuthKey + AuthURL callback + OAuth ClientSecret（保留 oauthkey） |
| HTTPS | 自动证书（Tailscale ACME）+ 用户自带 `tls.Config` 都支持 |
| WebSocket | 使用现有实现，不额外封装 |
| 访问控制 | 不做（删除相关逻辑） |
| 测试 | 自己写简单测试 |
| 状态存储 | 依赖注入，`Dir` 提供默认值 |
| 日志 | 依赖注入，默认 `logger.Logf`，类 gorm 的可替换日志 |
| 删除项 | Funnel、Services、SSH、UDP、Loopback、Pcap、WebClient、logtail 上传等 |

---

## 2. 依赖现状（实测）

`go list -deps ./tsnet` 的编译闭包：

| 类别 | 包数 |
|---|---|
| 标准库 | 222 |
| `tailscale.com/*` | **209** |
| 第三方 | **141** |
| 合计 | 572 |

`tailscale.com` 内部约 **17.96 万行**非测试代码（下表按二级目录）：

| 目录 | 包数 | 行数 |
|---|---|---|
| net | 45 | 38974 |
| ipn | 10 | 34130 |
| wgengine | 11 | 20307 |
| util | 50 | 18343 |
| tailcfg | 3 | 8442 |
| control | 6 | 7119 |
| client | 4 | 6496 |
| types | 22 | 6293 |
| feature | 16 | 5816 |
| tsweb | 4 | 4682 |
| tka | 1 | 4248 |
| tsnet | 1 | 3069 |
| tempfork | 3 | 3011 |
| derp | 3 | 2862 |
| logtail | 2 | 2246 |
| health | 2 | 2072 |

第三方大头：gVisor 41 包、golang.org/x 39 包、wireguard-go 9 包、
bart 8 包、klauspost/compress 8 包、goupnp 6 包、coder/websocket 4 包。

### 2.1 关键结论（必须先知道）

`tsnet` 的核心链路是**固有**的，无法靠删文件消除：

- gVisor netstack（41 包）—— 用户态 TCP/IP 栈，没它就没有 `Listen/Dial`
- wireguard-go + magicsock（11.7k 行）—— 组网与 NAT 穿透
- controlclient（4.6k 行）—— 控制协议登录/同步
- `ipn/ipnlocal`（21.7k 行）—— LocalBackend，netstack 与 pref 的粘合层
- `net/dns` + `net/netmon` + `net/tailcfg` —— DNS、网卡监控、协议类型

裁前实测（`BENCH.md`，`examples/http-server`）：

| 版本 | 原始 | UPX `--best --lzma` |
|---|---:|---:|
| 完整 tsnet | 21.68 MiB | **6.41 MiB** |
| 68 个 `ts_omit_*` | 17.07 MiB | **5.03 MiB** |
| 再加删 6 个 feature 注册 | 17.06 MiB | 5.02 MiB |

结论：编译选项（`-s -w`/`-trimpath`/`CGO_ENABLED=0`）+ UPX 是主要收益（-70%），
极限标签再降 21%；删 feature import 对体积几乎没有影响（<0.1%）。
完整源码裁剪预计再降 5–10%，主要来自 `ipnlocal` 文件级删除。
包数/行数仍预计 209 → 约 185（-11%）/ 17.9 万 → 15.5 万（-13%），
但它们对二进制体积的贡献小于编译选项与标签。

### 2.2 可删除依赖分级

**A 级：tsnet 直接 import 的可选 feature，删除收益确定**

移除 6 个注册（保留 `feature/acme`）后，实测闭包 209 → 193 包，消失 16 包 / 5895 行：

```
net/portmapper
net/tshttpproxy
wgengine/netlog
feature/exitnodehealth
tempfork/httprec
types/netlogtype
feature/oauthkey
feature/netlog
feature/c2n
util/authretry
feature/portmapper
feature/useproxy
feature/condregister/oauthkey
feature/condregister/netlog
feature/condregister/portmapper
feature/condregister/useproxy
```

**B 级：ipnlocal / controlclient / local 内部解耦**

实测再减 7 包 / 3976 行：

```
client/web
tsweb/compserve
appc
log/sockstatlog
tsweb/vcstime
licenses
health/healthmsg
```

同时 `ipn/ipnlocal` 自身可从 21749 行裁到约 10k 行（见 §5）。

**C 级：需要改造才能删**

- `tka`（4248 行）：被 controlclient/ipn/local 引用。若明确不使用 Tailnet Lock，
  用 `tailnetlock_disabled.go` 空实现 + 删除 controlclient 的 tka 引用。
- `logtail`/`logpolicy`（3304 行）：被 controlclient/ipnlocal 引用。
  改造为注入 logger 后可删。
- `util/syspolicy/*`（约 4k 行）：策略读取，tsnet 场景不用，可删。
- `util/winutil`（3164 行）：Windows 专属，Linux-only 构建可排除。
- `util/osdiag`（783 行）：诊断信息，可删。
- `health`（2057 行）：保留最小接口，删检查项。
- `net/routecheck`、`net/udprelay`、`feature/favorites`、`serviceclientprefs`：可删。

**D 级：不可删**

`ipnlocal`、`wgengine/magicsock`、`control/controlclient`、`net/dns`、
`net/netmon`、`net/netstack`、`net/tstun`、`derp`、`tailcfg`、`types/key`、
`util/eventbus`、gVisor、wireguard-go。

---

## 3. 仓库拓扑（已确认 A）

### 方案 A（推荐）：单仓库 + internal 子包

```
github.com/cxykevin/tslite               ← 根包 tslite，tsnet 风格 API
  internal/
    ipn/ipnlocal/...
    wgengine/magicsock/...
    net/dns/...
    ...                                    ← 209 个包平移到 internal 下
```

- 1 个 GitHub repo、1 个 go.mod、无版本同步问题
- import 变为 `github.com/cxykevin/tslite/internal/net/dns`
- 外部使用者只 import 根包，内部包不暴露

### 方案 B：多模块 monorepo

按顶层目录拆约 30 个 repo（`cxykevin/tslite-net`、`...-types`、`...-util` 等），
`go.work` + `replace` 串联。30+ repo 的 tag/版本/CI 同步成本高，
跨 repo 循环依赖需要反复拆包，已排除。

### 方案 C：一包一 repo

209 个 repo，不现实，仅列出排除。

> 本计划默认按 **A** 执行；若选 B，§4 Phase 1 的映射表改为「顶层目录 → 独立 module」。

---

## 4. 分阶段计划

### Phase 0：仓库与工具（0.5 天）

- 初始化 `github.com/cxykevin/tslite` 仓库与 go.mod（go 1.27）
- 保留 BSD-3-Clause 版权头；新增 `NOTICE` 声明 fork 来源；
  README 注明与 Tailscale 无隶属关系、不使用其商标
- 生成工具：
  - `tools/genmap.go`：从 `go list -deps` 生成 `pkgmap.tsv`
    （`tailscale.com/X` → `github.com/cxykevin/tslite/internal/X`）
  - `tools/fork.sh`：按映射表拷贝包源码并重写 import
  - `tools/refork.sh`：上游更新时重新生成，输出 diff 供人工复核
- 产出：`pkgmap.tsv`、`CUTLOG.md`（记录每步删了什么、闭包变化）

**验收**：工具能在干净目录生成完整源码树。

### Phase 1：机械 fork（1 天）

- 只拷贝编译所需文件：`go list -f '{{.Dir}}|{{.GoFiles}}|{{.CgoFiles}}|{{.EmbedFiles}}'`
- 跨平台构建文件（`*_windows.go`、`*_darwin.go` 等）一并保留，
  用 `GOOS=linux/darwin/windows go build` 验证
- 重写所有 `tailscale.com/...` import
- `go mod tidy` 收敛第三方 require（版本取自上游 go.mod）
- 排除 `_test.go`、`testdata`（embed 需要的保留）、`depaware.txt`

**验收**：`go build ./...` 通过；`go list -deps ./tslite | wc -l` 与上游 572 一致（未裁剪基线）。

### Phase 2：tslite 根包裁剪 + 新特性（2–3 天）

按 §6 的 API 规格改 `tslite.go`：

- 删除清单中所有 API 与对应文件
- AuthURL 改 callback
- Logger 注入（默认 `logger.Logf`，提供 `SetLogger`/`Logf`/`UserLogf`）
- Store 注入 + `Dir` 默认值
- `ListenTLS` + `ListenTLSConfig`
- 删除 `feature/c2n`、`netlog`、`oauthkey`、`portmapper`、`useproxy`、`exitnodehealth` 注册
- 删除 `logtail` 上传、`proxymux`/`socks5`（Loopback 专用）

**验收**：根包编译；`go doc` 无已删 API；HTTP 回环测试通过。

### Phase 3：递归裁剪内部包（3–5 天，按叶子→根顺序）

每步执行：删文件 / 改 import → `go build ./...` → 记录闭包变化到 `CUTLOG.md`。

1. **feature 注册**（A 级）：闭包 209 → 193
2. **ipnlocal 文件级裁剪**（B 级）：见 §5；目标 21.7k → 约 10k 行
3. **controlclient / local 解耦 tka、logtail**
4. **删 client/web + tsweb 可选部分**
5. **删 portmapper / tshttpproxy**
6. **删 syspolicy / osdiag / winutil（Linux-only）**
7. **health 精简**
8. **删 appc / udprelay / favorites / serviceclientprefs**
9. **net/routecheck 删除**

**验收（每步）**：`go build ./...` 通过；`go vet ./...` 无新增问题；
`CUTLOG.md` 记录包数/行数差值。目标终值：185 包左右 / 15.5 万行。

### Phase 4：测试与体积验证（1–2 天）

> 裁前体积基准已完成，见 `BENCH.md`（V0/V1/V2 三版对比）。
> `bench/` 目录保留了可复现的基准模块与 example 程序。

- 单元测试（不依赖 testcontrol）：
  - `Logger`/`Store` 注入与默认值
  - `resolveListenAddr` / `networkForFamily` 纯函数
  - `ListenTLS` 的 `tls.Config` 行为（用自签证书）
  - AuthURL callback 触发（mock 状态变化）
- 集成测试（build tag `integration`，需 `TS_AUTHKEY`）：
  - `Listen` + `http.Server` 本地回环
  - WebSocket upgrade 透传（`httptest` + gorilla 或标准库）
  - `ListenTLS` + 客户端校验
- 体积对比：`go build -trimpath` 产物大小、`go list -deps` 数量
- 产出 `VERIFY.md`

**注意**：上游 `tsnet_test.go` 依赖 `control/testcontrol`、`testenv`，
本次不 fork 这些测试依赖，只保留自写测试。

### Phase 5：文档（0.5 天）

- README：安装、最小示例（HTTP / HTTPS / WebSocket）
- `doc.go`：与 tsnet 的差异、已删功能、限制
- 示例：`examples/http`, `examples/https`, `examples/ws`

---

## 5. ipnlocal 文件裁剪清单

**删除**

```
appconnector.go / appconnector_omit.go     App Connector
c2n.go / c2n_pprof.go                      控制面到节点
drive.go / drive_tomove.go                 Taildrive
peerapi_drive.go / peerapi.go              Taildrop 接收端
serve.go / serve_disabled.go / serve_unix_* Serve/Funnel 配置
web_client.go / web_client_stub.go         Web 客户端
tailnet-lock.go                            Tailnet Lock（改用 disabled 空实现）
logauth.go                                 logtail 认证
hwattest.go                                硬件证明
via.go                                     via 路由
extension_host.go                          扩展宿主
watchdog.go                                看门狗
profiles*.go                               多配置
expiry.go                                  密钥过期提示
routecheck_*.go                            路由检查
fortest.go                                 测试辅助
```

**保留并修改**

```
local.go            核心 LocalBackend 状态机（改动最大）
login.go             AuthKey / AuthURL / WatchIPNBus
netstack.go          netstack 粘合
node_backend.go      后端节点
resolve.go           DNS 解析入口
prefs_metrics.go     prefs 指标
diskcache.go         磁盘缓存
cert.go              证书获取（HTTPS 依赖）
netmapcache/         netmap 缓存
ipnlocaltest/        保留最小测试桩
```

裁剪后需处理的编译断点（预计）：
`serveConfig`、`peerAPI`、`driveSharer`、`webClient`、`c2n`、
`tailnetLock`、`logtail`、`appConnector`、`routecheck` 的引用点。

---

## 6. tslite 公共 API 规格

### Server 字段

保留：

```go
Dir        string            // 默认 os.UserConfigDir()/tslite-<prog>
Store      ipn.StateStore    // 默认 FileStore(Dir/tailscaled.state)
Hostname   string
AuthKey    string
ControlURL string
Ephemeral  bool
AdvertiseTags []string
Port       uint16
Tailnet    tailcfg.StableTailnetID
Tun        tun.Device
SystemDial netx.DialFunc
Logf       logger.Logf       // 默认 logger.Logf
UserLogf   logger.Logf       // 默认 logger.Logf
AuthURL    func(url string)  // 新增：替代 printAuthURLLoop
```

删除：`SSHAuthCallback`、`RunWebClient`。

### 方法

保留：

```go
Start() error
Up(ctx) (*ipnstate.Status, error)
Close() error
Dial(ctx, network, address) (net.Conn, error)
Listen(network, addr) (net.Listener, error)
ListenTLS(network, addr) (net.Listener, error)
ListenTLSConfig(network, addr, *tls.Config) (net.Listener, error)  // 新增
HTTPClient() *http.Client
LocalClient() (*local.Client, error)
TailscaleIPs() (netip.Addr, netip.Addr)
CertDomains() []string
LookupIP(ctx, network, host) ([]netip.Addr, error)
```

删除：

```go
ListenSSH / SSHAuthCallback
ListenFunnel / FunnelOption / FunnelOnly / FunnelTLSConfig
ListenService / ServiceMode / ServiceModeTCP / ServiceModeHTTP / ServiceListener
ListenPacket / udpPacketConn
Loopback
RegisterFallbackTCPHandler / FallbackTCPHandler
CapturePcap
GetRootPath
Sys
TestHooks
```

### 日志（类 gorm）

```go
type Logger interface {
    Printf(format string, args ...any)
}

// 默认 logger.Logf；也可 SetLogger 替换
func (s *Server) SetLogger(l Logger)
```

### AuthURL callback

`start()` 中轮询 `lb.State()` / `WatchIPNBus`，当出现登录 URL 时调用
`AuthURL(url)`；未设置时回退到 `UserLogf("To authenticate, visit: %s")`。
保留 `TSNET_FORCE_LOGIN` 行为。

---

## 7. 风险与合规

| 风险 | 处理 |
|---|---|
| 删文件导致 ipnlocal 大面积编译错误 | 逐文件、逐符号删除，每步编译；先删叶子再删核心 |
| 上游控制协议变更（TS2021） | fork 后定期 `refork.sh` 对比，不能自动合并 |
| Tailscale 商标/版权 | 保留 BSD-3-Clause 头；README 声明非官方 fork；不改名冒用 |
| 跨平台构建 | 保留 `_windows/_darwin` 文件，CI 三平台 build |
| 测试依赖 testcontrol | 不引入，避免把测试专用包拖入 |
| 删 tka 影响登录 | 用 disabled 空实现，先验证无 tailnet lock 的 tailnet 可登录 |
| 体积收益低于预期 | 裁前实测：完整 6.41 MiB → 极限 5.03 MiB（UPX），源码裁剪预计再降 5–10%；如需更小需另立重写项目 |

---

## 8. 里程碑

| 阶段 | 产出 | 预计 |
|---|---|---|
| P0 | 映射表、fork 工具、NOTICE | 0.5d |
| P1 | 可编译的完整 fork（未裁剪） | 1d |
| P2 | tslite 根包 + 新 API + 简单测试 | 2–3d |
| P3 | 递归裁剪（闭包 209→~185） | 3–5d |
| P4 | 测试、体积报告 | 1–2d |
| P5 | README / 示例 | 0.5d |

合计约 8–12 个工作日。

---

## 9. 已确认事项

1. 仓库拓扑：**A（单 repo + internal）**，import 前缀 `github.com/cxykevin/tslite`。
2. 体积目标：接受裁前实测的 5.03 MiB（UPX）作为基线，源码裁剪继续推进；
   若后续需要更小，再单独评估重写控制平面。
3. 示例程序：`examples/http-server`（HTTP/HTTPS/WebSocket 反代）已可编译。
