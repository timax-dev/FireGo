# UPG-GF1 可执行 Goal：AI 时代黄金样板定位落地与 GoFrame 运行期/交付底座加固

> Goal ID：`FG-UPG-GF1-2026Q4`
> 状态：`DONE`（Gate GF1-A/B/C 全绿，2026-12-10）
> 制定日期：2026-12-10
> 适用代码：FireGo `v3.1.0+`（含 UPG-M1 + UPG-D1 + UPG-A1 + UPG-IA1 + 安全加固 `5c4b98b`），分支 `main`
> 数据库口径：本 Goal **不新增任何数据库迁移**（`p1`～`p21` 零修改）；PostgreSQL 验收必须通过 `bash scripts/test-tenant.sh --fresh` 独立验证库执行
> 回归基线：`bash scripts/test-tenant.sh --fresh` 断言数 **≥ 877** 且 0 FAIL，`bash scripts/check-arch.sh` 保持 0 ERROR

---

## 0. 一页结论与 AI 时代框架定位

### 0.1 FireGo 在 AI 时代的核心定位（指导本 Goal 及后续一切演进）

在 AI 辅助开发时代，**业务代码生命周期短、重写与合入成本极低，而重型抽象（OSGi 式黑盒插件、`pkg/sdk` 间接层、事件总线、多仓发版）的维护与上下文理解成本极高**。因此 FireGo 明确放弃“重型插件平台”路线，定位为 **「AI 时代黄金样板仓（Golden Template）」**：

1. **薄底座，不做过度抽象**：FireGo 只做每个后台项目都绕不开的 20% 核心底座（多租户三域隔离、RBAC、登录鉴权、配置/字典/日志、安全防线、AI 工具链与稳定交付）。
2. **守结果不守形式（只守 3 条真正致命的结果护栏）**：
   - **护栏 1（数据与迁移命名空间边界）**：代码可随时重写，但线上数据不能乱。底座迁移用 `p<N>_*`、业务项目表用 `hg_<domain>_*`、业务项目迁移用 `biz_<domain>_<NNN>_*`（自动排在全部 `p<N>` 之后执行），**零重型引擎复杂度即可杜绝编号撞车**；
   - **护栏 2（多租户与安全不变量）**：`handler.Model` 隔离、登录前去指纹、日志敏感信息脱敏、生产 CORS 收口、Context 取消传播；
   - **护栏 3（机器可读规范 + 自动化验收门禁）**：`AGENTS.md` + `.agents/skills/firego-*` + `check-arch.sh` + `test-tenant.sh --fresh`——只要规范与门禁在，业务代码随时可被 AI 安全再生。
3. **务实的新项目与升级协作方式**：
   - **开新项目**：从 FireGo 稳定 tag 起新仓，业务自由生长；`addons/<mod>` 定位为「按业务域聚合目录、方便整块删除与按菜单售卖」，不强行追求“跨项目零耦合热插拔”。
   - **引入外部 GitHub 仓库（Absorb & Adapt）**：优先把外部仓库当“可执行需求说明书”，让 AI 吸收核心领域模型与算法，按 FireGo 规范重写为原生干净代码，而非硬塞第三方依赖与重型适配层。
   - **跨项目同步底座升级**：不靠重型 SDK 或机械 0 冲突 `git merge`，而是依靠原子 commit + `docs/framework-upgrade/` 变更说明，由 AI 按目标项目上下文定向合入并跑门禁验真。

### 0.2 本 Goal 任务总览（7 个任务、3 道门禁）

基于上述定位，本 Goal 做完 **FireGo 底座封板前最后一次高价值加固**——修掉 GoFrame 运行期主链路缺陷、补齐「底座 `p<N>` + 业务 `biz_*`」极简迁移排序与规范同步、规范化容器与构建交付：

