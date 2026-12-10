# mmwx-oss

`mmwx-oss` 是闭源 MMWX v0.6.3 后端与管理控制台的 clean-room Go 开源重建项目，以单二进制交付（内嵌原生 JS 前端与 SQLite 迁移脚本），无 CGO、无 Node 构建链。

## 项目简介与兼容边界

- **clean-room 开源重建**：全部 Go 服务端、数据库迁移脚本与 Web 控制台代码均全新编写，与闭源原版的源码、前端静态资源、品牌资产无关联。
- **数据表面与协议兼容**：对齐 MMWX v0.6.3 的数据库表/列/索引/触发器结构、RPC op-code（674 个）、`securechan v2` 加密传输协议及配置接口（`MMWX_DATABASE_*` 与 `database.json`）。
- **明确边界**：不复制闭源实现与品牌标识，不包含商业许可链（`license` / entitlement）及任何授权校验逻辑。

## 快速开始

### 1. 构建

项目采用纯 Go 依赖（无需 CGO、无需 npm/Node 构建）：

```bash
GOFLAGS=-buildvcs=false go build ./...
```

如需构建单个主控可执行文件（推荐生产/分发使用 `-ldflags="-s -w"`，体积由约 21 MiB 缩减至约 14.5 MiB，降幅 30.9%；Go 运行时 panic 堆栈仍保留完整包名、文件名与行号，仅移除 DWARF 调试信息与 OS 符号表；如需 `dlv` 调试去掉 `-ldflags` 即可）：

```bash
GOFLAGS=-buildvcs=false go build -ldflags="-s -w" -o mmwx-oss ./cmd/mmwx-oss
```

仓库同时提供离线数据导入工具 `./cmd/mmwx-oss-import`（支持将兼容 SQLite 库安全迁移至目标数据目录并过滤敏感凭据表）。

### 2. 运行

```bash
./mmwx-oss --data-dir ./data --listen 127.0.0.1:12889
```

- 首次启动会自动在 `<data-dir>` 初始化 `mmwx.db` 并按序执行全部内嵌迁移脚本。
- 在浏览器打开 `http://127.0.0.1:12889`：
  - 空库状态自动进入初始化向导（`#/setup`），创建首位管理员账号；
  - 已初始化状态进入登录页（`#/login`），登录后即可使用管理控制台与个人面板。
- 如需以被控端本地控制面启动，可设置 `MMWX_MODE=child`（默认监听 `127.0.0.1:23889`，支持通过 `MMWX_CHILD_API_TOKEN`、`MMWX_MASTER_URL` 与 `MMWX_CONNECTION_MODE=websocket` 配置鉴权及回连主控）。

### 3. 启用 HTTPS

浏览器访问非 `localhost` 地址必须走 HTTPS，否则 WebCrypto（`crypto.subtle`）不可用，控制台无法完成 `securechan v2` 加密通道握手与加解密。

可使用 `openssl` 生成自签证书（或替换为正式 TLS 证书）：

```bash
openssl req -x509 -newkey rsa:2048 -nodes -days 3650 -subj "/CN=mmwx-oss.local" -keyout key.pem -out cert.pem
```

携带 `--tls-cert` 与 `--tls-key` 启动服务端（两者须同时提供，也可改用环境变量 `MMWX_TLS_CERT` 与 `MMWX_TLS_KEY`）：

```bash
./mmwx-oss --data-dir ./data --listen 0.0.0.0:12980 --tls-cert ./cert.pem --tls-key ./key.pem
```

- 启用后日志会输出 `mmwx-oss listening on https://...`，服务仅监听 HTTPS（最低 TLS 1.2）。
- 证书或私钥文件缺失、无法解析或仅提供其中一项时，服务会直接报错退出，不会静默回退到 HTTP。
- 缺省不传证书参数时保持纯 HTTP，行为与之前完全一致。

## 发布与分发

- **发布包内容**：开源源码分发包仅包含可独立构建的源码与元文件，即 `cmd/`、`internal/`、`migrations/`、`web/` 目录及根目录的 `go.mod`、`go.sum`、`README.md`、`LICENSE`、`.gitignore`。
- **本地环境排除**：`data/`（本地运行与测试数据库）与 `docs/`（内部阶段记录及本地环境信息）属于本地环境内容，已通过 `.gitignore` 排除，不包含在开源源码发布包中。
- **部署安全提示**：公网部署请启用 TLS 或置于反向代理后，本软件已验证的部署形态是内网（Tailscale）+ 服务端 TLS。

