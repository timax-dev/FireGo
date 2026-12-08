# 套餐档案（A 层）+ 功能授权（A+ 层）

> 范围：**套餐档案 + 租户选套餐 + 功能范围（菜单授权）**。
> 不含计费、账单、支付、权益结算、发票（属 Goal 计划 §2.2 明确排除项）。

## 1. 为什么只做 A 层

"套餐"可拆为三层，成本差异极大：

| 层 | 内容 | 状态 |
|---|---|---|
| **A 套餐档案** | 套餐表 + 增删改查；租户开通/编辑时下拉选择；选套餐自动带出到期时间 | **已实现** |
| **A+ 功能范围** | 套餐 → 菜单集合；开通租户时作为默认授权套用 | **已实现**（v1.0.0） |
| B 资源配额 | 按套餐限制成员数/存储/租户数，并在各业务点校验 | 未实现（`member_limit` 字段已预留，仅展示） |
| C 计费结算 | 账单、支付、续费、发票、权益结算 | 不做（需支付网关与财务对账，风险最高） |

## 2. 数据模型

表 `hg_sys_package`（平台级主数据，无 `tenant_id`，已登记共享表白名单）：

| 字段 | 说明 |
|---|---|
| `id` | 套餐ID |
| `name` | 套餐名称 |
| `code` | 套餐编码，**未软删行内唯一** |
| `price` | 月价（仅档案展示，不参与计费） |
| `duration_days` | 默认开通天数；`0` 表示不限期 |
| `member_limit` | 成员数上限；`0` 表示不限（当前仅展示，不校验） |
| `sort` / `status` / `remark` | 排序 / 状态(1启用2停用) / 备注 |
| `createdBy` / `updatedBy` / `createdAt` / `updatedAt` / `deletedAt` | 标准审计与软删 |

租户通过 `hg_sys_tenant.package_id` 关联套餐。

### 功能授权表 `hg_sys_package_menu`

| 字段 | 说明 |
|---|---|
| `id` | 主键 |
| `package_id` | 套餐ID（`hg_sys_package.id`） |
| `menu_id` | 菜单ID（`hg_admin_menu.id`） |
| `created_at` | 创建时间 |

唯一索引 `(package_id, menu_id)`，同一套餐内菜单不重复。

**平台专属菜单不得写入套餐**：`/tenant/*`、`/cron/*`、`/menu/*`、`/addons/*`、
`/genCodes/*`、`/blacklist/*`、`/serveLicense/*`、`/package/*`（清单见
`consts.PlatformOnlyPermissionPrefixes`）。保存时直接报错并指名菜单，而不是静默过滤——
否则管理员会以为已授权，实际开通时被剔除。

## 3. 接口

| 接口 | 方法 | 说明 |
|---|---|---|
| `/package/list` | GET | 分页列表（支持名称/编码/状态/创建时间筛选） |
| `/package/view` | GET | 详情 |
| `/package/edit` | POST | 新增/编辑（id>0 为编辑）；编码唯一 |
| `/package/delete` | POST | 删除（软删）；**被租户引用时拒绝** |
| `/package/status` | POST | 启用/停用 |
| `/package/export` | GET | 导出 |
| `/package/maxSort` | GET | 最大排序 |
| `/package/option` | GET | 下拉选项（**仅启用**套餐，供租户开通/编辑） |
| `/package/menuIds` | GET | 读取套餐已授权的菜单集合 |
| `/package/updateMenuIds` | POST | 保存套餐功能授权（**全量覆盖**，空数组=清空） |

## 4. 与租户的联动

- 租户**开通**（`/tenant/open`）：`packageId>0` 时校验套餐存在且启用；若未显式指定 `expireAt`，按套餐 `duration_days` 自动计算到期时间（`0` 则不限期）。
- 租户**编辑**：套餐改为下拉选择；列表「套餐」列显示套餐名称（由后端冗余填充 `packageName`）。
- 删除套餐：若仍有租户 `package_id` 指向它，接口拒绝并提示先更换套餐。
- 套餐**功能范围**：开通租户时的菜单来源优先级为
  **显式 `menuIds` > `templateRoleId`（模板角色）> 所选套餐的授权 > 不授权（最小权限）**。
  套餐授权位于模板角色之后：显式选择永远优先，套餐只作「有默认值可省事」的兜底。
  四种情况都不会隐式放开全量菜单。

## 5. 迁移

| 脚本 | 内容 |
|---|---|
| `p12_package_{pgsql,mysql}.sql` | 建表 + 唯一索引 + 3 个内置示例套餐（体验版/标准版/企业版） |
| `p13_package_menu_{pgsql,mysql}.sql` | 注册「套餐管理」页面菜单与 6 个按钮权限，并授予平台超管角色 |
| `p15_package_menu_auth_{pgsql,mysql}.sql` | 建 `hg_sys_package_menu` + 唯一索引 + 体验版示例授权 + 2 个功能授权按钮权限 |

种子 `storage/data/hotgo-pg.sql` 已合并 p12/p13，全新安装即含套餐表、示例套餐与菜单。

> 注：`p13` 以「系统设置」菜单名 `System` 为父级；若目标库的系统设置菜单 name 不同，请按其实际 name 调整 `WHERE p.name = 'System'`。

## 6. 前端

- 页面：`web/src/views/system/package/{index,edit}.vue` + `model.ts`
- 功能授权：编辑弹窗内「功能授权」区域（可搜索菜单树，勾选即保存）；新增套餐需先保存后再配置
- API：`web/src/api/package/index.ts`
- 菜单路径：`/system/package`（由后端菜单数据驱动）

## 7. 测试

| 文件 | 覆盖 |
|---|---|
| `package_test.go` | 10 条：新增/编辑/唯一编码/停用不出现于下拉/被引用不可删/软删/软删后编码复用 |
| `package_menu_test.go` | 10 条：授权读写、全量覆盖、平台专属菜单拒绝、不存在菜单/套餐拒绝、租户越权读写拒绝、重复去重、**开通租户按套餐下发菜单** |

全量回归计入 `scripts/test-tenant.sh --fresh`。