| 任务 | 一句话目标 | 依赖 | 可独立验证 |
|---|---|---|---|
| GF1-01 | 恢复 HTTP 主链路 Context 取消与超时传播：新增 `simple.SafeGoDetached`（局部 `gctx.NeverDone`），将已审计的全部 9 处 HTTP/Hook 异步协程显式切换，移除全局 `r.SetCtx(r.GetNeverDoneCtx())` + 单测 | 无 | 是 |
| GF1-02 | 清理 `middleware.Ctx` 中 0ms 假 `gtrace` span；按需读取请求体（跳过 GET/HEAD/OPTIONS 与 >64KB 超大包防 OOM）；补齐访问日志 `Authorization`/`Cookie` 敏感头与 `pass`/`secret`/`token`/`privateKey` 字段递归脱敏 + 单测 | GF1-01 | 是 |
| GF1-03 | 生产模式 CORS 白名单收口：`server.cors.allowedOrigins` 可配置，非生产默认放行、生产未配白名单时 fail-closed 不反射任意 `Origin` + `config.example.yaml` 说明 + 单测 | 无 | 是 |
| GF1-04 | 强化 `PreFilter` 中间件：修复非指针入参 `inputType.Elem()` 潜在 panic，并将 `validate.Filter` 判定前移至 `r.Parse` 之前，消除非 Filter 路由的双重反射解析 + 单测 | 无 | 是 |
| GF1-05 | 落地「AI 时代黄金样板」极简数据边界与规范同步：① 修复 `migrate.go` `scan()` 排序（底座 `p<N>` 数值序优先，业务 `biz_*` 排在全部 `p<N>` 之后）+ 单测；② 扩展 `doctor.go` `ARCH-07` 同时校验 `p<N>` 与 `biz_*` 双端成对 + 单测；③ 同步更新 `AGENTS.md`、`.agents/skills/firego-{db-migration,new-module}/SKILL.md` 与 `03-ai-module-integration-guide.md` | 无 | 是 |
| GF1-06 | 交付底座规范化：多阶段官方镜像 `Dockerfile`（淘汰 EOL `loads/alpine:3.8`、严禁打入 `hack/` 与本地 `config.yaml`）、`entrypoint.sh` 改为 `exec` 作为 PID 1 支持优雅停机、统一 `scripts/start.sh` 与 `hack/config.yaml` 资源打包为 `resource/public,resource/template`、脱敏 `hack/config.yaml` 并清理 `Makefile` 过期/危险目标 | 无 | 是 |
| GF1-07 | 全量回归验收（Gate GF1-C：`check-arch.sh` + `test-tenant.sh --fresh` ≥ 877 + `go build` + `pnpm build`）、归档 `evidence/gf1/` 日志并更新本文件 §6 与 `README.md` | GF1-01～GF1-06 | 是 |

**执行铁律**：
1. 一次只推进一个任务，先写测试（TDD）再改实现，每步留证至 `docs/framework-upgrade/evidence/gf1/<YYYY-MM-DD>_<task-id>.log`。
2. **禁止新增任何第三方 Go / npm 依赖**；禁止修改 `p1`～`p21` 已发布迁移、禁止修改 `server/resource/generate/default/**`。
3. **关于 `internal/library/` 授权边界（遵守 `AGENTS.md` §8）**：本 Goal **仅授权以下 2 处最小改动**：
   - `server/internal/library/token/token.go:258`（1 行：`simple.SafeGo` → `simple.SafeGoDetached`，GF1-01）；
   - `server/internal/library/migrate/migrate.go`（`scan()` 排序逻辑修复 + 新增 `migrate_order_test.go`，GF1-05）；
   除此之外严禁修改 `internal/library/` 下任何其他文件。
4. 严禁 `t.Skip` 掩盖失败，严禁直连开发库写数据。

---

## 1. 架构根因与目标设计全景

| 维度 | 当前实现问题 | 改造目标 |
|---|---|---|
| **Context 生命周期** | `middleware/init.go:90` 全局调用 `r.SetCtx(r.GetNeverDoneCtx())`，导致客户端断连/网关超时时慢 SQL、导出与外部请求永不取消，易拖死连接池 | 主请求保持原始 `r.Context()`；`utility/simple` 提供 `SafeGoDetached(ctx, fn, lv...)`（内部 `gctx.NeverDone` 保留 `traceID`/`contexts`/语言），9 处 HTTP/Hook 派生异步协程显式切换 |
| **Tracing & Body & 日志脱敏** | ① `middleware/init.go:64-72` 手建 `middleware.ctx` span 却在 `Next()` 前立刻 `End()`（0ms 假 span）；② `middleware/init.go:78` 无条件整包读 Body 并 `gjson.New`；③ `sys/log.go:200` 落库 `header_data` 未脱敏 `Authorization`/`Cookie`（泄露活跃 JWT），`postData` 仅脱敏含 `password` 的顶层 key | ① 移除 0ms 假 span（保留 GoFrame 原生 Tracing 与 `tenant_trace`）；② 跳过 GET/HEAD/OPTIONS、空体与 >64KB 大包；③ 落库前无副作用复制并脱敏敏感请求头与递归敏感字段 |
| **跨域安全（CORS）** | `middleware/init.go:110` 全局 `CORSDefault()`，生产环境会反射任意外部 `Origin` 并带 Credentials | 抽出 `resolveCORSOptions`：非生产默认放行兼容本地开发；生产读 `server.cors.allowedOrigins`，空白名单 fail-closed 不反射第三方源 |
| **规范路由与 `PreFilter`** | `pre_filter.go:40` 非指针入参调 `inputType.Elem()` 会 panic；所有路由无论是否实现 `validate.Filter` 都被重复 `r.Parse` 两次 | 修复非指针构造；将 `validate.Filter` 判定前移至 `r.Parse` 之前，未实现 `Filter` 的路由由 GoFrame 规范路由单次完成解析校验 |
| **黄金样板迁移边界与 AI 规范** | ① `migrate.go:203` 纯字典序排序（`p10_` 会排在 `p2_` 前，且 `biz_*` 会排在 `p1_` 前），缺乏极简的“底座 `p<N>` vs 业务 `biz_*`”不撞号约定；② `ARCH-07` 只识别 `p<N>`；③ `AGENTS.md`/Skills 仍偏传统严格插件化表述，未写明黄金样板、Absorb & Adapt 与 AI 定向合入升级定位 | ① `migrate.go` `scan()` 改为“底座 `p<N>` 数值序优先 + 业务 `biz_*` 在后按序执行”；② `ARCH-07` 同步检查 `p<N>` 与 `biz_*` 双端成对；③ 精炼更新 `AGENTS.md`（保持 ≤ 260 行）与对应 Skills/接入指南 |
| **容器与构建交付** | ① `Dockerfile` 用 2020 年已 EOL 的 `loads/alpine:3.8` 且把 `hack/` 与本地 `manifest/config/` 打进镜像；② `entrypoint.sh` 用 `&` + `tail -f /dev/null` 吞掉 `SIGTERM`；③ `start.sh` 只打 `resource/public`、`hack/config.yaml` 打整个 `resource`；④ `hack/config.yaml` 含明文密码与 `bufanyun`、`Makefile` 含 `template-single` 与危险 `killmain` | ① 多阶段官方镜像（`golang:1.25-alpine` → `alpine:3.21`），零开发配置泄露；② `entrypoint.sh` 用 `exec ./hotgo "$@"`；③ 两端统一打包 `resource/public,resource/template`；④ `hack/config.yaml` 脱敏、`Makefile` 清理 |

