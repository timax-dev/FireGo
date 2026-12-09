# UPG-D1 可执行 Goal：本地双热更新开发流与跨平台脚本升级

> Goal ID：`FG-UPG-D1-2026Q4`
> 状态：`DONE`（2026-12-10 已完成 D1-01～D1-05、Gate D1-A～C 与 evidence 归档）
> 制定日期：2026-12-10
> 适用平台：macOS（Apple Silicon / Intel）与 Linux 双平台兼容
> 适用代码：FireGo `v3.1.0`，GoFrame `v2.10.6` / `v2.10.7`，Vue 3 + Vite 6，分支 `main`
> 目标定位：把日常开发流从「手动重编静态二进制 + 重打 `packed.go`」升级为 **「后端自动热编译（8000）+ 前端 Vite HMR（8001）」** 的优雅双热更新体验，同时保留单二进制发布流（`scripts/start.sh`）并修复其 macOS 兼容性。

---

## 0. 一页结论

当前本地开发存在 3 个痛点：
1. 开发时直接跑静态编译二进制（`server/.temp/firego-dev`），修改 Go 代码与迁移 SQL 后不会自动重编译重启；
2. 浏览器访问 `http://127.0.0.1:8000/admin/` 读取的是打进二进制的 `packed.go`，每次改前端都要 `pnpm build` → 拷贝静态资源 → 重新生成 `packed.go` → 重编 Go；
3. `scripts/start.sh` 使用了 Linux 专用的 `ss`、`grep -oP`、`ps --no-headers`、`setsid`，在 macOS 上 `--status`/`--stop`/后台启动均会报错或失效。

本 Goal 分 **5 个任务、3 道门禁** 一次性解决：

| 任务 | 一句话目标 | 依赖 | 可独立验证 |
|---|---|---|---|
| D1-01 | 修复 `scripts/start.sh` 的 macOS / Linux 双平台兼容（端口检测、`ps` 输出、后台守护） | 无 | 是 |
| D1-02 | 补齐 `web/.env.development` 全链路开发代理（`/admin`、`/upload`、`/socket`、`/api`、`/home`、`/addons`） | 无 | 是 |
| D1-03 | 配置 GoFrame `gf run` 热编译参数（排除 `.temp`/`logs`/`packed.go` 防死循环重编），验证与项目兼容 | 无 | 是 |
| D1-04 | 新增跨平台一键双热更新脚本 `scripts/dev.sh`（后端 `gf run` 自动编译 @8000 + 前端 Vite HMR @8001 + 进程优雅回收 + `--check`/`--stop`/`--status`） | D1-01, D1-02, D1-03 | 是 |
| D1-05 | 同步 `README.md` 与 `docs/framework-upgrade/README.md` 开发指南，跑完真实双热更新冒烟与全量构建门禁并归档 evidence | D1-01～D1-04 | 是 |

**执行铁律：按任务卡顺序逐项推进；不修改任何业务逻辑代码与数据库迁移；不得破坏现有 `scripts/test-tenant.sh --fresh` 回归基线（断言数 ≥ 842）；所有脚本改动必须经 `bash -n` 与真实 macOS 命令实测通过。**

---

## 1. Goal Statement

建立清晰分工的两套本地运行入口：

1. **日常开发态（`bash scripts/dev.sh`）**：
   - 后端监听 `8000`：优先使用 GoFrame 官方 `gf run main.go` 自动监听 `.go` / `.sql` / 配置变动并自动重编重启（重启时自动执行未应用迁移如 `p16`/`p17`）；
   - 前端监听 `8001`：运行 `pnpm dev`（Vite HMR 毫秒级热更新），自动将 `/admin`、`/upload`、`/socket`、`/api`、`/home`、`/addons` 代理到 `http://127.0.0.1:8000`；
   - 开发者/AI 改完代码无需手动打包 `packed.go`，浏览器直接访问 **`http://127.0.0.1:8001`** 即刻看到最新效果；
   - `Ctrl+C` 或 `--stop` 时干净终止两个子进程，不留孤儿进程占用端口。
2. **联调打包/发布态（`bash scripts/start.sh`）**：
   - 在 macOS 与 Linux 上均能稳定执行 `--status`、`--stop`、全量构建（前端构建 → 同步 `resource/public/admin` → 重打 `packed.go` → 编译 Go）与后台/前台启动，不再出现 `grep: invalid option -- P` 或 `setsid: command not found`。

---

## 2. Definition of Done

全部勾选方可标记本 Goal `DONE`：

