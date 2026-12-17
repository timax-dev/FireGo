# FireGo 租户功能授权收口（模块+菜单天花板）与租户卡片运维体验升级可执行 Goal（UPG-AUTH1）

- **Goal ID**：`FG-UPG-AUTH1-2026Q4`
- **前置基线**：`feat/biz-gov-cms-approval`（当前门禁 `bash scripts/verify.sh --full --json` **8/8 PASS**，多租户回归 `1215/0/0`）
- **核心目标**：
  1. **下线独立「套餐管理」菜单负担，建立清晰的“两层租户权限架构”**：
     - **第一层（平台 → 租户能力天花板 `hg_sys_tenant_menu`）**：由平台在「租户管理 → 功能授权」统一管理每个租户开通的**业务模块 + 细粒度菜单范围**及**成员数上限（`member_limit`）**；
     - **第二层（租户内部 RBAC 角色授权）**：平台在「租户角色管理」抽屉以及租户管理员在自身 `/tenant`「角色管理」中，可分配的菜单树严格受限于该租户已开通的功能天花板；平台回收租户某模块或菜单时，**事务内级联裁剪该租户下全部角色的对应授权并立即刷新 Casbin**（真正做到可增可减、实时生效）；
     - **向后兼容零回归**：通过底座迁移 `p30` 将独立「套餐管理」菜单（`name='/package'`）设为 `hidden=1`（从左侧导航隐藏），保留底层 `hg_sys_package` 表与 `/package/*` 历史接口及回归测试不动，确保存量单测 0 回归。
  2. **平台「租户管理」默认 Card 模式 + 2 列紧凑字段 + 全部操作按钮直出**：
     - `/org/tenant` 默认进入 **Card 卡片模式**（保留「卡片 / 列表」切换）；
     - 卡片内容区改为 **2 列字段网格（一行展示 2 个字段）**，展示「已开通模块/菜单、到期状态、成员数/上限、角色数、独立域名、创建时间」，紧凑饱满不空荡；
     - 卡片底部**取消「更多」折叠下拉**，将全部核心操作按钮（`进入租户`、`功能授权`、`用户管理`、`角色管理`、`编辑`、`续期`、`停用/启用`、`删除`）按权限清晰平铺展示，高频操作一键直达。
  3. **抽离共享「模块卡片 + 菜单树」功能授权组件，统一「功能授权抽屉」与「开通租户」**：
     - 上半区按非平台域业务模块（如 `审批中心`、`内容管理 CMS`）展示直观模块卡片开关（一键勾选/取消整棵模块菜单子树，显示模块内已选数 `x/y`），下半区复用 `PermissionMenuTree` 微调菜单与按钮权限；
     - 支持「**从已有租户复制功能授权**」一键填充，替代原「套餐」与「模板角色」的繁琐配置。

- **硬约束与红线**：
  - 严格遵守仓库根目录 `AGENTS.md` 及 `.agents/skills/firego-*` 全部规范；
  - **禁止新增任何第三方 Go / npm 依赖**；
  - **禁止修改 `server/internal/library/`**（本 Goal 全程无需改动 `internal/library/`，通过事务级联裁剪 `hg_admin_role_menu` + `RefreshCasbinCluster` 即可实现 Casbin 与菜单全链路实时生效）；
  - **禁止修改已发布迁移 `p1`～`p29` 与 `biz_*`**；新增底座双端幂等迁移 `p30_tenant_feature_auth_{pgsql,mysql}.sql`，并同步追加至 `server/storage/data/hotgo-pg.sql` 末尾；
  - **禁止在执行期间执行 `git commit` / `git push`**，改动留待用户与复核 AI 验收；
  - **前端红线**：零内联 `style` / `:style`（含 `edit.vue`/`open.vue` 中动到的表单控件，一并清理历史内联 style）、零 `dict.getOptions()`、`<n-tab-pane>` 必须用 `#tab` 插槽、零 `n-layout-page-header`；
  - **菜单权限串长度红线**：所有 `hg_admin_menu.permissions` 严格 `<= 512` 字符；
  - 每完成一张任务卡须留存真实命令输出至 `docs/framework-upgrade/evidence/auth1/<TASK-ID>.log`，零 `SKIP`。