---

## 2. Definition of Done

全部勾选方可标记本 Goal `DONE`：

- [x] **DoD-1**：GF1-01～GF1-07 状态均为 `DONE`，每项均有验收日志归档于 `docs/framework-upgrade/evidence/gf1/<YYYY-MM-DD>_<task-id>.log`（含 §5.2 安全清单勾选）。
- [x] **DoD-2**：`middleware/init.go` 不再存在全局 `r.GetNeverDoneCtx()`；`simple.SafeGoDetached` 及全部 9 处 HTTP/Hook 异步调用点已完成切换，单测验证主请求响应 `context.Canceled` 且 `SafeGoDetached` 脱离取消后保留 `traceID` 与 `contexts`。
- [x] **DoD-3**：`middleware/init.go` 中 0ms 假 `middleware.ctx` span 已移除；`GET`/`HEAD`/`OPTIONS` 与 >64KB 请求体不再被整包解析；`sys/log.go` 对敏感请求头与递归敏感字段完成脱敏且不污染原 `http.Header`，`tenant_trace_test.go` 保持全绿。
- [x] **DoD-4**：CORS 在非生产默认放行，生产空白名单不反射第三方 `Origin`、有白名单时精准放行且不盲放 `*`，单测全覆盖且 `config.example.yaml` 同步补充说明。
- [x] **DoD-5**：`pre_filter.go` 修复非指针 panic 并将 `validate.Filter` 判定前移至 `r.Parse` 之前，单测覆盖非指针、Filter 路由、非 Filter 路由三类场景。
- [x] **DoD-6**：`migrate.go` `scan()` 排序保证 `p1 < p2 < ... < p10 < ... < p21 < biz_*` 并有单测；`doctor.go` `ARCH-07` 同时校验 `p<N>` 与 `biz_*` 双端成对并有单测；`AGENTS.md`（≤ 260 行）、`firego-db-migration/SKILL.md`、`firego-new-module/SKILL.md`、`03-ai-module-integration-guide.md` 均同步写入 AI 时代黄金样板定位与 `biz_*` 约定。
- [x] **DoD-7**：`Dockerfile`、`entrypoint.sh`、`scripts/start.sh`、`server/hack/config.yaml`、`server/Makefile` 按 GF1-06 规范更新；脚本语法检查全绿；无 EOL 镜像、无 `tail -f`、无明文密码/上游仓库/`killmain`/`template-single` 残留。
- [x] **DoD-8**：`bash scripts/check-arch.sh` 0 ERROR；`bash scripts/test-tenant.sh --fresh` 断言数 **≥ 877** 且 0 FAIL；`cd server && go build -o /dev/null .` 与 `cd web && pnpm build` 全绿；`p1`～`p21` 迁移、`server/resource/generate/default/**`、`go.mod`/`go.sum`/`package.json` 零修改；本文件 §6 与 `README.md` 同步更新为 `DONE`。

---

## 3. 执行协议（适配 ZCode `/goal` 无人值守执行）

### 3.1 单任务循环（不得跳步）