## 架构总览

| 模块 | 实现 | 说明 |
|---|---|---|
| 单二进制与静态嵌入 | `cmd/mmwx-oss`、`web/embed.go`、`internal/httpapi/web.go` | `go:embed index.html all:assets` 直接提供前端 SPA，零外部构建依赖 |
| 安全传输通道 | `internal/securechan`、`web/assets/js/mmclient.js`、`web/assets/js/rpc-recovery.js` | `securechan v2`：双 X25519 ECDH + HKDF-SHA256（88B 派生）+ AES-256-GCM 信封 + 1024 位防重放滑窗 + Ed25519 `runtime_proof`；运行时支持后端重启后握手失败自动清缓存重握手并单次重放 |
| RPC 注册与业务域 | `internal/rpc`、`internal/httpapi`、`internal/ops` | 674/674 全量 op-code 注册；`/api/v3` 管理员作用域与 `/api/v3u` 用户/公开作用域，带内 `MM-Authorization` 凭据鉴权 |
| 存储引擎 | `internal/storage`、`migrations/` | 纯 Go SQLite（`modernc.org/sqlite`，无 CGO），连接级强制开启 `WAL`、`busy_timeout=5000`、`foreign_keys=ON` |
| 控制面与调度 | `internal/agentws`、`internal/childmode`、`internal/scheduler` | `/api/remote/ws` RFC 6455 WebSocket（27 种控制帧、60s 认证限流、300s 清理、租约协商）；child 模式 33 条路由 + WS 客户端；后台调度器 72/74 项任务（跳过 2 项商业许可链任务） |

## 前端控制台

前端位于 `web/`，采用零框架 vanilla JS ES Modules + Hash 路由实现，无 npm、无网络字体、无构建步骤：

- **22 条 Hash 路由与角色守卫**（`web/assets/js/router.js`）：
  - 认证域（2）：`#/setup`、`#/login`
  - 管理域（17）：`#/admin/dashboard`、`#/admin/nodes`、`#/admin/forward`、`#/admin/xray`、`#/admin/certs`、`#/admin/users`、`#/admin/packages`、`#/admin/subscriptions`、`#/admin/templates`、`#/admin/traffic`、`#/admin/operations`、`#/admin/federation`、`#/admin/security`、`#/admin/agents`、`#/admin/master`、`#/admin/system-ext`、`#/admin/settings`
  - 用户域（3）：`#/user`（四 Tab：概览与流量/我的节点/我的订阅/模板与脚本）、`#/user/forward`、`#/profile`
- **视觉与交互**：
  - 侧边栏 6 组 21 入口，全套内联 SVG 图标（`web/assets/js/icons.js`，无硬编码 emoji）；
  - 浅色 / 暗色双主题（`web/assets/css/theme.css`，`localStorage` 持久化）；
  - 响应式断点：`<900px` 自动切换移动抽屉导航，切回桌面视口时自动清理 `sidebar-open` 状态；`<600px` 表格横向滚动。
- **op 覆盖情况与 39 个诚实桩**：
  - 后端 674 个 op 全部实现并注册可用；
  - 前端 UI 覆盖 ≈668/674（含双端一致的桩会计口径），登录前公开配置/品牌/域名检查 op 已在认证页接入；
  - 其余 **39 个**已定性为诚实桩（honest stub：14 个具上下文/字段推断线索、25 个纯 `unknown`，分布在 `system_settings_longtail.go` 35 个、`nodes_extra.go` 3 个、`certificates.go` 1 个），遵循「无充分语义证据不虚构业务」原则，后端已补齐最小安全/入参校验，前端明确不接 UI 入口并在对应页面头注释中留档。

## 数据兼容性与配置

### 数据库迁移（148 张表）

内嵌迁移位于 `migrations/`，通过 `schema_migrations` 表保证幂等执行：