- [x] **DoD-1**：D1-01～D1-05 状态均为 `DONE`，每项均有对应的 evidence 日志存于 `docs/framework-upgrade/evidence/d1/`。
- [x] **DoD-2**：`bash -n scripts/start.sh scripts/dev.sh` 语法检查全绿；在 macOS 上实测 `bash scripts/start.sh --status` 与 `bash scripts/dev.sh --check` 零报错（无 `grep -P` / `ss` / `setsid` / `ps --no-headers` 报错）。
- [x] **DoD-3**：`web/.env.development` 代理覆盖 `/admin`、`/upload`、`/socket`、`/api`、`/home`、`/addons`，且 `cd web && pnpm build` 零报错通过。
- [x] **DoD-4**：`scripts/dev.sh` 实测可完成环境自检、启动前端 8001 与后端 8000（若本机已安装 `gf` 则走热编译，否则支持清晰引导或 `--install-gf` 安装后实测自动重编），且 `--stop` / `SIGTERM` 可干净释放端口。
- [x] **DoD-5**：`cd server && go build -o /dev/null .` 通过，且未触碰任何业务代码、表结构或已发布迁移（`p1`～`p17` 零改动）。
- [x] **DoD-6**：`README.md` 与 `docs/framework-upgrade/README.md` 已同步更新，清晰说明「开发用 `scripts/dev.sh`（8001）、打包发布用 `scripts/start.sh`（8000）」。

---

## 3. 执行协议（适配 ZCode `/goal` 无人值守执行）

### 3.1 单任务循环（不得跳步）

```text
1. 完整阅读本任务「前置阅读」列出的所有文件
2. 先编写/准备验证断言（或基线复现脚本，确认修复前的问题现象）
3. 实施最小清晰改动
4. 运行该任务的验收命令并记录真实输出
5. 核对 §5 安全与边界自查清单
6. 将输出写入 docs/framework-upgrade/evidence/d1/<YYYY-MM-DD>_<task-id>.log
7. 更新本文件 §6 进度表后进入下一任务
```

### 3.2 门禁点（Gate Checkpoints）

| 门禁 | 触发时机 | 必跑命令 |
|---|---|---|
| **Gate D1-A** | D1-01 完成 | `bash -n scripts/start.sh && bash scripts/start.sh --status`（零 warning/error 输出） |
| **Gate D1-B** | D1-03 完成 | `cd web && pnpm build` + `cd server && go build -o /dev/null .` |
| **Gate D1-C** | D1-05 完成 | `bash -n scripts/start.sh scripts/dev.sh` + `bash scripts/dev.sh --check` + `cd web && pnpm build` + `cd server && go build -o /dev/null .` + 端到端启动/探活/停止冒烟 |

### 3.3 停止条件（触发即停并上报）

- 需要修改 Go 业务代码、ORM 隔离层、或任何已发布迁移文件（`p1`～`p17`）；
- 需要强行修改开发数据库 `firego` 中的业务数据；
- 停止本机端口进程时发现 8000/8001 被未知的非 FireGo 进程占用（脚本必须提示 PID 与进程名，不得盲杀无关进程）；
- 无法在不影响线上配置的前提下验证 `gf run` 或 Vite 代理。

---

## 4. 任务卡（D1-01 ～ D1-05）

---

### D1-01 修复 `scripts/start.sh` 的 macOS / Linux 双平台兼容

**目标**：消除 `scripts/start.sh` 对 Linux 专用命令（`ss`、`grep -oP`、`ps --no-headers`、`setsid`）的硬依赖，让它在 macOS 和 Linux 上行为完全一致。

**前置阅读**：
- `scripts/start.sh`（全文，重点第 59-112 行与第 178-193 行）

**具体改动**：
1. **跨平台 `port_pids()`**：
   - 优先使用 `lsof -nP -tiTCP:"$PORT" -sTCP:LISTEN 2>/dev/null | sort -u`（macOS 原生自带，Linux 常见）；
   - 当 `lsof` 不存在时，回退 `ss -ltnp` 并用 POSIX `sed` / `awk` 提取 `pid=NNN`（**严禁使用 `grep -oP`**）。
2. **跨平台 `status` 进程详情输出**：
   - 替换 `ps -o pid,etime,cmd -p $PIDS --no-headers`（macOS BSD `ps` 不支持 `cmd` 与 `--no-headers`）为逐 PID 调用 `ps -p "$pid" -o pid=,etime=,command=`（macOS 与 GNU `ps` 双端原生兼容，且自动无表头）。
3. **跨平台后台常驻启动**：
   - 若 `command -v setsid >/dev/null 2>&1`，继续用 `setsid "$BIN" > "$LOG" 2>&1 < /dev/null &`；
   - 否则（macOS 默认无 `setsid`），使用 `nohup "$BIN" > "$LOG" 2>&1 < /dev/null &` 并 `disown 2>/dev/null || true`。