```text
1. 完整阅读本任务「前置阅读」列出的全部文件
2. 先编写测试（TDD：先验证未修改前测试失败且失败原因准确）
3. 编写最小清晰实现（严禁顺手扩大改动面）
4. 运行本任务「验收断言」与对应 Gate 门禁命令
5. 逐项核对 §5.2 安全自查清单
6. 将终端输出与检查结论落盘至 docs/framework-upgrade/evidence/gf1/<YYYY-MM-DD>_<task-id>.log
7. 更新本文件 §6 进度表后再进入下一任务
```

### 3.2 门禁点（Gate Checkpoints）

| 门禁 | 触发时机 | 必跑命令 | 通过标准 |
|---|---|---|---|
| **Gate GF1-A** | GF1-01～GF1-05 每完成一项后 | `bash scripts/check-arch.sh` + 对应包 `cd server && go test -v <pkg> -count=1` + `cd server && go build -o /dev/null .` | 0 ERROR、对应单测全部 PASS、编译通过 |
| **Gate GF1-B** | GF1-06 完成后 | `bash -n scripts/start.sh` + `sh -n server/manifest/docker/entrypoint.sh` + `bash scripts/check-arch.sh` + 静态检查 `Dockerfile`/`hack/config.yaml`/`Makefile` | 脚本语法全绿、无明文密码/EOL 镜像/危险命令 |
| **Gate GF1-C** | GF1-07 最终验收 | `bash scripts/check-arch.sh` + `bash scripts/test-tenant.sh --fresh` + `cd server && go build -o /dev/null .` + `cd web && pnpm build` | `check-arch` 0 ERROR、`test-tenant.sh --fresh` PASS ≥ 877 且 FAIL=0、前后端构建全绿 |

---

## 4. 任务卡详规

### GF1-01：恢复 HTTP 主链路 Context 取消传播（根治全局 `GetNeverDoneCtx`）

- **前置阅读**：
  - `server/utility/simple/simple.go`
  - `server/internal/logic/middleware/init.go`
  - `server/internal/logic/hook/access_log.go`
  - `server/internal/logic/hook/last_active.go`
  - `server/internal/logic/admin/order.go`（第 195～210 行）
  - `server/internal/logic/admin/notice.go`（第 135～160 行）
  - `server/internal/logic/sys/cron.go`（第 95～170 行）
  - `server/internal/controller/admin/admin/monitor.go`（第 30～50 行）
  - `server/internal/controller/websocket/send.go`
  - `server/internal/library/token/token.go`（第 245～270 行）
- **实现要求**：
  1. 在 `server/utility/simple/simple.go` 新增 `SafeGoDetached(ctx context.Context, f func(ctx context.Context), lv ...int)`：内部委托 `SafeGo(gctx.NeverDone(ctx), f, lv...)`，脱离父级取消信号但保留 `traceID`/`contexts`/语言；保持 `SafeGo` 原语义不变。
  2. 将以下 **9 处**由 HTTP 请求 / Request Hook 触发的异步协程显式切换为 `simple.SafeGoDetached`：
     - `server/internal/logic/hook/access_log.go:39`
     - `server/internal/logic/hook/last_active.go:84`
     - `server/internal/logic/admin/order.go:201`
     - `server/internal/logic/admin/notice.go:140`
     - `server/internal/logic/sys/cron.go:103, 116, 162`（3 处）
     - `server/internal/controller/admin/admin/monitor.go:41`
     - `server/internal/controller/websocket/send.go:22`
     - `server/internal/library/token/token.go:258`（Goal 显式授权最小 1 行变更）
     - *注*：`server/internal/library/payment/notifycall.go:48` 已显式 `contexts.Detach(ctx)`，保持不动。
  3. 删除 `server/internal/logic/middleware/init.go:90` 的 `r.SetCtx(r.GetNeverDoneCtx())`，留简洁注释说明原因。
  4. 新增单元测试：
     - `server/utility/simple/safego_test.go`：验证父 `ctx` 取消后 `SafeGoDetached` 内 `ctx.Err() == nil` 且 `traceID`/`ctx.Value` 完整保留、panic 仍被捕获；
     - `server/internal/logic/middleware/ctx_cancel_test.go`：验证经过 `sMiddleware.Ctx` 后，`r.Context()` 随父 `context.WithCancel` 取消而返回 `context.Canceled`。
- **禁止项**：
  - 禁止改动 `simple.SafeGo` 原签名或把 `gctx.NeverDone` 塞进 `SafeGo`；
  - 禁止修改 `token/token.go:258` 之外的 `internal/library/` 文件（本卡范围）。
- **验收断言**：
  - `grep -rn "GetNeverDoneCtx" server/internal/logic/middleware/` 输出为空；
  - `cd server && go test -v ./utility/simple/... ./internal/logic/middleware/... -count=1` 全绿；
  - Gate GF1-A 通过。

---

### GF1-02：清理 0ms 假 Tracing Span、按需采集 Body 与访问日志敏感头/字段脱敏