---

## 0. 开工前必答 3 问（架构定位锁定）

1. **表归属域**：
   - 新增 `hg_sys_tenant_menu`：含 `tenant_id` 与 `menu_id`（唯一键 `(tenant_id, menu_id)`），属于**平台运维写入、租户身份只读读取本租户边界**的租户归属表（**不登记** `hgorm.SharedTables`；平台运维统一使用 `handler.PlatformOpsOption()` 显式带 `tenant_id` 读写，租户身份使用 `handler.Model(..., &handler.Option{FilterAuth: false})` 自动按本租户 `tenant_id` 过滤）；
   - `hg_sys_tenant`：平台主数据共享表（已登记 `hgorm.SharedTables`），幂等新增 `member_limit INT NOT NULL DEFAULT 0` 列；
   - `hg_admin_menu` / `hg_admin_role_menu`：复用既有表，不改结构。
2. **双面归属（`ARCH-08`）**：
   - 新增平台租户功能授权接口 `/tenant/auth/get`、`/tenant/auth/update`、`/tenant/auth/moduleGroups` **仅注册于 `/platform`**（挂在 `sys.Tenant` 控制器，由 `PlatformAuth` + `hgorm.RequirePlatformIdentity` + 只读代管写拦截双重保护，租户面禁止访问）；
   - `AdminMenu().GrantableMenuTree`（`/role/grantableMenus`）继续双面可用，新增 `targetTenantId` 入参（仅平台身份可指定；租户身份忽略客户端传参，强制使用自身 `tenant_id` 裁剪天花板）。
3. **验证账号**：
   - 平台运营功能（租户默认卡片模式、租户功能授权读写、收回模块实时裁剪、租户角色抽屉菜单裁剪、隐藏 `/package` 菜单）：用平台超管 `admin`（`/platform`）；
   - 租户侧硬约束验证（租户端角色管理菜单树受限于天花板、越权授天花板外菜单被拒、模块被收回后动态菜单与 Casbin 立即失效、成员上限拦截）：用真实租户成员 `ameng`（`tenant_id=8`，`/tenant`）及新开通测试租户成员，**严禁用 `admin` 测租户业务面**。

---

## 1. 任务卡（AUTH1-01 ～ AUTH1-06）

### AUTH1-01：底座双端迁移 `p30` + `hg_sys_tenant_menu` 建表 + 存量回填 + 隐藏套餐菜单 + 权限按钮

- **改动范围**：
  - 新增 `server/storage/data/migrate/p30_tenant_feature_auth_pgsql.sql`
  - 新增 `server/storage/data/migrate/p30_tenant_feature_auth_mysql.sql`
  - 更新 `server/storage/data/hotgo-pg.sql`（末尾追加与 `p30` 等价的幂等 DDL/DML）
  - 执行 `cd server && go run main.go gen dao`（或按现有 DAO 规范生成 `sys_tenant_menu` 与更新 `sys_tenant` 的 `entity`/`do`/`dao/internal`，**禁止手改生成目录**；若 `gen dao` 仅针对单表，只更新 `sys_tenant` 与新增 `sys_tenant_menu`，不得误改无关表 DAO）
