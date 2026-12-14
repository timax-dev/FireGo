# FireGo 推荐 AI 协作工作流程：规划师 + ZCode Goal 执行器

> 本文总结 FireGo 从 `UPG-M1` 到 `UPG-A2`（含双面分离、E2E 零报错清零、代码生成适配、租户子功能收口）实战沉淀下来的**双角色 AI 研发闭环**。目标不是追求“一次写完”，而是**一次规划清楚、执行可验证、复核不靠信任、收尾干净可回滚**。

---

## 1. 核心角色分工（双 AI 制衡）

| 角色 | 职责 | 禁止做的事 |
|---|---|---|
| **人（决策者）** | 定业务目标、做架构取舍（如删演示模块、双面分离）、授权高风险改动（如改模板/基础库）、批准发版与推送 | 不手写繁琐回归用例、不逐行翻大段 boilerplate |
| **规划 / 复核 AI（架构师 + QA）** | ① 先只读盘点现状与真 Bug；② 编写可执行 Goal 文档（任务卡 + TDD 用例 + 门禁 + 红线）；③ 执行结束后做**零信任独立复核**（看 `git diff`、重跑构建/单测/体检）；④ 补细节、拆分 commit、打 tag、推送 | 不在未确认前直接改代码；不盲信执行器的自报“全绿” |
| **执行 AI（如 ZCode `/goal`）** | 严格按 Goal 文档逐卡执行：先写失败测试（RED）→ 最小化实现（GREEN）→ 每卡留存本地证据日志 → 跑通全部硬门禁 | **禁止 `git commit` / `git push`**；禁止顺手改无关文件、禁止新增第三方依赖、禁止用 `t.Skip` 掩盖未测项 |

---

## 2. 标准 6 步工作流

```mermaid
flowchart LR
    A["1. 需求对齐与只读盘点"] --> B["2. 输出可执行 Goal 文档"]
    B --> C["3. ZCode /goal 严格执行"]
    C --> D["4. 零信任独立复核"]
    D -->|"发现问题"| C
    D -->|"复核通过"| E["5. 细节收尾与拆分 Commit"]
    E --> F["6. 推送 / 封板 Tag"]
```

### 第 1 步：需求对齐与只读盘点（不改代码）
- 把问题讲透再动手：先让规划 AI 查清真实边界（表归属域、路由平面、权限守卫、历史遗留代码与旧文档冲突）。
- 明确「只做最小闭环」，遇到会破坏用户先前决定或扩大影响面的点（例如是否修改生成模板、`internal/library/`、迁移文件），提前列为**显式授权项**。

### 第 2 步：编写可执行 Goal 文档
在 `docs/framework-upgrade/<NN>-<topic>-goal-executable.md` 生成 Goal，并登记到 [README.md](README.md)。一份好 Goal 必须具备 **5 个要素**：

1. **元信息与基线**：`Goal ID`、前置 commit、当前门禁基线（如 `check-arch.sh` 8/8、`test-tenant.sh --fresh` 断言数只增不减）。
2. **显式红线与授权边界**：明确禁止 `git commit/push`、禁加依赖、禁改已发布迁移 `p1..pN`；若有例外（如允许改某个模板文件），必须在第 0 节白纸黑字授权。
3. **拆解任务卡（`<PREFIX>-01` ～ `0N`）**：每张卡写清「改动范围、实现要求、TDD 必测用例、证据路径」。
4. **可量化硬门禁**（全部退出码 0，禁止 `SKIP`）：
   - `bash scripts/check-arch.sh`（8/8 PASS，0 ERROR）
   - `bash scripts/test-tenant.sh --fresh`（断言数 ≥ 基线，FAIL=0，SKIP=0）
   - 前端相关单测 + `cd web && pnpm build`
   - `cd server && go build -o /dev/null .` + `git diff --check`
5. **Definition of Done（完成判据）**：用可勾选清单收口，避免模糊的“已优化/已基本完成”。

### 第 3 步：给执行器极简 `/goal` 提示词
提示词越短越稳，细节全部放在 Goal 文档里，避免对话上下文漂移：