- **前置阅读**：
  - `server/internal/logic/middleware/init.go`
  - `server/internal/logic/middleware/tenant_trace_test.go`
  - `server/internal/logic/sys/log.go`（第 150～250 行）
- **实现要求**：
  1. 删除 `server/internal/logic/middleware/init.go:63-72` 在 `r.Middleware.Next()` 前立刻 `span.End()` 的 `middleware.ctx` 假 span 代码块（保留 `tenant_trace` 与 GoFrame 内置 Tracing）。
  2. 抽出纯函数 `shouldCaptureRequestBody(method, path string, contentLength int64, notRecord map[string]struct{}) bool`（上限 `maxCaptureBodyBytes = 64 * 1024`）：跳过 `GET`/`HEAD`/`OPTIONS`、命中 `NotRecordRequest`、0 字节或 > 64KB 的请求；读取结果若超 64KB 亦不做 `gjson.New` 整包解析（防 chunked 大包 OOM）。
  3. 在 `server/internal/logic/sys/log.go` 抽出两个可单测纯函数：
     - `sanitizeLogHeaders(headers http.Header) *gjson.Json`：无副作用深拷贝后将 `Authorization`、`Proxy-Authorization`、`Cookie`、`Set-Cookie`、`X-Token`、`X-Api-Key`（大小写不敏感）替换为 `[]string{"******"}`；
     - `sanitizeLogPostData(postData *gjson.Json) *gjson.Json`：空对象返回 `consts.NilJsonToString`；否则递归遍历 map/slice，对 key 含（大小写不敏感）`password`/`passwd`/`pass`/`secret`/`token`/`privatekey`/`private_key` 的字段替换为 `"******"`。
  4. 新增单元测试：`server/internal/logic/middleware/ctx_body_test.go` 与 `server/internal/logic/sys/log_sanitize_test.go`。
- **禁止项**：
  - 禁止原地修改 `request.Header`；
  - 禁止破坏 `tenant_trace_test.go`。
- **验收断言**：
  - `cd server && go test -v ./internal/logic/middleware/... ./internal/logic/sys/ -run "TestTenantTrace|TestShouldCaptureRequestBody|TestSanitizeLog" -count=1` 全绿；
  - Gate GF1-A 通过。

---

### GF1-03：生产模式 CORS 白名单收口

- **前置阅读**：
  - `server/internal/logic/middleware/init.go`（第 108～113 行）
  - `server/manifest/config/config.example.yaml`（`server:` 段）
- **实现要求**：
  1. 在 `server/internal/logic/middleware/cors.go` 实现纯函数 `resolveCORSOptions(isProduct bool, allowedOrigins []string, requestOrigin string) (opts ghttp.CORSOptions, allow bool)`：
     - 非生产模式（`!isProduct`）：未配置 `allowedOrigins` 时返回默认放行（兼容本地 `8001 -> 8000`）；配置了则按白名单匹配；
     - 生产模式（`isProduct`）：fail-closed！未配置 `allowedOrigins` 返回 `allow = false`（不输出反射头）；配置了则精确比对（去首尾空格与末尾 `/`，拒绝把 `*` 当通配反射带 Credentials），命中才返回 `allow = true` 并设置 `AllowOrigin = requestOrigin`。
  2. 更新 `middleware/init.go` 的 `CORS` 中间件读取 `server.cors.allowedOrigins`，仅在 `allow == true` 时调用 `r.Response.CORS(opts)`。
  3. 在 `server/manifest/config/config.example.yaml` 的 `server:` 段补充 `cors.allowedOrigins: []` 示例与注释。
  4. 新增单元测试 `server/internal/logic/middleware/cors_test.go` 覆盖全部组合场景。
- **禁止项**：
  - 禁止修改本地私有 `server/manifest/config/config.yaml`。
- **验收断言**：
  - `cd server && go test -v ./internal/logic/middleware/ -run TestCORS -count=1` 全绿；
  - Gate GF1-A 通过。

---

### GF1-04：修复 `PreFilter` 非指针 Panic 并消除非 `Filter` 路由双重反射

- **前置阅读**：
  - `server/internal/logic/middleware/pre_filter.go`
  - `server/utility/validate/`（确认 `validate.Filter` 定义）
- **实现要求**：
  1. 抽出 `newRequestInput(inputType reflect.Type) reflect.Value`：指针类型返回 `reflect.New(inputType.Elem())`，非指针类型返回 `reflect.New(inputType).Elem()`（修复原第 40 行 panic）。
  2. 将 `validate.Filter` 接口检查提前到 `r.Parse(...)` 之前：未实现 `validate.Filter` 的路由直接 `r.Middleware.Next()`，交由 GoFrame 规范路由单次完成绑定与校验；实现了 `validate.Filter` 的路由保持原有 `r.Parse` → `validate.PreFilter` → `r.SetParamMap` 流程不变。
  3. 新增单元测试 `server/internal/logic/middleware/pre_filter_test.go` 覆盖非指针类型、非 Filter 路由跳过、Filter 路由正常执行。