- **实现要求**：
  1. **建表 `hg_sys_tenant_menu`**（PG + MySQL 双端幂等）：
     - `id` BIGSERIAL / BIGINT AUTO_INCREMENT PRIMARY KEY
     - `tenant_id` BIGINT NOT NULL（租户 ID）
     - `menu_id` BIGINT NOT NULL（菜单 ID）
     - `created_at` TIMESTAMP / DATETIME NULL
     - 唯一索引 `uk_hg_sys_tenant_menu_tid_mid (tenant_id, menu_id)`，普通索引 `idx_hg_sys_tenant_menu_mid (menu_id)`
  2. **扩展 `hg_sys_tenant`**：
     - 幂等新增 `member_limit INT NOT NULL DEFAULT 0`（注释：`成员数上限，0表示不限`）。
  3. **存量租户功能授权平滑回填（幂等）**：
     - 对所有未删除租户（`hg_sys_tenant.deleted_at IS NULL`），将其名下所有角色在 `hg_admin_role_menu` 中的全部 `menu_id` 并集（排除 `hg_admin_menu` 中已停用或平台专属名称/前缀的菜单，若某租户 `package_id > 0` 且角色菜单为空则用 `hg_sys_package_menu` 兜底）幂等写入 `hg_sys_tenant_menu`。
     - 要求多次重复执行 `p30` 幂等无报错、不产生重复行。
  4. **隐藏独立「套餐管理」左侧菜单（不删接口、不改 `status=1`）**：
     - `UPDATE hg_admin_menu SET hidden = 1, updated_at = now() WHERE name = '/package';`
     - 确保历史 `package_menu_test.go` / `package_module_sync_test.go` 对 `status = 1` 与按钮权限的断言 100% 保持通过。
  5. **新增「租户功能授权」平台按钮权限**：
     - 在 `name = 'system_tenant'` 菜单下幂等插入 `type = 3` 按钮：`title = '租户功能授权'`、`name = '/tenant/auth'`、`permissions = '/tenant/auth/get,/tenant/auth/update,/tenant/auth/moduleGroups'`（长度 59 ≤ 512）、`sort = 35`；
     - 幂等授予平台 `super` 角色（`r.key = 'super' AND r.tenant_id = 0`）。
- **验证要求**：
  - `cd server && go run main.go doctor --json` 通过（`ARCH-07` 双端迁移成对检查通过）；
  - 新建空库验证 `p30` 双端语法与幂等重复执行无错；
  - 确认全部菜单 `CHAR_LENGTH(permissions) <= 512`。

---

### AUTH1-02：后端「租户功能授权天花板」核心服务与 API（读取 / 保存级联回收 / 模块分组 / 开户联动 / 成员上限）

- **改动范围**：
  - 新增/更新 API 契约：`server/api/admin/tenant/tenant.go`
  - 更新控制器：`server/internal/controller/admin/sys/tenant.go`（薄透传，零业务逻辑）
  - 更新入参/出参：`server/internal/model/input/sysin/tenant.go`
  - 更新服务接口：`server/internal/service/sys.go`（只在 `sys.go` 追加，不新建文件）
  - 新增/更新业务逻辑：`server/internal/logic/sys/tenant_auth.go`、`server/internal/logic/sys/tenant.go`、`server/internal/logic/sys/tenant_ops.go`
  - 更新租户列表统计聚合（`TenantListModel` 新增 `MemberLimit int`、`ModuleCount int`、`ModuleNames []string`、`MenuCount int`，供卡片 2 列展示）