```text
严格按 docs/framework-upgrade/<NN>-<topic>-goal-executable.md（Goal ID: <ID>）执行 <PREFIX>-01 到 <PREFIX>-0N。
先读 AGENTS.md 与该 Goal 文档，遵循 TDD（先写失败测试再实现），不新增依赖，不改已发布迁移。
每张任务卡证据落盘到 docs/framework-upgrade/evidence/<id>/<YYYY-MM-DD>_<TASK-ID>.log 且零 SKIP。
全部门禁全绿并清理临时文件后结束；不要执行 git commit 或 git push。
```

> 说明：`docs/**/evidence/` 已在 `.gitignore` 中忽略——**本地保留完整审计日志，不上传 GitHub**。

### 第 4 步：零信任独立复核（最关键的一步）
执行器报“完成”后，让规划 AI 按下面 **6 项必查清单**独立验真：

1. **边界检查**：`git status --porcelain -uall` + `git diff --check`——确认没偷改 `go.mod`/`package.json`、没改历史迁移、没残留临时文件、没擅自 commit/push。
2. **需求对齐检查**：逐条核对是否违背用户先前的决策（实战案例：曾及时拦下被重新加回生产链的演示模块 `hgexample`）。
3. **关键 Diff 人工级审查**：不看汇总日志，直接看核心逻辑与安全守卫（实战案例：曾抓出 `hashNavigation.ts` 无 `?` 路径拼接 bug 和 `post/submit.ts` 校验提示被吞 bug）。
4. **证据审计**：检查 `evidence/<id>/*.log` 是否齐全、有无未勾选 `- [ ]`、有无 `t.Skip` / `--- SKIP`。
5. **独立复跑构建与测试**：亲自跑 `check-arch.sh`、前端单测、`pnpm build`、`go build` 和（有后端/DB 改动时的）`test-tenant.sh --fresh`。
6. **问题分级汇报**：区分「必须修复的 Bug / 需求偏差」「可顺手打磨的小细节」「已验证通过的基线」。

### 第 5 步：细节收尾与按职责拆分 Commit
- 复核通过后，先修复发现的小问题并补单测、还原无关脏文件（如过期的 `packed.go`）。
- 按职责拆成干净的原子提交（代码与测试一组、文档与 Goal 索引一组、发版打包单独 `release:` 提交）。

### 第 6 步：推送与封板 Tag
- 日常迭代：仅推送 `main`。
- 阶段里程碑（如 `v3.2.0`、`v3.3.0`）：同步更新 `server/internal/consts/version.go`、`web/package.json`、`README.md`、`docs/guide-zh-CN/start-update-log.md` → 重建前端与 `server/internal/packed/packed.go` → 全量门禁复跑 → 打附注 tag 并推送。

---

## 3. 实战证明的 5 条避坑经验

1. **执行器永远不碰 `git commit / push`**：把“干活”和“入库”物理拆开，复核阶段发现问题可以直接微调，不需要频繁 revert 或 rewrite 历史。
2. **TDD + 禁 `t.Skip` 铁律**：一旦允许 `t.Skip`，测试就会在缺环境变量或没连对库时“假绿”；明确要求失败就 `t.Fatal`，才能逼出真问题。
3. **迁移文件防碎片化 & 双端成对**：未提交前尽量合并临时修补；已执行的本地迁移不要强行改写，以免触发 `hg_sys_migration` checksum 不一致。
4. **证据留本地、仓库保持轻量**：Goal 执行日志和截图统一放 `docs/**/evidence/`（已 `.gitignore`），只把精炼的 `.md` 设计与 Goal 文档提交到 GitHub。
5. **每次大改后同步 `AGENTS.md` 与 `inspect --json`**：避免框架已经升级到双面分离/C 架构，而下一个新 AI 还被旧文档或旧示例带偏。

---

## 4. 一句话判断什么时候该用这套流程

- **直接小改即可**：改 1～2 个文件、无表结构/权限/路由边界变化的零碎调整。
- **强烈建议走完整 Goal 流程**：涉及多租户隔离、双面路由、权限收口、代码生成器、批量页面重构、或需要跨越前后端与数据库迁移的中大型任务。