- **禁止项**：
  - 禁止破坏现有 `sysin.*Inp.Filter(ctx)` 行为。
- **验收断言**：
  - `cd server && go test -v ./internal/logic/middleware/ -run "TestNewRequestInput|TestPreFilter" -count=1` 全绿；
  - Gate GF1-A 通过。

---

### GF1-05：落地「AI 时代黄金样板」极简数据边界与规范同步

- **前置阅读**：
  - `server/internal/library/migrate/migrate.go`（第 178～206 行）
  - `server/utility/aikit/doctor.go`（第 642～713 行）
  - `server/utility/aikit/doctor_test.go`
  - `AGENTS.md`
  - `.agents/skills/firego-db-migration/SKILL.md`
  - `.agents/skills/firego-new-module/SKILL.md`
  - `docs/framework-upgrade/03-ai-module-integration-guide.md`
- **实现要求**：
  1. **修复 `migrate.go` `scan()` 排序（本 Goal 显式授权最小改动）**：
     - 在 `server/internal/library/migrate/migrate.go` 抽出纯函数 `compareMigrationName(a, b string) bool`：
       - 若两者均为底座编号脚本（匹配 `^p([0-9]+)_`）：按数值序升序（彻底修复 `p10_` 排在 `p2_` 前的字典序隐患），同编号按文件名升序；
       - 底座 `p<N>_*` 脚本**始终排在**非 `p<N>` 业务脚本（如 `biz_<domain>_<NNN>_*`）之前；
       - 两个非 `p<N>` 业务脚本之间按文件名升序（`biz_crm_001_... < biz_crm_002_...`）。
     - 新增纯单元测试 `server/internal/library/migrate/migrate_order_test.go` 验证 `p1 < p2 < p9 < p10 < p21 < biz_crm_001 < biz_crm_002 < biz_kb_001`。
  2. **扩展 `ARCH-07` 双端成对校验**：
     - 在 `server/utility/aikit/doctor.go` 扩展 `checkMigrationPair`：除继续按编号校验 `p<N>_*_{pgsql,mysql}.sql` 成对外，也对 `biz_<domain>_<NNN>_*_{pgsql,mysql}.sql`（去除末尾 `_pgsql.sql`/`_mysql.sql` 后的基名）校验 PostgreSQL 与 MySQL 必须成对存在；
     - 在 `server/utility/aikit/doctor_test.go` 补充 `biz_*` 成对通过与单端缺失报错的单测。
  3. **同步 AI 时代黄金样板规范（文档与 Skills 对齐，零臃肿）**：
     - `AGENTS.md`：保持精炼（总行数 **≤ 260 行**），在 §0 与 §5/§8 明确写入 FireGo 的「AI 时代黄金样板仓（薄底座 + 3 条结果护栏）」定位、业务表前缀 `hg_<domain>_*` + 业务迁移 `biz_<domain>_<NNN>_*` 约定、以及外部仓库「AI 吸收重写（Absorb & Adapt）」原则；
     - `.agents/skills/firego-db-migration/SKILL.md`：新增「底座 `p<N>` 与业务项目 `biz_<domain>_<NNN>` 命名空间分轨约定」小节（说明 `biz_*` 自动排在所有 `p<N>` 后执行且受 `ARCH-07` 守卫，不与底座升级撞号）；
     - `.agents/skills/firego-new-module/SKILL.md` 与 `docs/framework-upgrade/03-ai-module-integration-guide.md`：更新「集成外部 GitHub 仓库」策略——明确推荐 **Absorb & Adapt（把外部仓库当可执行说明书，由 AI 按 FireGo 规范重写为原生干净代码，避免引入冗余依赖与重型适配层）**，以及跨项目底座升级采用「原子 commit + AI 定向合入 + 门禁验真」。
- **禁止项**：
  - 禁止修改 `p1`～`p21` 任何已发布迁移文件，也禁止新建示例 `.sql` 留在 `storage/data/migrate/`；
  - 禁止让 `AGENTS.md` 膨胀超过 260 行（保持高信噪比宪法定位）；
  - 禁止引入任何重型插件 SDK / 事件总线 / 多仓配置。
- **验收断言**：
  - `cd server && go test -v ./internal/library/migrate/ -run TestCompareMigrationName -count=1` PASS；
  - `cd server && go test -v ./utility/aikit/... -count=1` PASS；
  - `wc -l AGENTS.md` ≤ 260；
  - Gate GF1-A 通过。

---

### GF1-06：容器化与构建交付底座规范化（Dockerfile / entrypoint / 资源打包 / hack & Makefile）

