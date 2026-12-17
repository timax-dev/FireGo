---
name: firego-db-migration
description: FireGo PostgreSQL + MySQL 双端幂等迁移与种子同步规范（底座 p<N>、业务 biz_<domain>_<NNN> 分轨、禁改已发布迁移、建表字段与 test-tenant --fresh 验证）
---

# FireGo 双端迁移与建表约定

> 触发场景：新增/修改表结构、编写迁移 SQL、同步 `hotgo-pg.sql` 种子、调整建表字段、登记共享表。
> 全局铁律见仓库根 `AGENTS.md`。

## 1. 铁律

- 迁移目录：`server/storage/data/migrate/`
- 命名：`p<N>_<topic>_pgsql.sql` 与 `p<N>_<topic>_mysql.sql` **必须成对**（`ARCH-07` 强制）
- **严禁修改已发布迁移 `p1`～当前最大编号**；结构变更只能新增 `p<N+1>`
- 双端脚本都必须**幂等**：`IF NOT EXISTS` / `NOT EXISTS` 守卫，可重复执行不报错
- 合并到种子：同步追加到 `server/storage/data/hotgo-pg.sql` 末尾（保持与迁移文件一致）
- 迁移在服务启动时按方言自动执行，已应用记录于 `hg_sys_migration`（文件名 + checksum）

## 1.1 底座与业务项目命名空间分轨

- **底座升级**：只用 `p<N>_<topic>_{pgsql,mysql}.sql`，按 `N` 数值序执行；已发布脚本绝不编辑。
- **业务项目**：业务表使用 `hg_<domain>_*`，迁移使用 `biz_<domain>_<NNN>_<topic>_{pgsql,mysql}.sql`。
  `biz_*` 自动排在全部 `p<N>` 后按文件名执行，独立编号不与底座升级撞车。
- 两类脚本去除 `_pgsql.sql` / `_mysql.sql` 后的基名必须一致且成对，`ARCH-07` 同时守卫。
- 业务迁移仍需幂等并同步追加至 `hotgo-pg.sql` 末尾；不得为了“接入底座”把业务脚本改编号为 `p<N>`。

## 2. 取下一个底座编号

```bash
cd server && go run main.go inspect --json | jq '.migrations'
# 输出 latestNumber / latestFile / nextPrefix / total / files；nextPrefix 以实时 inspect 结果为准
# 当前基线最新为 p30，下一可用前缀为 p31_（不要写死旧示例编号）
```

`latestNumber` 按**数值序**计算（不是字典序，p9 < p17），`nextPrefix` 直接可用于新脚本名；**以 `inspect --json` 的 `nextPrefix` 为准**，不要沿用历史示例编号。

## 3. 幂等写法

PostgreSQL：

```sql
INSERT INTO hg_admin_menu (pid, level, tree, title, name, path, icon, component, type, permissions, sort, status, created_at, updated_at)
SELECT p.id, p.level + 1, p.tree || 'tr_' || p.id || ' ', '标题', 'menu_name', 'path', 'FormOutlined', '/component/index', 2, '', 10, 1, now(), now()
FROM hg_admin_menu p
WHERE p.name = 'System'
  AND NOT EXISTS (SELECT 1 FROM hg_admin_menu x WHERE x.name = 'menu_name');

ALTER TABLE hg_xxx ADD COLUMN IF NOT EXISTS foo VARCHAR(64);
CREATE UNIQUE INDEX IF NOT EXISTS uk_hg_xxx_code ON hg_xxx (code);
```

MySQL 8.x：

```sql
INSERT INTO hg_admin_menu (pid, level, tree, title, name, path, icon, component, type, permissions, sort, status, created_at, updated_at)
SELECT p.id, p.level + 1, CONCAT(p.tree, 'tr_', p.id, ' '), '标题', 'menu_name', 'path', 'FormOutlined', '/component/index', 2, '', 10, 1, now(), now()
FROM hg_admin_menu p
WHERE p.name = 'System'
  AND NOT EXISTS (SELECT 1 FROM (SELECT * FROM hg_admin_menu) x WHERE x.name = 'menu_name');
```

MySQL 在 `INSERT ... SELECT` 的同表 `NOT EXISTS` 必须包一层派生表（`SELECT * FROM t`），否则报 "can't specify target table"。

### 3.1 菜单图标硬约束（`@vicons/antd`，受 `TestMenuIconsConfigured` 门禁检查）

前端动态路由图标库固定加载 `@vicons/antd`（`web/src/router/router-icons.ts`），缺失或写错会退化为默认四方块 `AppstoreOutlined`：

1. **所有 `type IN (1, 2)` 目录与页面菜单必须显式配置 `icon`**（`type=3` 按钮可留空），格式须为 `@vicons/antd` 中真实存在的 `*Outlined` 图标名（可通过 `ls web/node_modules/@vicons/antd/es/ | grep Outlined` 核实，禁止编造不存在的图标名）。
2. **禁止 `icon = ''` 留空**，也**禁止拿 `AppstoreOutlined` 敷衍占位**（会被 `ICON04`/`ICON06` 门禁拦截）。
3. **语义贴合且禁止同级重复**：同一父级下的兄弟菜单图标不得重复，一级根目录之间图标不得重复（`ICON05` 门禁检查）。常用业务语义图标速查：
   - 审批/流程：`AuditOutlined`（审批中心）、`CarryOutOutlined`（工作台/待办）、`NodeIndexOutlined`（流程定义/编排）、`CheckSquareOutlined`（审核）
   - 内容/CMS：`GlobalOutlined`（门户站点）、`FolderOpenOutlined`（栏目/目录）、`FormOutlined`（文章/表单编辑）、`ReadOutlined`（知识库/文档）、`ControlOutlined`（策略/站点配置）
   - 通用管理：`DashboardOutlined`（看板）、`TeamOutlined`（组织/租户）、`FileSearchOutlined`（检索/台账）、`ProfileOutlined`（单据/明细）、`TagsOutlined`（分类/标签）、`BarChartOutlined`（统计报表）、`BellOutlined`（提醒/通知）、`SettingOutlined`（设置）