- **实现要求**：
  1. **新增 3 个平台专属接口**（全部受 `hgorm.RequirePlatformIdentity` 守卫，写操作额外拦截只读代管态 `contexts.IsImpersonating(ctx) || contexts.GetViewTenantId(ctx) > 0`）：
     - `GET /tenant/auth/moduleGroups`：返回所有非平台域可授权业务模块分组（复用 `addons.GetSkeletons()` 中 `Scope != platform && MenuRoot != ""` 的模块树，同时附带 `Enabled bool` 运行期全局启停状态、`RootMenuId`、`MenuIds`、`Brief`、`Version`、`Label`、`Name`，按 `Name` 稳定排序）；并可返回 `BaseMenuIds []int64`（不属于任何业务插件的租户基础菜单 ID 列表，便于前端一键勾选「基础系统能力」）。
     - `GET /tenant/auth/get?tenantId=T`：返回目标租户当前已授权的 `MenuIds []int64`、`MemberLimit int`、`MemberCount int`、`EnabledModules []string`（按模块子树命中推导）。
     - `POST /tenant/auth/update`（入参：`TenantId int64`、`MenuIds []int64`、`MemberLimit *int`、`SyncRootRole bool` 默认 `true`）：
       1) 校验目标租户存在且未删除；
       2) 若 `MenuIds` 非空，校验全部菜单真实存在，并用 `partitionPackageMenuSafety` 强制拦截任何平台专属菜单及其后代（存在违禁菜单直接返回清晰错误，不静默放行）；
       3) 在单个数据库事务内执行：
          - 全量替换 `hg_sys_tenant_menu` 中该租户的菜单行；
          - 若传入 `MemberLimit != nil`（`>= 0`），更新 `hg_sys_tenant.member_limit`；
          - **硬回收（核心）**：查询该租户下全部角色 ID，从 `hg_admin_role_menu` 中**删除不在新 `MenuIds` 集合内的记录**（当 `MenuIds` 为空时清空该租户全部角色的菜单授权），并记录裁剪影响的角色数 `PrunedRoleCount` 与移除菜单条数 `PrunedMenuCount`；
          - **新增同步（当 `SyncRootRole == true`）**：将新增授权的菜单 ID 幂等追加到该租户 `pid = 0` 的启用根角色（租户管理员角色），使租户管理员立即可见并向下属角色分配；
       4) 事务提交后调用 `global.RefreshCasbinCluster(ctx)`，返回更新结果摘要（`MenuCount`、`PrunedRoleCount`、`PrunedMenuCount`、`AddedToRootCount`）。
  2. **开通租户（`TenantOpen`）统一收口**：
     - `TenantOpenInp` 新增可选 `MemberLimit int`（`>= 0`）与 `CopyFromTenantId int64`；
     - 菜单授权来源优先级调整为：`显式 MenuIds > CopyFromTenantId（复制源租户的 hg_sys_tenant_menu） > 兼容旧入参 TemplateRoleId > 兼容旧入参 PackageId > 空（最小权限）`；
     - 事务内除写入根角色 `hg_admin_role_menu` 外，**同步把最终安全过滤后的 `menuIds` 写入 `hg_sys_tenant_menu`**，并写入 `hg_sys_tenant.member_limit`，确保新开通租户开箱即拥有完整的能力边界！
  3. **编辑租户主数据（`TenantEdit`）与列表查询（`TenantList`）**：
     - `TenantEditInp` 支持修改 `MemberLimit`（`>= 0`），保留 `PackageId` 兼容不破坏老调用；
     - `TenantList` / `TenantView` 批量聚合每个租户的 `MemberLimit`、`MenuCount`（`hg_sys_tenant_menu` 条数）、`ModuleCount` 与 `ModuleNames`（已授权且命中的非平台插件 `Label` 列表，如 `["审批中心", "内容管理"]`），避免 N+1 查询。
  4. **成员数上限硬校验（`MemberLimit` 真正生效）**：
     - 在 `sSysTenant.TenantMemberEdit`（平台代管新增成员）与 `sAdminMember.Edit`（租户端新增成员，`in.Id == 0` 且目标 `tenantId > 0`）中，校验 `tenant.MemberLimit > 0` 且当前租户有效成员数（`deleted_at IS NULL`）`>= tenant.MemberLimit` 时直接拒绝新增，返回明确提示 `该租户成员数已达上限（%d/%d），请先在租户功能授权中调大上限`；编辑既有成员（`in.Id > 0`）不受影响。

---

### AUTH1-03：第二层硬约束——角色可授权菜单树裁剪与角色写权限天花板拦截（双面闭环）

- **改动范围**：
  - 更新 `server/internal/model/input/adminin/menu.go`（`GrantableMenusInp` 新增 `TargetTenantId int64`）
  - 更新 `server/internal/logic/admin/menu.go`（`GrantableMenuTree` 接入 `hg_sys_tenant_menu` 交集裁剪）
  - 更新 `server/internal/logic/admin/role.go`（`UpdatePermissions` 校验目标租户天花板）
  - 更新 `server/internal/logic/sys/tenant_ops.go`（`TenantRoleUpdatePermissions` 校验目标租户天花板）
  - 辅助函数放在 `server/internal/logic/admin/` 或经 `service.SysTenant().GetTenantAllowedMenuIds(ctx, tenantId)` 解耦，禁止出现 package import cycle。
