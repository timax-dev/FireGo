# GitHub Copilot 薄入口

**唯一规范来源是仓库根目录 [AGENTS.md](../AGENTS.md)，开工前必须先完整阅读。**
本文件只做引导，不承载规范正文；与 AGENTS.md 冲突时一律以 AGENTS.md 为准，
规范变更只改 AGENTS.md，不要在本文件复制规则。

## 开工前 3 条最关键的防呆提醒

1. FireGo 是 **C 架构多租户 + 双面分离**框架（全局账号 + 租户成员关系、`tenant_id` 行级隔离），
   **严禁按单用户 RBAC 建表写代码**。
2. 业务研发默认走 **`tenant` 域与 `/tenant`**；平台治理才走 `/platform`，旧 `/admin` 仅供过渡。
3. 开工先跑 `cd server && go run main.go inspect --json`，其 `architecture` 段实时给出账号模型、
   双面拓扑、默认业务域与租户可覆盖配置键。

## 仓库级 Skills（按需加载，以下路径相对本文件）

- `../.agents/skills/firego-new-module/SKILL.md`
- `../.agents/skills/firego-crud-codegen/SKILL.md`
- `../.agents/skills/firego-db-migration/SKILL.md`
- `../.agents/skills/firego-frontend-naive/SKILL.md`
- `../.agents/skills/firego-change-recipes/SKILL.md`

## 验证入口

交付前执行：`bash scripts/verify.sh --fast --json` → `bash scripts/verify.sh --full --json`