- **前置阅读**：
  - `server/manifest/docker/Dockerfile`
  - `server/manifest/docker/entrypoint.sh`
  - `scripts/start.sh`
  - `server/hack/config.yaml`
  - `server/Makefile`
  - `server/go.mod`
- **实现要求**：
  1. **重写 `server/manifest/docker/Dockerfile`（多阶段官方镜像）**：
     - `FROM golang:1.25-alpine AS builder`：先拷贝 `go.mod`/`go.sum` 缓存依赖，再编译 `CGO_ENABLED=0 GOOS=linux go build -trimpath -ldflags="-s -w" -o /out/hotgo .`；
     - `FROM alpine:3.21`：安装 `ca-certificates tzdata`，`ENV TZ=Asia/Shanghai`，**仅拷贝** `/out/hotgo`、`manifest/docker/entrypoint.sh`、`manifest/config/config.example.yaml`（参考样例）；
     - **严禁 `ADD hack`**，**严禁打入本地 `manifest/config/config.yaml`**（通过注释说明运行时挂载 `-v /path/to/config.yaml:/app/manifest/config/config.yaml:ro`）；
     - `EXPOSE 8000`，`ENTRYPOINT ["/app/entrypoint.sh"]`。
  2. **修复 `server/manifest/docker/entrypoint.sh`**：
     - 改用 `#!/bin/sh` + `set -eu`（兼容原生 Alpine）；
     - 删除 `./hotgo &` 与 `tail -f /dev/null`，改为 `exec ./hotgo "$@"`，保证 `SIGTERM` 直达 Go 进程并触发优雅停机。
  3. **统一资源打包口径**：
     - `server/hack/config.yaml` 第 27 行 `packSrc` 改为 `"resource/public,resource/template"`（排除开发期 `resource/generate`）；
     - `scripts/start.sh` 第 182 行同步改为打包 `resource/public,resource/template`，确保单二进制独立运行时前端静态资源与 `/home`、错误页模板齐全。
  4. **清理 `server/hack/config.yaml` 与 `server/Makefile`**：
     - `server/hack/config.yaml`：替换第 42 行明文密码为占位符（`pgsql:user:CHANGE_ME@tcp(127.0.0.1:5432)/firego`），移除 `ccr.ccs.tencentyun.com/bufanyun` 改为占位示例；**保持 `gfcli.run.ignorePatterns` 原样不动**（勿破坏 UPG-D1）；
     - `server/Makefile`：移除危险 `killmain` 目标与失效 `make start`（调用不存在的 `make port`），修正 `template-single` 占位为 `firego`。
- **禁止项**：
  - 禁止改动 `scripts/start.sh` 原有 CLI 参数与 macOS/Linux 兼容性；
  - 禁止把本机重新生成的 `internal/packed/packed.go` 巨量二进制 diff 带入本 Goal 改动。
- **验收断言**：
  - `bash -n scripts/start.sh && sh -n server/manifest/docker/entrypoint.sh` 返回 0；
  - `grep -n "loads/alpine\|tail -f /dev/null\|ADD hack" server/manifest/docker/Dockerfile server/manifest/docker/entrypoint.sh` 返回空；
  - `grep -n "hg123456\|bufanyun" server/hack/config.yaml` 返回空；
  - `grep -n "killmain\|template-single" server/Makefile` 返回空；
  - Gate GF1-B 通过。

---

### GF1-07：全量回归门禁验收（Gate GF1-C）、证据归档与文档同步

- **前置阅读**：
  - `scripts/test-tenant.sh`
  - `docs/framework-upgrade/README.md`
  - 本文件 §2 DoD 与 §6 进度表
- **实现要求**：
  1. 核查 `scripts/test-tenant.sh` 的 `PKGS` 数组，确认本 Goal 涉及的全部测试包（`./utility/simple/`、`./internal/logic/middleware/`、`./internal/logic/sys/`、`./internal/library/migrate/`、`./utility/aikit/...`、`./internal/cmd/` 等）均已纳入回归。
  2. 运行 **Gate GF1-C** 全部命令并留证：
     - `bash scripts/check-arch.sh`（0 ERROR）
     - `bash scripts/test-tenant.sh --fresh`（断言数 **≥ 877**，0 FAIL）
     - `cd server && go build -o /dev/null .`
     - `cd web && pnpm build`
     - `git diff --check`（0 空白错误）
  3. 核查 `git status`：确认 `p1`～`p21` 迁移、`server/resource/generate/default/**`、`go.mod`/`go.sum`/`web/package.json` 零修改；`internal/library/` 下仅含本 Goal 授权的 2 处文件变更。
  4. 归档 `docs/framework-upgrade/evidence/gf1/<YYYY-MM-DD>_GF1-07.log`，更新本文件头部状态、§2 DoD 勾选、§6 进度表与 `docs/framework-upgrade/README.md` 为 `DONE`。
- **验收断言**：
  - DoD-1～DoD-8 全部满足，Gate GF1-C 全绿。