- **实现要求**：
  1. **统一读取租户天花板语义（兼容兜底不破坏旧测试）**：
     - 提供 `service.SysTenant().GetTenantAllowedMenuIds(ctx, tenantId) (allowed map[int64]struct{}, enforced bool, err error)`：
       - 查询 `hg_sys_tenant_menu WHERE tenant_id = tenantId`；
       - 若查到记录，返回 `(set, true, nil)`；
       - 若该租户在 `hg_sys_tenant_menu` 中为 0 行：判断租户是否显式配置过授权——为避免破坏历史单测中直接 `INSERT hg_sys_tenant` 未走 `TenantOpen` 的夹具租户，当且仅当「`hg_sys_tenant_menu` 有记录 **OR** 该租户下已有角色且均无授权」的语义需明确：**统一规则为只要租户存在（`tenantId > 0`），`TenantOpen` 与 `p30` 迁移均会写入 `hg_sys_tenant_menu`；对于平台显式保存空菜单的租户，写一条特殊哨兵还是按 `enforced=true`？**
       - **更干净零哨兵方案**：给 `hg_sys_tenant` 增列或复用状态？或者最直接清晰：在 `hg_sys_tenant_menu` 之外，给 `hg_sys_tenant` 增列 `auth_initialized SMALLINT NOT NULL DEFAULT 0`（`p30` 回填后全置 `1`；`TenantOpen` 与 `TenantAuthUpdate` 置 `1`）：
         - `auth_initialized == 1` → 严格强制以 `hg_sys_tenant_menu` 为天花板（即使 0 行也代表该租户被收回全部菜单，角色不能授任何菜单！）；
         - `auth_initialized == 0`（仅可能是旧单测裸 SQL `INSERT` 构造的临时租户）→ 退回既有的 `FilterTenantGrantableMenus` 行为，100% 兼容所有历史测试不误伤！
       - 这条设计兼顾**生产零漏洞（清空授权真正生效）**与**历史单测零回归**。
  2. **`GrantableMenuTree` 裁剪闭环**：
     - 平台身份调用 `/role/grantableMenus?scope=tenant&targetTenantId=T`（`T > 0`）：若租户 `T` 已启用天花板（`enforced == true`），返回 `FilterTenantGrantableMenus(全部启用菜单) ∩ hg_sys_tenant_menu(T)`（自动补齐命中节点的祖先目录）；
     - 平台身份调用 `/role/grantableMenus?scope=tenant`（不传 `targetTenantId`）：返回全量 `FilterTenantGrantableMenus(全部启用菜单)`（供「租户功能授权」与「开通租户」使用）；
     - 租户身份调用 `/role/grantableMenus`（强制 `scope=tenant`，忽略客户端 `targetTenantId`）：返回 `FilterTenantGrantableMenus ∩ 当前登录者角色拥有菜单 ∩ 本租户天花板`。
  3. **双写入口硬拦截**：
     - `sSysTenant.TenantRoleUpdatePermissions`（平台端租户角色抽屉）：保存前校验若目标租户 `enforced == true`，则 `in.MenuIds` 中任何不在 `allowed` 内的菜单必须拒绝并返回清晰错误（列出超限菜单名，提示「请先在租户功能授权中开通对应模块或菜单」）；
     - `sAdminRole.UpdatePermissions`（租户端自身角色管理 & 平台直调）：当目标角色 `targetRole.TenantId > 0` 且该租户 `enforced == true` 时，同样校验 `in.MenuIds ⊆ allowed`，越界直接拒绝！

---

### AUTH1-04：前端共享组件 `TenantFeaturePicker` + 「租户功能授权」抽屉 `TenantAuthDrawer` + API 封装