## 4. 建表字段约定

| 字段 | 类型 | 说明 |
|------|------|------|
| `id` | bigint NOT NULL AUTO_INCREMENT/SERIAL | 主键，必须 |
| `created_at` | datetime | 创建时间，**自动写入，禁止手动赋值** |
| `updated_at` | datetime | 更新时间，**自动维护，禁止手动赋值** |
| `deleted_at` | datetime | 软删除；存在时查询自动 `IS NULL`，删除只更新该字段 |
| `created_by` | bigint | 创建者，自动写入 |
| `updated_by` | bigint | 更新者，自动维护 |
| `deleted_by` | bigint | 删除者，自动写入 |
| `status` | tinyint | 状态，默认用字典 `sys_normal_disable` |
| `sort` | int | 排序；存在时编辑表单自动取最大值+1 |
| `pid` | bigint | 树表上级 ID（树表必须） |
| `level` | int | 树等级（树表必须，自动维护） |
| `tree` | varchar(512) | 关系树（树表必须，自动维护） |
| `tenant_id` | bigint | 租户 ID（多租户业务表必须） |
| `account_id` | bigint | 全局账号 ID（account 域业务表必须） |

### 4.1 类型 → Go 映射（影响生成代码）

- `tinyint/int/smallint` → `int`；`unsigned` → `uint`
- `bigint` → `int64`；`unsigned` → `uint64`
- `varchar/text/char` → `string`
- `datetime/timestamp` → `*gtime.Time`
- `json/jsonb` → `*gjson.Json`
- `decimal/float/double` → `float64`

### 4.2 特殊字段查询

- `string` → `LIKE` 模糊
- `int/uint/int64` → `=` 精确
- `created_by`/`updated_by`/`deleted_by` → 关键词查询（ID/用户名/手机号），调用 `service.AdminMember().GetIdsByKeyword()`

## 5. 多租户与共享表

- 业务表必须含 `tenant_id`（或 `account_id`）；无归属列的表若要在身份请求中访问，必须在 `server/internal/library/hgorm/shared_tables.go` 的 `sharedTables` 显式登记理由，否则 fail-closed 被拦截。
- 角色关联表 `hg_admin_role_menu` / `hg_admin_role_casbin` 与租户功能授权表 `hg_sys_tenant_menu`（带 `tenant_id`）**不得**登记为共享表，必须经租户作用域或平台校验后的专用访问方法读写。
- `hg_admin_menu.permissions` 为 `VARCHAR(512)`，新增菜单/按钮时单条权限串必须 `<= 512` 字符（`T1.07` 门禁检查）。
- 平台级主数据（菜单、租户、套餐、定时任务、黑名单、代码生成、许可证、迁移版本等）已登记；新增平台表需补登记。
- `hg_sys_addons_config` 按 `tenant_id` 隔离（0 平台模板 / T 租户覆盖），读写必须经 `service.SysAddonsConfig()`，禁止裸查裸写。

## 6. 验证门禁

```bash
cd server && go run main.go inspect --json | jq '.migrations'  # 取 nextPrefix
bash scripts/verify.sh --fast --json         # 统一快检（含 arch-doctor 8+1 规则、go build/vet、前端）
bash scripts/verify.sh --full --json         # 完整门禁（含 test-tenant.sh --fresh 独立验证库回归）
bash scripts/test-tenant.sh --fresh          # 底层回归（自动发现测试包 + preflight + JSON 报告）
bash scripts/test-tenant.sh --fresh --keep   # 保留验证库便于排查
```

- `--fresh` 不触碰开发库：新建 `hotgo_ci_verify`、复制 server 树、仅改副本数据库连接
- 写库测试必须只在 verify/test 库执行；禁止连开发库 `firego` 写数据
- 脚本可移植性：`mktemp` 模板必须以 `X` 结尾（macOS BSD 限制）；`sed -i.bak` 兼容 GNU/BSD

## 7. 已发布迁移示例

- 租户主数据：`p1_multi_tenant_{pgsql,mysql}.sql`
- 归属列：`p2_tenant_columns_*`、`p3_tenant_columns_*`
- 软删除/审计：`p6_tenant_soft_delete_*`、`p7_tenant_audit_*`
- 模块中心菜单：`p17_module_center_menu_*`
- AI 代码工作台菜单：`p18_ai_code_menu_*`（页面 `develop_ai_code` + 按钮 `/aiCode/inspect`、`/aiCode/doctor`）
- 租户默认菜单主题与运维抽屉：`p28_tenant_theme_default_*`、`p29_tenant_ops_menu_*`
- 租户功能授权天花板：`p30_tenant_feature_auth_*`（`hg_sys_tenant_menu` + `member_limit`/`auth_initialized` 幂等回填 + 隐藏 `/package` + 新增 `/tenant/auth`）
- 业务插件迁移示例：`biz_approval_001`～`004_*`、`biz_cms_001`～`002_*`

新增迁移后必须执行：`hotgo-pg.sql` 末尾同步 → `bash scripts/verify.sh --fast --json` → `bash scripts/verify.sh --full --json`（底层调用 `test-tenant.sh --fresh` 与 `doctor`）。