- `0001_init.sql`：整合静态 118 表 ∪ 动态 133 表的全量 **148 张业务表**、**132 条索引**与 **1 个触发器**（`mmwx_nodes_archive_delete`），并按外键依赖拓扑排序；
- `0002_alter.sql`：56 条历史 `ALTER TABLE` 增量列对账后的幂等占位/校验迁移；
- `0003_share_limits_columns.sql`：为 `share_limits` 补齐 9 列、为 `share_package_assignments` 补齐 2 列。

### 配置方式与优先级

配置加载逻辑见 `internal/config/config.go`：

1. **命令行参数**（优先级最高）：`--data-dir`（默认 `./data`）、`--listen`（默认 `127.0.0.1:12889`）、`--tls-cert` 与 `--tls-key`（可选，须同时提供以启用内建 HTTPS）。
2. **环境变量**：
   - 运行模式、监听与 TLS：`MMWX_DATA_DIR`、`MMWX_LISTEN_ADDR`、`MMWX_TLS_CERT`、`MMWX_TLS_KEY`、`MMWX_MODE`（`master` / `child`）。
   - 数据库配置（`MMWX_DATABASE_*`，优先级高于 `database.json`）：
     `MMWX_DATABASE_DRIVER`（`sqlite` / `postgres`）、`MMWX_DATABASE_PATH`、`MMWX_DATABASE_HOST`、`MMWX_DATABASE_PORT`、`MMWX_DATABASE_NAME` / `MMWX_DATABASE_DATABASE`、`MMWX_DATABASE_USERNAME` / `MMWX_DATABASE_USER`、`MMWX_DATABASE_PASSWORD`、`MMWX_DATABASE_SSL_MODE`、`MMWX_DATABASE_MAX_OPEN_CONNS`、`MMWX_DATABASE_MAX_IDLE_CONNS`。
3. **配置文件**：`<data_dir>/database.json`（与原版字段契约一致；当前默认使用 SQLite，PostgreSQL 驱动路由为占位接口）。

## 测试与验证

### Go 后端测试（12 个测试包）

```bash
go vet ./...
go test ./... -count=1
```

涵盖 `cmd/mmwx-oss-import`、`internal/{agentws,auth,childmode,config,httpapi,ops,rpc,scheduler,securechan,storage,subscription}` 共 12 个含测试包（`cmd/mmwx-oss`、`migrations`、`web` 为入口/内嵌资源包，无测试文件）。

### 前端单元测试（63 项）

无需安装任何 npm 包，直接使用 Node 内置测试运行器：

```bash
node --test web/test/
```

覆盖协议层加密对拍（`protocol.test.mjs`，与 `node:crypto` 双向互验）、认证/管理/用户各域纯函数测试（`f2`–`f5`、`g1`–`g4`）以及运行时握手恢复与串行队列测试（`f6.test.mjs`）。

### 真实后端 E2E 测试

需先启动本地后端，再指定 `MMWX_BASE_URL` 运行 `web/test/e2e.mjs`（8 步真实加密 RPC 往返）：

```bash
./mmwx-oss --data-dir /tmp/mmwx-e2e --listen 127.0.0.1:12889
MMWX_BASE_URL=http://127.0.0.1:12889 node web/test/e2e.mjs
```

> 各阶段实现与回归记录详见 `docs/PHASE-0.md` 至 `docs/PHASE-5.md`。

## 已知边界

- **39 个诚实桩 op**：因缺乏完整业务语义证据，保留为诚实桩且不接入前端 UI；其中涉及节点 ID 与域名/删除参数的桩已具备最小归属与格式校验。
- **流量审计/台账分页**：后端 SQL 沿用原生 `LIMIT 200/500`，无服务端分页参数，由前端按 Tab 独立切片分页。
- **外部联动与占位能力**：
  - ACME 证书自动申请/续期与 `/api/child/traffic-audit*` 明确返回 `501 Not Implemented`；
  - 后台调度器中 16 项探测任务默认使用 `noopProber`（可注入真实实现），28 项长尾任务为 no-op 占位，2 项商业许可链任务已跳过；
  - `internal/childmode/wsclient.go` 的 `rpc_call` 当前仅接入 `system_info` 往返，`guard.go` 为验签骨架；
  - PostgreSQL 驱动与方言迁移当前为占位实现，生产/本地运行使用 SQLite。

## License

MIT（详见 [LICENSE](./LICENSE)）