4. **增强 `--status` / `--stop` 识别精度**：
   - 启动/停止日志明确打印进程命令路径，同时兼容旧二进制名（`hotgo-dev` 与 `firego-dev`）提示，避免误导。

**验收断言**：
- `bash -n scripts/start.sh` 返回 0；
- 在 macOS 上执行 `bash scripts/start.sh --status`：stderr **完全为空**（无 `grep: invalid option -- P`、无 `ps: illegal option`），stdout 准确报告 8000 端口当前运行状态（空闲或带真实 PID 与命令行）；
- 静态检查：`grep -nE "grep -[a-zA-Z]*P|--no-headers" scripts/start.sh` 返回空。

**证据**：`docs/framework-upgrade/evidence/d1/<date>_D1-01.log`

**回滚**：`git checkout -- scripts/start.sh`。

---

### D1-02 补齐前端 Vite 开发代理配置（全前缀透传）

**目标**：让 `http://127.0.0.1:8001`（Vite 开发服务器）能够无死角代理所有 GoFrame 后端入口（后台 API、文件上传、WebSocket、前台 API、静态模块资源），开发期彻底摆脱 `packed.go`。

**前置阅读**：
- `web/.env`（确认 `VITE_PORT=8001`）
- `web/.env.development`（当前 `VITE_PROXY` 配置）
- `web/build/vite/proxy.ts`（`createProxy` 已配置 `ws: true`）
- `web/vite.config.ts`
- `server/manifest/config/config.example.yaml`（核对各应用路由前缀：`/admin`、`/api`、`/home`、`/socket`）

**具体改动**：
1. 更新 `web/.env.development` 中的 `VITE_PROXY`（注意保持单行合法 JSON 数组，不要换行）：
   ```env
   VITE_PROXY=[["/admin","http://127.0.0.1:8000/admin"],["/upload","http://127.0.0.1:8000/upload"],["/socket","http://127.0.0.1:8000/socket"],["/api","http://127.0.0.1:8000/api"],["/home","http://127.0.0.1:8000/home"],["/addons","http://127.0.0.1:8000/addons"]]
   ```
   > 说明：将 `localhost` 统一为 `127.0.0.1` 可避免 macOS 上 Node 18+/Vite 优先解析 IPv6 `::1` 而 Go 监听 IPv4 导致的间歇性 `ECONNREFUSED`。
2. 校验 `web/build/vite/proxy.ts`：`ws: true` 与路径重写对 `/admin`、`/socket`、`/upload` 行为正确（例如 `/admin/site/config` → `http://127.0.0.1:8000/admin/site/config`，`/socket?authorization=...` → `http://127.0.0.1:8000/socket?authorization=...`）。如有 rewrite 边界问题（如精确匹配 `/socket` 无尾斜杠），做最小兼容修复。

**验收断言**：
- 使用 Node 校验 `JSON.parse` 可正确解析 `web/.env.development` 中的 `VITE_PROXY` 且包含 6 个前缀；
- `cd web && pnpm build` 零报错通过。

**证据**：`docs/framework-upgrade/evidence/d1/<date>_D1-02.log`

**回滚**：还原 `web/.env.development`（及如有修改的 `web/build/vite/proxy.ts`）。

---

### D1-03 配置 GoFrame `gf run` 热编译规范

**目标**：让 GoFrame 官方热编译（`gf run main.go`）只监听源码与配置，不因日志/临时产物/静态资源变动触发死循环重编。

**前置阅读**：
- `server/hack/config.yaml`（`gfcli` 配置段）
- `server/main.go`
- `server/.gitignore`（或根 `.gitignore`，确认临时产物不被纳入 git）

**具体改动**：
1. 核对 `gf run` 参数规范（与 GoFrame v2 CLI 官方选项对齐）：
   - 监听文件后缀：`.go,.yaml,.sql`（代码、配置或新增迁移 SQL 变动即自动重编重启）；
   - 明确排除目录/文件：`.temp`、`temp`、`logs`、`resource/public`、`internal/packed`、`storage/log`（防止写入运行日志或前端打包触发反复重启）；
   - 在 `server/hack/config.yaml` 的 `gfcli` 下按 GoFrame CLI 规范补充注释或配置说明（如 `gfcli.run` 若受版本支持则配置；若需以 CLI 参数形式保证跨 `gf` 小版本稳定，则在 `scripts/dev.sh` 中统一封装并写明原因）。