- **改动范围**：
  - 更新 `web/src/api/system/tenant.ts`（新增 `TenantAuthModuleGroups`、`TenantAuthGet`、`TenantAuthUpdate`）
  - 更新 `web/src/api/system/role.ts`（`GetGrantableMenus` 支持透传 `targetTenantId`）
  - 新增 `web/src/views/system/tenant/TenantFeaturePicker.vue`（共享「模块卡片开关 + 细粒度菜单树」组件）
  - 新增 `web/src/views/system/tenant/TenantAuthDrawer.vue`（租户功能授权抽屉）
  - 新增前端纯函数工具与单测：`web/src/views/system/tenant/featureAuth.ts`、`web/tests/tenant-feature-auth.test.ts`（并接入 `web/package.json` `test:unit`）
- **实现要求**：
  1. **`TenantFeaturePicker.vue` 设计**：
     - **上半区「业务模块一键授权」**：
       - 卡片网格展示全部租户域业务模块（如 `审批中心`、`内容管理 CMS`）+ 一张「基础系统能力」卡片（对应 `BaseMenuIds`）；
       - 每张模块卡片显示：模块名、版本号、简介、全局停用警告徽标（若模块中心全局停用则标注「全局已停用」）、当前选中进度 `已选 X / Y 项`、开关/复选框（支持全选 / 半选 / 未选三态，点击即一键勾选或取消该模块整棵菜单子树，且保留其它模块已勾选状态）；
       - 顶部提供快捷操作：`全选模块`、`仅基础能力`、`清空全部`。
     - **下半区「细粒度菜单权限树」**：
       - 直接复用 `PermissionMenuTree`（右侧按钮多选 + 父子双向联动 + 搜索过滤），与上方模块卡片实时双向联动（在树里勾选/取消某个模块的部分菜单时，上方对应模块卡片自动切换为半选/全选/未选态）。
     - 严格零内联 `style` / `:style`，使用 scoped CSS 类。
  2. **`TenantAuthDrawer.vue` 设计**：
     - 宽度采用 `adaModalWidth(1040)`，右侧滑出抽屉；
     - 顶部展示租户信息条（名称、编码、ID、当前成员 `X / 上限`）+ 成员上限设置（`n-input-number`，0 表示不限）+ **「从已有租户复制授权」**选择器（选择任意其他租户后一键拉取其已授权菜单并回填，带提示确认）；
     - 主体嵌入 `TenantFeaturePicker`；
     - 底部操作栏：
       - 左侧复选框「将新增授权同步到租户管理员根角色（推荐，默认勾选）」；
       - 醒目提示文案：「取消勾选的模块或菜单，保存后将**立即从该租户全部角色回收**并生效」；
       - 右侧「取消」「保存功能授权」按钮（若发生菜单裁剪，保存前弹一次简明确认或保存后 Toast 明确提示「已保存：共 X 项菜单，同步收回 Y 个角色的 Z 项权限」）。
  3. **纯函数单测 `web/tests/tenant-feature-auth.test.ts`**：
     - 覆盖模块三态判定（none / partial / all）、勾选/取消模块与保留其它模块交并集、基础能力快捷切换、静态扫描新文件零内联 `style` / 零 `dict.getOptions()` / 零 `n-layout-page-header`。

---

### AUTH1-05：前端「租户管理」默认 Card 模式 + 2 列紧凑字段 + 全部操作按钮直出 + 开通/编辑/角色抽屉联动

- **改动范围**：
  - 更新 `web/src/views/system/tenant/index.vue`
  - 更新 `web/src/views/system/tenant/TenantCardGrid.vue`
  - 更新 `web/src/views/system/tenant/TenantRoleDrawer.vue`
  - 更新 `web/src/views/system/tenant/open.vue`
  - 更新 `web/src/views/system/tenant/edit.vue`
  - 更新 `web/src/views/system/tenant/model.ts`