---

## 5. 测试规范与安全自查清单

### 5.1 测试纪律（强制）

1. **禁止 `t.Skip` 掩盖环境或断言失败**；GF1-01～GF1-05 新增单测必须为不依赖外网与数据库的纯单元测试，DB 集成回归统一交由 `bash scripts/test-tenant.sh --fresh`。
2. **禁止直连开发库写数据**：严禁手工对本地开发库 `firego` 执行写 SQL。
3. **断言真实有效**：每个修复必须覆盖「触发条件 → 防护/正确行为 → 不误伤正常路径」三段断言。

### 5.2 每任务必勾安全自查清单（写入每份 evidence 日志末尾）

- [x] 未新增任何第三方 Go / npm 依赖（`go.mod`/`go.sum`/`package.json` 零变更）
- [x] 未修改任何已发布迁移文件（`p1`～`p21` 零变更）与代码生成模板（`server/resource/generate/default/**` 零变更）
- [x] `internal/library/` 改动严格限定在本 Goal 授权的 2 处范围（`token/token.go:258` 与 `migrate/migrate.go`）
- [x] 未修改本地私有 `server/manifest/config/config.yaml`，仓库中无新增明文密码/密钥
- [x] 对应任务 TDD 单测与 Gate 门禁命令全部真实执行并 PASS，无 `t.Skip`
- [x] `bash scripts/check-arch.sh` 返回 0 ERROR

---

## 6. 执行进度表

| 任务 | 状态 | 完成日期 | 关键验证结果 | Evidence 日志 |
|---|---|---|---|---|
| GF1-01 | `DONE` | 2026-12-10 | SafeGoDetached/取消/panic 单测与 Gate GF1-A PASS；fresh 全量 PASS=882、FAIL=0；0 ERROR | [2026-12-10_GF1-01.log](evidence/gf1/2026-12-10_GF1-01.log) |
| GF1-02 | `DONE` | 2026-12-10 | Body 限长采集/递归脱敏/无假 span 与完整 middleware/sys 包测试 PASS；Gate GF1-A 0 ERROR | [2026-12-10_GF1-02.log](evidence/gf1/2026-12-10_GF1-02.log) |
| GF1-03 | `DONE` | 2026-12-10 | CORS 开发/生产/白名单/通配拒绝 12 场景 PASS；完整 middleware 包与 Gate GF1-A 全绿 | [2026-12-10_GF1-03.log](evidence/gf1/2026-12-10_GF1-03.log) |
| GF1-04 | `DONE` | 2026-12-10 | 非指针构造、Filter 预处理、非 Filter 单次校验测试 PASS；完整 middleware 包与 Gate GF1-A 全绿 | [2026-12-10_GF1-04.log](evidence/gf1/2026-12-10_GF1-04.log) |
| GF1-05 | `DONE` | 2026-12-10 | 数值排序与 biz_* 双端成对单测 PASS；aikit 全绿；AGENTS.md=235 行；Gate GF1-A 0 ERROR；fresh PASS=882、FAIL=0 | [2026-12-10_GF1-05.log](evidence/gf1/2026-12-10_GF1-05.log) |
| GF1-06 | `DONE` | 2026-12-10 | 官方多阶段镜像、exec PID1、资源打包/脱敏/Makefile 静态检查全绿；Gate GF1-B PASS、0 ERROR | [2026-12-10_GF1-06.log](evidence/gf1/2026-12-10_GF1-06.log) |
| GF1-07 | `DONE` | 2026-12-10 | Gate GF1-C 全绿：0 ERROR、fresh PASS=882/FAIL=0、Go/pnpm build 与 git diff --check PASS | [2026-12-10_GF1-07.log](evidence/gf1/2026-12-10_GF1-07.log) |

---

## 7. 明确非目标（Out of Scope，禁止在本 Goal 内顺手扩展）

本着 **AI 时代“薄底座、不过度抽象”** 的原则，以下事项**明确不做**，避免无意义的复杂度：
1. **不做重型插件平台化改造**（不抽 `pkg/sdk`、不建事件总线、不拆独立多仓/私有 npm 或 Go 源、不做复杂的插件热插拔引擎）。
2. **不推倒重构 API/Controller 目录为 `api/<module>/v1` + `gf gen ctrl`**（FireGo 已有 `aikit` + P8 三域代码生成体系，保持统一）。
3. **不批量重写 `logic/` 中既有 317 处 `gerror.New` 或 157 处 `g.DB()`**（新业务按规范演进，避免高风险大面积无收益重构）。
4. **不在本 Goal 中替换 `contrib/trace/jaeger/v2` 为 `otlphttp` 或裁剪 `hggen` 内嵌 CLI 依赖**（保持本 Goal `go.mod` 零依赖变更）。
5. **不修改任何数据库表结构、迁移脚本或前端页面业务功能**。