2. 检查根 `.gitignore`：确认 `server/.temp/`、`web/vite-dev.log`（或 `web/*.log`）已被忽略，避免开发日志污染 `git status`。

**验收断言**：
- `cd server && go build -o /dev/null .` 通过；
- 若本机已安装或通过 `go install` 安装了 `gf`，在 `server/` 下实测 `gf -v` 与热编译参数合法（无未知 flag 报错）；
- `git status` 检查临时文件忽略规则生效。

**证据**：`docs/framework-upgrade/evidence/d1/<date>_D1-03.log`

**回滚**：还原 `server/hack/config.yaml` 与 `.gitignore`。

---

### D1-04 新增跨平台一键双热更新脚本 `scripts/dev.sh`

**目标**：提供开发者与 AI 共用的优雅本地开发单入口 `bash scripts/dev.sh`，一条命令同时跑起“后端自动热编译（8000）+ 前端 Vite HMR（8001）”。

**前置阅读**：
- `scripts/start.sh`（已修复的跨平台端口工具函数风格）
- `web/package.json`（确认 `pnpm dev` 脚本）
- `server/manifest/config/config.example.yaml`（确认默认端口 8000）

**具体改动**：
新增可执行脚本 `scripts/dev.sh`（`chmod +x`），需支持以下清晰契约：

1. **命令行参数**：
   - `bash scripts/dev.sh`：默认前台双开（后端热编译 @`8000` + 前端 Vite HMR @`8001`），输出带 `[backend]` / `[web]` 清晰前缀，`Ctrl+C` / `SIGTERM` 时通过 `trap` 优雅回收两个子进程组（绝不留僵尸进程）；
   - `bash scripts/dev.sh --backend-only`：仅启动后端热编译（8000）；
   - `bash scripts/dev.sh --web-only`：仅启动前端 Vite HMR（8001）；
   - `bash scripts/dev.sh --status`：同时显示 8000（后端）与 8001（前端）端口占用状态、PID、命令行及开发入口 URL；
   - `bash scripts/dev.sh --stop`：安全停止占用 8000 / 8001 的 **本项目进程**（先校验命令行路径包含项目特征如 `FireGo`/`hotgo`/`firego`/`vite`/`main.go`，对非本项目进程拒绝强杀并打印警告）；
   - `bash scripts/dev.sh --check`：只做环境自检不启动服务——检查 `go`、`pnpm`、`web/node_modules`、`server/manifest/config/config.yaml`、`gf` CLI（或 `air`）、8000/8001 端口状态，给出逐项 `[OK]` / `[WARN]` / `[MISSING]` 报告与精确修复命令；
   - `bash scripts/dev.sh --install-gf`：一键安装 GoFrame 官方 CLI（`go install github.com/gogf/gf/cmd/gf/v2@latest`）并校验 `$(go env GOPATH)/bin/gf` 可用。
2. **后端热编译引擎自动发现（零踩坑）**：
   - 自动把 `$(go env GOPATH)/bin` 拼入脚本内 `PATH`（防止用户装了 `gf` 但 shell 没配 `GOPATH/bin` 导致找不到）；
   - 优先级 1：`gf` 可用 → 运行 `gf run main.go`（带上安全监听/排除参数，且设置 `-args` 若有需要）；
   - 优先级 2：`air` 可用 → 运行 `air`；
   - 优先级 3：两者均未安装 → 清晰打印警告（提示 `bash scripts/dev.sh --install-gf` 开启自动热编译），并支持 `--no-watch` 回退 `go run .`（不静默假装在热编译）。
3. **启动横幅清晰明了**：
   启动后明确打印：
   - **开发访问入口（推荐）**：`http://127.0.0.1:8001/`（Vite 热更新，自动代理全部后端接口）
   - **后端 API / Swagger 地址**：`http://127.0.0.1:8000/`（Go 自动热编译，修改 `.go`/`.sql` 自动重启）
   - **说明**：开发模式不依赖 `packed.go`，发版打包才需执行 `bash scripts/start.sh`。

**验收断言**：
- `bash -n scripts/dev.sh` 返回 0；
- `bash scripts/dev.sh --help`、`bash scripts/dev.sh --check`、`bash scripts/dev.sh --status` 全部在 macOS 下零报错执行并输出清晰中文报告；
- 实测进程保护：对非本项目进程不会误杀（通过 dry/单测校验匹配函数）；
- 实测端口冲突检查：若 8000 已被旧 `firego-dev` 占用，提示清晰命令（`bash scripts/dev.sh --stop`）而不是直接崩溃报一堆堆栈。

**证据**：`docs/framework-upgrade/evidence/d1/<date>_D1-04.log`