- **实现要求**：
  1. **默认 Card 模式**（`tenant/index.vue`）：
     - `viewMode` 默认初始化为 `'card'`（仍保留「卡片 / 列表」切换按钮），页面 `onMounted` 直接加载卡片数据；
     - 挂载 `<TenantAuthDrawer ref="authDrawerRef" @changed="reloadTable" />`，卡片模式与列表模式均支持点击「功能授权」打开；
     - 列表模式同步移除「套餐」列，新增「已开通模块」「成员/上限」列，操作列增加「功能授权」按钮（`auth: ['/tenant/auth/get']`）。
  2. **Card 卡片 2 列字段布局 + 全部按钮直出**（`TenantCardGrid.vue`）：
     - 网格列数调整为 `cols="1 s:1 m:2 l:2 xl:3 2xl:3"`，让单张卡片拥有充足横向宽度；
     - 头部：左（租户名称 + 租户编码）、右（启用/停用状态 Tag + 到期状态 Tag，或将到期状态放入 2 列字段区）；
     - **内容区严格采用 CSS Grid 2 列布局（`grid-template-columns: repeat(2, minmax(0, 1fr))`，一行 2 个字段，紧凑美观）**：
       | 左列 | 右列 |
       |---|---|
       | **已开通模块**：优先展示模块标签（如 `审批中心` `CMS`）或 `0 个模块` + `N 项菜单` | **到期状态**：`长期有效` / 日期状态 Tag |
       | **成员数**：`memberCount / (memberLimit > 0 ? memberLimit : '不限')` | **角色数**：`roleCount` |
       | **独立域名**：`domain || '—'` | **创建时间**：`createdAt`（精确到日或分钟，省略溢出带 title） |
     - **底部操作区彻底取消「更多」下拉折叠，全部按钮直接平铺展示**（按权限 `hasPermission` 展示，分清主次层次，按钮统一 `size="small"`）：
       - 核心运维按钮：`进入租户`（`type="primary"`）、`功能授权`（`type="primary" secondary`）、`用户管理`（`type="info" secondary`）、`角色管理`（`type="default"`）
       - 档案管理按钮：`编辑`（`tertiary`）、`续期`（`tertiary`）、`停用`/`启用`（`type="warning"`/`type="success"` `tertiary`）、`删除`（`type="error" tertiary`）
       - 所有按钮清晰换行对齐（`display: flex; flex-wrap: wrap; gap: 6px;`），点击零二级菜单折腾。
  3. **租户角色管理抽屉（`TenantRoleDrawer.vue`）**：
     - 打开某租户的角色菜单授权抽屉时，改为调用 `GetGrantableMenus({ scope: 'tenant', targetTenantId: tenant.id })`，菜单树严格只显示该租户「功能授权」已开通的模块与菜单；
     - 顶部提示条更新为「仅展示该租户已开通的功能范围；如需新增业务模块，请先在『功能授权』中开通」。
  4. **开通租户（`open.vue`）与编辑租户（`edit.vue`）**：
     - `open.vue`：移除「套餐」下拉与「模板角色」下拉，新增「成员数上限（0=不限）」与「从已有租户复制功能授权」选择器；菜单授权区块直接嵌入 `TenantFeaturePicker`（按模块卡片一键勾选 + 菜单树微调）；同时清理该文件历史内联 `style`；
     - `edit.vue`：移除「套餐」下拉，替换为「成员数上限（0=不限）」，并保留轻提示引导至「功能授权」配置模块与菜单；清理历史内联 `style`；
     - `model.ts`：同步补充 `memberLimit`、`moduleCount`、`moduleNames`、`menuCount` 字段类型。

---

### AUTH1-06：后端全链路集成回归测试 + 全量门禁验真

- **改动范围**：
  - 新增 `server/internal/logic/sys/tenant_auth_test.go`
  - 更新 `docs/framework-upgrade/README.md`（若存在索引）