**回滚**：删除 `scripts/dev.sh`。

---

### D1-05 文档同步与端到端冒烟验收

**目标**：让文档与实际开发流完全一致，并完成一次真实的开发态冒烟验证（不破坏用户现有数据与回归基线）。

**前置阅读**：
- `README.md`（本地启动章节）
- `docs/framework-upgrade/README.md`

**具体改动**：
1. 更新 `README.md` 的「本地启动」小节：明确区分两条工作流：
   - **日常开发（双热更新，推荐）**：`bash scripts/dev.sh`（访问 `http://127.0.0.1:8001/`，前端 HMR + 后端 `gf run` 自动重编重启，免打 `packed.go`）；首次可跑 `bash scripts/dev.sh --install-gf` 安装 GoFrame CLI；
   - **单二进制打包 / 生产验收**：`bash scripts/start.sh`（构建前端 + 生成 `packed.go` + 编译单进程，访问 `http://127.0.0.1:8000/`）。
2. 更新 `docs/framework-upgrade/README.md`：将 `UPG-D1` 标记为 `DONE`。
3. 执行 **Gate D1-C** 验收：
   - `bash -n scripts/start.sh scripts/dev.sh`
   - `bash scripts/dev.sh --check`
   - `bash scripts/start.sh --status`
   - `cd web && pnpm build`
   - `cd server && go build -o /dev/null .`
   - **端到端冒烟验证**（使用临时空闲端口如 `VITE_PORT=18001` 或在不破坏用户环境的前提下验证 Vite 启动代理与 `gf` / `go run` 正常起停、回收后端口归零）。
4. 核对 `git diff --name-only`：确认仅涉及脚本、开发代理配置、`hack/config.yaml`、`.gitignore` 与文档，零业务代码与迁移改动。

**证据**：`docs/framework-upgrade/evidence/d1/<date>_D1-05.log`

---

## 5. 安全与边界自查清单（强制，写入每份 evidence）

- [ ] 未改动任何 Go 业务代码、ORM 多租户隔离代码或已发布迁移（`p1`～`p17`）
- [ ] 未修改开发库 `firego` 数据，未执行非测试库 DDL
- [ ] `scripts/start.sh` 与 `scripts/dev.sh` 均通过 `bash -n`，且无 `grep -P`、`ps --no-headers` 等 Linux-only 硬依赖
- [ ] `scripts/dev.sh --stop` 具备进程归属校验，不盲杀非本项目进程
- [ ] `gf run` 排除了日志/临时/打包目录，不会引发无限重编循环
- [ ] `web/.env.development` 仅影响开发模式，不影响 `pnpm build` 生产产物
- [ ] `cd server && go build -o /dev/null .` 与 `cd web && pnpm build` 全绿

---

## 6. 进度跟踪

> 执行时逐项更新；标 `DONE` 必须附带 evidence 路径。

| 任务 | 状态 | 验收断言与门禁 | 安全清单 | 证据 |
|---|---|---|---|---|
| D1-01 | DONE | Gate D1-A 通过；macOS 实测 `nohup` 后台启动、状态与停止均通过 | 已检 | `evidence/d1/2026-12-10_D1-01.log` |
| D1-02 | DONE | 6 前缀 JSON/`createProxy` 断言通过；`pnpm build` 通过 | 已检 | `evidence/d1/2026-12-10_D1-02.log` |
| D1-03 | DONE | Gate D1-B 通过；gf v2.10.7 参数、启动/停止与忽略规则实测通过 | 已检 | `evidence/d1/2026-12-10_D1-03.log` |
| D1-04 | DONE | 语法/自检/单双端启停/SIGTERM/端口冲突/真实外部进程保护均通过 | 已检 | `evidence/d1/2026-12-10_D1-04.log` |
| D1-05 | DONE | Gate D1-C、六前缀真实代理、.go/.yaml/.sql 重编、Vite HMR、SIGTERM 回收均通过 | 已检 | `evidence/d1/2026-12-10_D1-05.log` |

---

## 7. 执行入口（供 ZCode `/goal` 直接启动）

请按 **D1-01 → D1-02 → D1-03 → D1-04 → D1-05** 顺序一次性连续执行：
- 每个任务遵循 §3.1 单任务循环并落盘 evidence 至 `docs/framework-upgrade/evidence/d1/`；
- 每个门禁点（Gate D1-A ～ Gate D1-C）必须真实运行并通过；
- 若触发 §3.3 停止条件，立即停止并按「任务 ID / 现象 / 复现命令 / 影响范围 / 建议选项 / 证据路径」格式上报，不得私自降级目标。