- **TDD 必测用例**（`tenant_auth_test.go`，随 `scripts/test-tenant.sh --fresh` 自动执行）：
  1. **迁移与菜单权限验证**：`hg_sys_tenant_menu` 表及唯一索引存在；`hg_sys_tenant.member_limit` 与 `auth_initialized` 列存在；`/package` 菜单 `hidden = 1` 且 `status = 1`（历史单测兼容）；`/tenant/auth` 按钮已创建且授予平台 `super`，全部菜单 `permissions <= 512` 字符；
  2. **存量租户平滑回填**：种子租户 `tenant_id=8` 在 `p30` 后已自动拥有 `hg_sys_tenant_menu` 基线且 `auth_initialized = 1`；
  3. **平台身份与代管写守卫**：租户身份 `ameng` 调用 `TenantAuthGet` / `TenantAuthUpdate` / `TenantAuthModuleGroups` 全部被拒；平台只读代管态调用 `TenantAuthUpdate` 被拒；
  4. **两层天花板正向 & 回收闭环（核心）**：
     - 平台为测试租户开通「基础菜单 + 审批中心」（不开 CMS），验证 `TenantAuthGet`、`TenantList` 返回准确 `ModuleNames`/`MenuCount`；
     - 平台在 `GrantableMenuTree(scope="tenant", targetTenantId=T)` 与租户管理员在 `GrantableMenuTree(scope="tenant")` 中均**只能看到审批中心、看不到 CMS**；
     - 平台调 `TenantRoleUpdatePermissions` 或租户管理员调 `AdminRole().UpdatePermissions` 尝试越权授予 CMS 菜单，**均被强制拒绝并给出清晰报错**；
     - 平台调 `TenantAuthUpdate` 取消「审批中心」后，验证该租户下**所有角色**的 `hg_admin_role_menu` 中审批菜单被自动清空（`PrunedMenuCount > 0`），Casbin 刷新成功，租户用户再次读取动态菜单与接口权限均不再包含审批中心；
  5. **开通租户复制授权 + 成员上限硬校验**：
     - 通过 `CopyFromTenantId` 开通新租户，验证其 `hg_sys_tenant_menu` 与根角色菜单与源租户一致；
     - 设置 `member_limit = 2` 后，验证第 3 个成员无论经平台 `TenantMemberEdit` 还是租户 `AdminMember().Edit` 均被拦截，编辑已有成员不受影响；
  6. **拒绝平台专属菜单**：`TenantAuthUpdate` 传入 `/tenant/*` 或 `/package/*` 等平台专属菜单时直接拒绝。
- **验收门禁**（必须全绿、零 SKIP）：
  1. `cd web && pnpm typecheck && pnpm test:unit && pnpm build`
  2. `bash scripts/verify.sh --full --json`（必须 **8/8 PASS, 0 FAIL, 0 SKIP**，含 `arch-doctor`、`go-build`、`go-vet`、`web-build`、`frontend-typecheck`、`frontend-unit-test`、`tenant-regression --fresh`、`git-diff-check`）
  3. 留存证据日志至 `docs/framework-upgrade/evidence/auth1/`。

---

## 2. 交付与自查清单

- [ ] `p30_tenant_feature_auth_{pgsql,mysql}.sql` 成对幂等，且已同步至 `server/storage/data/hotgo-pg.sql` 末尾
- [ ] `hg_sys_tenant_menu` 含 `tenant_id`、未登记 `SharedTables`，`internal/library/` 零改动
- [ ] 平台左侧导航已隐藏「套餐管理」，旧 `package_menu_test` / `package_module_sync_test` 100% 通过
- [ ] 租户功能授权回收模块/菜单时，事务内级联裁剪该租户全部角色权限并刷新 Casbin
- [ ] 平台端与租户端角色菜单树与保存接口均严格受限于租户功能天花板
- [ ] `/org/tenant` 默认 Card 模式，卡片 2 列紧凑字段 + 全部操作按钮直出（无「更多」折叠），零内联 `style`
- [ ] `TenantFeaturePicker` 统一复用于「功能授权抽屉」与「开通租户」，支持「从已有租户复制授权」与成员上限硬校验
- [ ] `bash scripts/verify.sh --full --json` 输出 **8/8 PASS**，零未完成项、零 `SKIP`
