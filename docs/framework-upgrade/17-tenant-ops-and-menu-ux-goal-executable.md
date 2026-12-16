# FireGo 租户运维增强、全局默认菜单配置与权限菜单树体验升级可执行 Goal（UPG-UX1）

- **Goal ID**：`FG-UPG-UX1-2026Q4`
- **前置基线**：`v3.4.1`（`main@8f78ce15`，当前门禁 `bash scripts/verify.sh --full --json` **8/8 PASS**）
- **需求目标**：
  1. **租户/平台全局默认菜单与外观配置（个人配置优先）**：在「系统设置 → 配置管理」新增「菜单与外观」页签（租户面与平台面均可用），UI 交互参考右上角「项目配置」抽屉；所有登录成员自动继承所属租户（或平台）的全局默认菜单/布局配置，**个人在右上角面板自定义的配置优先级最高**，并支持一键恢复跟随系统默认。
  2. **平台运营「租户管理」卡片模式 + 租户用户管理 / 角色管理**：在 `/platform` 租户管理列表新增「卡片模式 / 列表模式」切换，并在租户操作区新增 **「用户管理」** 与 **「角色管理」**，支持平台运营人员直接在抽屉内安全配置指定租户的用户、角色与权限（严格平台身份守卫与跨租户防篡改校验）。
  3. **全站权限菜单树组件重构（右侧按钮/数据权限多选 + 压缩树高 + 父子双向联动）**：将原本平铺在树节点里的 `type=3` 按钮/接口/数据权限移至所属菜单行**右侧多选区**，大幅压缩树高；实现直观的父子双向联动（选子节点自动选全部父节点，选父节点自动选全部子节点与右侧权限），统一接入「租户角色权限」「系统角色权限」「套餐功能授权」「开通租户菜单授权」4 处入口。
  4. **严格过滤运营平台专属权限 + 菜单管理页分类**：补齐平台专属菜单登记缺口，新增双面可用的可授权菜单树接口（同时修复租户面角色管理调用 `/tenant/menu/list` 404/无权限的既有问题），租户相关授权树完全不展示运营平台专属菜单与停用菜单；在平台「菜单管理」页按归属分类（全部 / 平台运营 / 租户可授 / 仅租户业务 / 已停用）并展示节点标签。
  5. **修复多标签页浏览器缓存残留缺陷（`TagsView` / `TABS_ROUTES`）**：消除 `TagsView` 直接读写全局 7 天 `localStorage` 导致「默认新开页面/重新登录/跨平面或 Handoff 打开时残留上次关闭前的历史标签页」的问题，改为按当前标签页生命周期（`sessionStorage` + `plane + userId + tenantId` 作用域隔离），并统一清理登录/登出/切换租户时的标签缓存与历史 `localStorage` 脏键。

- **硬约束与授权声明**：
  - 严格遵守仓库根目录 `AGENTS.md` 及 `.agents/skills/firego-*` 全部红线；
  - **禁止新增任何第三方 Go / npm 依赖**；
  - **禁止修改已发布迁移 `p1`～`p27`**；新增迁移采用底座成对幂等文件 `p28_*_{pgsql,mysql}.sql` 与 `p29_*_{pgsql,mysql}.sql`，并同步更新 `server/storage/data/hotgo-pg.sql` 末尾；
  - **Scoped Goal 授权（`internal/library/` 最小扩展）**：依据 `AGENTS.md §8`，本 Goal 明确授权对 `server/internal/library/tenantconf/tenantconf.go` 进行最小向后兼容扩展——**仅允许**向 `overridableKeys` 白名单追加本计划定义的 9 个纯前端布局展示键（`themeNavMode`、`themeHeaderFixed`、`themeHeaderReload`、`themeMultiTabsShow`、`themeMultiTabsFixed`、`themeCrumbsShow`、`themeCrumbsShowIcon`、`themeIsPageAnimate`、`themePageAnimateType`），不得修改租户隔离、缓存或 fail-closed 核心逻辑，且必须补齐单元测试；
  - **禁止在执行期间执行 `git commit` / `git push`**，代码改动留待用户与复核 AI 验收；
  - 每完成一张任务卡必须留存真实命令输出证据至 `docs/framework-upgrade/evidence/ux1/2026-12-16_<TASK-ID>.log`（该目录已 `.gitignore`），零 `SKIP`、零未勾选项。

---

## 0. 开工前必答 3 问（架构定位锁定）

1. **表归属域**：
   - `hg_sys_config`：已有 `tenant_id` 列，通过 `tenantconf` 实现「平台默认（`tenant_id=0`） + 租户覆盖（`tenant_id=T`）」；
   - `hg_admin_role`、`hg_admin_member`、`hg_admin_dept`、`hg_admin_post`：租户域表（含 `tenant_id`）；平台运维接口显式以目标 `tenantId > 0` 作用域访问，绝不绕过租户归属校验；
   - `hg_admin_menu`：平台共享表（已登记 `hgorm.SharedTables`），菜单分类 `planeScope` 由 `consts.PlatformOnlyModules` 与树关系实时推导，**不改表结构**。
2. **双面归属（`ARCH-08`）**：
   - 新增平台租户运维接口 `/tenant/role/*`、`/tenant/member/*` **仅注册于 `/platform`**（挂在 `sys.Tenant` 控制器，该前缀已被 `consts.PlatformOnlyModules` 与 `dual_plane_auth.go` 阻断于 `/tenant` 面之外）；
   - 新增 `/role/grantableMenus` 挂在 `admin.Role` 控制器，双面可用，按调用者身份与 `scope` 参数强制裁剪；
   - 配置管理「菜单与外观」页签复用既有 `/config/get` 与 `/config/update`（`group=theme`），双面均按白名单安全读写；登录默认外观经 `/member/info` 下发，所有普通成员均可无摩擦读取。
3. **验证账号**：
   - 平台运营功能（卡片模式、租户用户/角色管理、菜单管理分类、套餐/开通树过滤）：用平台超管 `admin`（`/platform`）；
   - 租户面功能（系统配置「菜单与外观」、个人配置优先、租户角色管理菜单树过滤与提交）：用真实租户成员 `ameng`（`tenant_id=8`，`/tenant`）及普通子成员 `abai` / `asong`，**严禁用 `admin` 测租户业务面**。

---

## 1. 任务卡（UX1-01 ～ UX1-08）

### UX1-01：后端全局默认菜单与外观配置能力（`p28` 迁移 + `tenantconf` 白名单 + `/member/info` 下发）

- **改动范围**：
  - 新增 `server/storage/data/migrate/p28_theme_default_menu_config_pgsql.sql`
  - 新增 `server/storage/data/migrate/p28_theme_default_menu_config_mysql.sql`
  - 更新 `server/storage/data/hotgo-pg.sql`（末尾追加与 `p28` 等价的幂等种子语句）
  - 更新 `server/internal/library/tenantconf/tenantconf.go`（按上方授权仅追加 9 个 `theme*` 白名单键）
  - 更新 `server/internal/model/config.go`（新增 `ThemeConfig` 结构体）
  - 更新 `server/internal/service/sys.go` 与 `server/internal/logic/sys/config.go`（新增 `GetThemeDefault` + `theme` 分组写入白名单值校验）
  - 更新 `server/internal/model/input/adminin/member.go` 与 `server/internal/logic/admin/member.go`（`LoginMemberInfoModel` 新增 `DefaultTheme *model.ThemeConfig`，在 `LoginMemberInfo` 中填充）
  - 新增/补充测试：`server/internal/logic/sys/theme_config_test.go`
- **实现要求**：
  1. `p28` 双端幂等迁移在 `hg_sys_config`（`tenant_id=0`，`group='theme'`）中幂等写入以下 9 个新配置键（保留既有 `themeDarkTheme`、`themeAppTheme`、`themeNavTheme` 3 个键不动）：
     | Key | Type | Name | Default |
     |---|---|---|---|
     | `themeNavMode` | `string` | 默认导航模式 | `double-column` |
     | `themeHeaderFixed` | `bool` | 默认固定顶栏 | `true` |
     | `themeHeaderReload` | `bool` | 默认显示重载按钮 | `true` |
     | `themeMultiTabsShow` | `bool` | 默认显示多页签 | `true` |
     | `themeMultiTabsFixed` | `bool` | 默认固定多页签 | `true` |
     | `themeCrumbsShow` | `bool` | 默认显示面包屑 | `true` |
     | `themeCrumbsShowIcon` | `bool` | 默认面包屑显示图标 | `false` |
     | `themeIsPageAnimate` | `bool` | 默认启用路由动画 | `true` |
     | `themePageAnimateType` | `string` | 默认路由动画类型 | `zoom-fade` |
     - 注意：在 `p28` 中仅做幂等 `INSERT ... WHERE NOT EXISTS`（PostgreSQL）/ `INSERT INTO ... SELECT ... WHERE NOT EXISTS`（MySQL），不破坏存量租户或平台已修改的值。
  2. `sSysConfig.UpdateConfigByGroup` 当 `in.Group == "theme"` 时，校验枚举键值合法性：
     - `themeDarkTheme` ∈ `{"light", "dark"}`
     - `themeNavMode` ∈ `{"vertical", "horizontal", "horizontal-mix", "double-column"}`
     - `themeNavTheme` ∈ `{"dark", "light", "header-dark"}`
     - `themeAppTheme` 为合法 `#RRGGBB` 十六进制色值
     - `themePageAnimateType` 非空且在项目支持的动画类型集合内
     - 当 `themeNavMode == "horizontal"` 且 `themeNavTheme == "light"` 时，规范化为 `"dark"`（与前端顶栏模式一致）。
  3. `sSysConfig.GetThemeDefault(ctx)` 通过 `tenantconf.EffectiveRows(ctx, "theme")` 读取当前身份生效配置并扫描为 `*model.ThemeConfig`（缺失项按代码默认兜底）；`sAdminMember.LoginMemberInfo` 调用它并挂载到 `res.DefaultTheme`（读配置失败仅记录 Warning 降级为默认值，不阻断登录）。
- **TDD 必测用例**（`theme_config_test.go`）：
  1. 租户 `ameng` 读 `GetConfigForBackstage(group="theme")` 返回全部 12 个 `theme*` 键；
  2. 租户 `ameng` 写 `themeNavMode="vertical"` 仅落库 `tenant_id=8`，平台默认行（`tenant_id=0`）不变；
  3. 同租户下普通成员 `abai` 调用 `LoginMemberInfo` 拿到的 `DefaultTheme.NavMode == "vertical"`，平台 `admin` 仍为平台默认值；
  4. 非法枚举值（如 `themeNavMode="invalid"`）写入时返回明确业务错误。

---

### UX1-02：前端「配置管理 → 菜单与外观」页签 + 「个人配置优先，全局默认兜底」合并引擎

- **改动范围**：
  - 新增 `web/src/utils/themePreference.ts`（纯函数合并引擎与个人覆盖读写 helper）
  - 新增 `web/tests/theme-preference.test.ts`（加入 `web/package.json` `test:unit`）
  - 更新 `web/src/store/modules/projectSetting.ts`、`web/src/store/modules/designSetting.ts`、`web/src/store/modules/user.ts`、`web/src/store/modules/tabsView.ts`
  - 更新 `web/src/layout/components/Header/ProjectSetting.vue`、`web/src/layout/components/TagsView/index.vue`（及登出/切租户清理点 `web/src/utils/tenant/viewTenant.ts`、`web/src/layout/components/Header/index.vue` 等）
  - 更新 `web/src/views/system/config/planeConfig.ts`、`web/tests/plane-config.test.ts`、`web/src/views/system/config/system.vue`
  - 重写 `web/src/views/system/config/ThemeSetting.vue`（或抽离共享布局选择区组件 `web/src/components/ThemeConfigForm/index.vue`）
- **实现要求**：
  1. **修复既有 `localStorage` 污染缺陷，实现严格「个人配置优先，全局默认兜底」**：
     - 优先级严格为：`个人自定义覆盖（localStorage 按平面隔离键） > 服务端全局/租户默认（memberInfo.defaultTheme） > 前端代码基线（settings/projectSetting.ts & designSetting.ts）`。
     - **关键红线**：`bindProjectThemePersistence()` 与 `bindDesignSettingPersistence()` 启动时**禁止**将默认基线写入个人覆盖键！只有用户在右上角 `ProjectSetting.vue` 显式操作（点击色块/导航模式/导航风格/切换开关/选择动画）时，才以**字段级 patch** 写入个人覆盖（仅记录用户动过的字段，其余字段继续跟随全局默认）。
     - 兼容历史本地存储：对未携带 `version: 2` / `userCustomized` 标记的旧版自动写入缓存，迁移清理或仅在显式修改后生效，避免旧缓存永久屏蔽服务端全局默认配置。
     - `userStore.GetInfo()` 成功后，若 `result.defaultTheme` 存在，调用 `applyServerThemeDefaults(result.defaultTheme)`，同步刷新 `designSettingStore` 与 `projectSettingStore`（仅覆盖未存在于个人 patch 中的字段，并同步 `<html data-theme>`）。
  2. **右上角 `ProjectSetting.vue` 增强**：
     - 顶部/底部显示当前偏好来源标识（`个人配置优先生效中` / `当前跟随系统默认配置`）；
     - 底部替换原提示框为 **「恢复系统默认配置」** 按钮（点击后清除本平面的个人覆盖并立即应用当前 `serverDefault`，给出成功提示）。
  3. **配置管理「菜单与外观」页签（租户面 & 平台面双开）**：
     - `planeConfig.ts`：`TENANT_ONLY_CONFIG_TABS` 扩展为 `[1: 基本设置, 2: 菜单与外观]`；`ALL_CONFIG_TABS` 同步加入 `2: 菜单与外观`；`normalizeConfigTab` 对租户面仅放行 `[1, 2]`（`4..11` 仍强制回落 `1` 且不发任何平台分组请求）；更新 `web/tests/plane-config.test.ts` 锁定新行为与安全红线。
     - `system.vue`：左侧 Tab 导航改为 `v-if="typeTabList.length > 1"`，使租户工作区左侧清晰显示「基本设置」「菜单与外观」两项；顶部 `n-alert` 文案更新说明本租户支持站点品牌展示与全局默认菜单/外观配置（个人配置优先）。
     - `ThemeSetting.vue`：**完整参考右上角 `ProjectSetting.vue` 的视觉与交互**，包含：
       - 深/浅色主题切换开关；
       - 系统主题色块选择器（**禁止内联 `style`**，改用 scoped CSS 类/自定义属性）；
       - 4 种导航栏模式 SVG 缩略图选择（左侧菜单 / 顶部菜单 / 顶部混合 / 双栏菜单 + 绿点选中态）；
       - 3 种导航栏风格 SVG 缩略图选择（暗色侧边栏 / 白色侧边栏 / 暗色顶栏，支持 `horizontal` 禁用 `light` 联动）；
       - 界面功能（固定顶栏、固定多页签）、界面显示（重载按钮、面包屑、面包屑图标、多页签）、路由动画（启用开关、动画类型下拉）；
       - 底部按钮：**「保存为全局默认配置」**（调 `updateConfig({ group: 'theme', list })`，保存后立即更新内存中的 `serverDefault` 并重算生效配置）+ **「恢复出厂默认」**（仅回填表单默认值，保存后生效）。
  4. **顺手修复多标签页浏览器历史缓存残留 Bug（`TagsView` / `TABS_ROUTES`）**：
     - **现网根因**：`web/src/layout/components/TagsView/index.vue` 直接使用全局 7 天过期 `localStorage`（`storage.get/set(TABS_ROUTES)`）并在 `beforeunload` 无条件回写；且 `userStore.clearLocalSession()` 未清理 `TABS_ROUTES`。导致关闭浏览器/新开标签页/重登/Handoff 进入租户时，默认打开页面仍残留上次会话甚至另一平面的旧标签页。
     - **修复要求**：
       - 将标签页缓存迁出 `localStorage`，统一改用当前浏览器标签页隔离的 **`sessionStorage`**，并附带归属作用域签名（`plane + tenantId + memberId`）；
       - 仅在同一浏览器标签页内 F5 刷新且身份/平面/租户完全一致时恢复当前工作标签；**关闭重开、新开窗口、登录新账号、登出重登、切换租户、Handoff 进入租户时，默认只展示当前落地页标签，绝不带出浏览器历史缓存标签**；
       - 初始化时主动清理旧版遗留在 `localStorage` 中的 `TABS-ROUTES` 脏键；在 `userStore.clearLocalSession()`、`handleLogin()` 及登出/切租户路径统一清空标签页存储并重置 `tabsViewStore`（`beforeunload` 不得在已登出/空 token 状态下回写标签）；
       - 顺手移除 `web/src/store/modules/tabsView.ts` 第 85 行残留的 `console.log(retainAffixRoute(this.tabsList))`。
- **TDD 必测用例**（`web/tests/theme-preference.test.ts`）：
  1. 无个人覆盖时，服务端全局默认完全覆盖代码基线；
  2. 用户仅自定义 `navMode='horizontal'`，服务端下发 `navMode='vertical', navTheme='dark', darkTheme=true` 时，最终结果为 `navMode='horizontal'`（个人优先）且 `navTheme='dark', darkTheme=true`（其余字段继承全局默认）；
  3. 清除个人覆盖后立即回落到服务端全局默认；
  4. `horizontal` + `light` 自动纠正为 `dark`，非法值安全回落，不产生 `undefined`；
  5. 标签页缓存作用域 helper 单测：相同 `plane + tenantId + memberId` 刷新恢复有效标签，任一维度变化（换账号/换租户/换平面/新会话）均忽略旧缓存并仅返回当前页。

---

### UX1-03：后端菜单分类、平台专属权限严格过滤与双面可授权菜单树接口

- **改动范围**：
  - 更新 `server/internal/consts/tenant.go`（`PlatformOnlyModules` 补齐 `permission_menu` / `Permission` / `Develops` / `doc`）
  - 更新 `server/internal/model/input/adminin/menu.go`（`MenuTree` 新增 `PlaneScope string` 字段；`MenuListInp` 新增可选 `PlaneScope string`）
  - 更新 `server/internal/logic/admin/menu.go`（新增 `ClassifyMenuPlaneScope`、`FilterTenantGrantableMenus`、`GrantableMenuTree`）
  - 更新 `server/api/admin/role/role.go`、`server/internal/controller/admin/admin/role.go`、`server/internal/service/admin.go`、`server/internal/logic/admin/role.go`（新增 `GET /role/grantableMenus` + `UpdatePermissions` 平台专属菜单防线）
  - 更新 `server/internal/logic/sys/package.go`（`UpdateMenuIds` 统一改用含后代判定的 `partitionPackageMenuSafety`）
  - 新增测试：`server/internal/logic/admin/menu_grantable_test.go`
- **实现要求**：
  1. **补齐 `consts.PlatformOnlyModules` 单一事实来源**：
     - 为 `/menu/` 条目补齐 `MenuNames: []string{"permission_menu", "Permission"}`；
     - 为 `/genCodes/` 或开发目录补齐 `Develops`、`doc`（避免旧目录及其子项漏过过滤）。
  2. **实时推导菜单分类 `PlaneScope`**（不改数据库表）：
     - `'platform'`：节点自身或任一祖先命中 `consts.IsPlatformOnlyMenuName || consts.IsPlatformOnlyPermission`；
     - `'tenant'`：租户专属业务菜单（如 `generateDemo` 或 `Scope == "tenant"` 插件根菜单及其后代）；
     - `'shared'`：其余平台与租户均可授权使用的通用菜单（如主控台、工作台、用户/部门/岗位/角色、系统配置、字典、公告、附件、操作/登录日志、个人中心等）。
     - `sAdminMenu.List` 返回的每个 `MenuTree` 节点均填充 `PlaneScope`（且支持按 `planeScope` 过滤，保留命中节点的祖先路径以维持树完整性）。
  3. **统一租户可授权菜单裁剪 `FilterTenantGrantableMenus`**：
     - 步骤 1：仅保留 `status == consts.StatusEnabled` 的启用菜单；
     - 步骤 2：剔除所有命中 `consts.IsPlatformOnlyMenuName || consts.IsPlatformOnlyPermission` 的节点及其**全部后代节点**；
     - 步骤 3：自底向上递归裁剪无任何剩余子节点的空目录（`type == 1` 且无子节点）。
  4. **新增 `GET /role/grantableMenus`（支持 `/platform` 与 `/tenant` 双面）**：
     - 参数：`scope`（可选：`tenant` | `platform`，租户身份调用时强制锁定 `tenant`，忽略客户端传参）；
     - **租户身份**：取「当前登录者角色已授权菜单集合（含全部祖先目录） ∩ `FilterTenantGrantableMenus`」，构建树返回（彻底修复现网租户端 `editMenuAuth.vue` 调 `/tenant/menu/list` 404 的问题！）；
     - **平台身份**：
       - `scope == "tenant"`：返回 `FilterTenantGrantableMenus(allEnabledMenus)`（供套餐授权、租户开通、平台端租户角色权限分配使用，**彻底不显示任何运营平台菜单与权限**）；
       - `scope == "platform"`（或默认）：返回全部启用菜单树并携带 `planeScope`（供平台自身角色授权使用）。
  5. **后端写入口防线加固**：
     - `sAdminRole.UpdatePermissions`：先查询目标角色的 `tenant_id`，若 `role.TenantId > 0`，强制校验提交的 `menuIds` 不得包含任何平台专属菜单或其后代，命中即拒绝并指出菜单名；
     - `sSysPackage.UpdateMenuIds`：统一调用 `partitionPackageMenuSafety` 检查平台专属菜单及其后代，避免漏检后代按钮权限。
- **TDD 必测用例**（`menu_grantable_test.go`）：
  1. `GrantableMenuTree` 在 `scope=tenant` 下返回树中**零**平台专属菜单（不含 `system_tenant`、`/package`、`system_module`、`permission_menu`、`Monitors`、`system_cron`、`system_blacklist`、`develop_code`、`develop_ai_code`、`apply_provinces` 写按钮等）且无空目录、无停用菜单；
  2. 租户身份 `ameng` 调用 `GrantableMenuTree` 仅返回其角色拥有且非平台专属的子树（即便传 `scope=platform` 也不越权）；
  3. 平台或租户尝试通过 `UpdatePermissions` 把 `system_tenant` 或 `/menu/` 写给租户角色（`tenant_id > 0`），均被后端拒绝；
  4. `sAdminMenu.List` 正确为各类节点标记 `planeScope`（`platform` / `tenant` / `shared`）。

---

### UX1-04：统一权限菜单树组件 `<PermissionMenuTree />`（右侧多选 + 降高 + 父子双向联动）与全站 4 处接入

- **改动范围**：
  - 新增 `web/src/utils/permissionTree.ts`（纯函数树转换、搜索过滤、父子双向联动状态引擎）
  - 新增 `web/tests/permission-tree.test.ts`（加入 `web/package.json` `test:unit`）
  - 新增 `web/src/components/PermissionMenuTree/index.vue`
  - 更新 `web/src/api/system/role.ts`（新增 `GetGrantableMenus(params?)` 封装）
  - 更新 `web/src/views/permission/role/editMenuAuth.vue`
  - 更新 `web/src/views/system/package/edit.vue`
  - 更新 `web/src/views/system/tenant/open.vue`
- **实现要求**：
  1. **树结构拆分为「左菜单树 + 右侧多选操作/数据权限」**：
     - 左侧树仅渲染 `type === 1`（目录）与 `type === 2`（菜单），默认紧凑行高、清晰缩进与折叠箭头；
     - 每个菜单（或直接挂有按钮的目录）下的全部 `type === 3` 子节点提取到该行**右侧列**，以横向自动换行 `n-checkbox` 多选组展示（每项显示按钮标题，hover Tooltip 显示其 `permissions` API 路径），显著压缩树总高度（降高 60%~75%）。
  2. **父子双向联动规则（纯函数引擎 `permissionTree.ts`，严格覆盖边界）**：
     - **选父带全子**：勾选目录（`type=1`）或菜单（`type=2`）→ 自动选中自身 + 全部后代目录/菜单 + 全部后代右侧 `type=3` 权限 + 自动选中所有祖先目录；
     - **选子带全父**：勾选任意子菜单（`type=2`）或任意右侧权限（`type=3`）→ 自动向上选中所属菜单与全部祖先目录，确保父链完整、后端路由可正常渲染；
     - **取消父清全子**：取消勾选目录（`type=1`）或菜单（`type=2`）→ 自动取消自身 + 全部后代目录/菜单 + 全部后代右侧 `type=3` 权限，并向上递归清理已无任何选中后代的空目录（`type=1`）；
     - **取消单个右侧权限**：仅取消该 `type=3` 权限本身，保留所属菜单页面访问权（菜单进入半选态，若需取消整个菜单则点左侧菜单复选框）；
     - **半选态（`indeterminate`）与提交值**：祖先/菜单在部分子节点被选中时显示 `indeterminate=true`；对外 `v-model:checkedKeys` 始终包含已选叶子及其完整祖先链 ID（去重升序），直接兼容后端 `AdminRole.UpdatePermissions`、`SysPackage.UpdateMenuIds`、`SysTenant.Open`。
  3. **顶部工具栏与搜索体验**：
     - 关键字搜索框：同时匹配菜单标题、路由地址、右侧按钮标题与 `permissions` 路径，命中时自动保留并展开对应分支；
     - 快捷按钮：`全部展开 / 全部收起`、`全选 / 清空`、实时统计标签 `已选 X 个菜单 / Y 项操作权限`；
     - 全程使用 Naive UI 组件与 scoped CSS，**零内联 `style`**。
  4. **全站 3 处既有入口立即替换（第 4 处由 UX1-07 接入）**：
     - `web/src/views/permission/role/editMenuAuth.vue`：改用 `GetGrantableMenus` + `<PermissionMenuTree />`，抽屉默认宽度扩至 `860px`（`adaModalWidth(860)`），租户面传 `scope: 'tenant'`，平台面编辑平台角色传 `scope: 'platform'`、编辑租户角色传 `scope: 'tenant'`；
     - `web/src/views/system/package/edit.vue`：改用 `GetGrantableMenus({ scope: 'tenant' })` + `<PermissionMenuTree />`（保留「按模块快捷勾选」联动），弹窗适当加宽以舒适展示双栏；
     - `web/src/views/system/tenant/open.vue`：改用 `GetGrantableMenus({ scope: 'tenant' })` + `<PermissionMenuTree />`，彻底不再展示运营平台专属菜单。
- **TDD 必测用例**（`web/tests/permission-tree.test.ts`）：
  1. `type=3` 子节点全部剥离至所属菜单 `actions`，左侧树仅含 `type 1 & 2`；
  2. 勾选单个右侧 `type=3` 权限 → 自动选中父菜单与全部祖先目录，父菜单为半选态（若尚有未选兄弟权限）；
  3. 勾选目录（父节点）→ 自动选中所有子目录、子菜单与全部右侧权限；
  4. 取消勾选目录 → 清空所有后代并自动取消已变空的祖先目录；
  5. 取消勾选单个右侧权限 → 仅移除该权限，所属菜单保持选中；
  6. 全选 / 清空 / 按右侧权限 API 路径关键字搜索过滤均输出准确。

---

### UX1-05：平台「菜单管理」页分类与树交互优化

- **改动范围**：
  - 更新 `web/src/views/permission/menu/menu.vue`
  - 更新 `web/src/views/permission/menu/model.ts`（如有需要补充 `planeScope` 字段类型）
- **实现要求**：
  1. 在左侧菜单树卡片顶部增加分类筛选栏（`n-radio-group` 或 `n-tabs` 胶囊样式）：
     - **全部**（所有菜单，含停用项）
     - **平台运营**（`planeScope === 'platform'`，仅展示运营平台专属菜单及其祖先目录）
     - **租户可授**（`planeScope === 'shared' || planeScope === 'tenant'` 且启用，直观查看哪些菜单可授权给租户）
     - **已停用**（`status !== 1`，快速定位归档菜单）
     - 各分类展示对应菜单计数，且与关键字搜索框可叠加生效。
  2. 为菜单树节点增加简洁的后缀分类标签（`renderSuffix`）：`平台`（info/warning）、`租户`（success）、`停用`（default 灰标），让运维一眼分清每个菜单的归属面。
  3. 移除原 `menu.vue` 中无实际批量功能的冗余 `checkable` 属性，避免误导用户；替换历史内联 `style` 为 scoped CSS 类。

---

### UX1-06：平台运营「租户管理」后端租户用户/角色运维 API 与列表统计增强

- **改动范围**：
  - 更新 `server/internal/model/input/sysin/tenant.go`（`TenantListModel` 增加 `MemberCount`、`RoleCount`；新增租户用户/角色运维入参出参结构）
  - 更新 `server/api/admin/tenant/tenant.go`（新增 `/tenant/role/*` 与 `/tenant/member/*` HTTP 契约）
  - 更新 `server/internal/controller/admin/sys/tenant.go`（薄控制器透传）
  - 更新 `server/internal/service/sys.go`（`ISysTenant` 追加对应接口）
  - 新增 `server/internal/logic/sys/tenant_ops.go`（租户用户/角色运维实现）
  - 更新 `server/internal/logic/sys/tenant.go`（`List` 批量补充 `MemberCount` / `RoleCount`，零 N+1）
  - 新增成对幂等迁移 `server/storage/data/migrate/p29_tenant_ops_and_grantable_menu_pgsql.sql` 与 `p29_tenant_ops_and_grantable_menu_mysql.sql`，同步更新 `server/storage/data/hotgo-pg.sql` 末尾
  - 新增测试：`server/internal/logic/sys/tenant_ops_test.go`
- **实现要求**：
  1. **租户列表统计字段**：`sSysTenant.List` 用两条批量 `GROUP BY tenant_id` 查询填充当前页租户的 `memberCount` 与 `roleCount`（复刻 `sSysTenant.Stats` 的高效实现，避免逐行 N+1）。
  2. **平台专属租户运维接口**（每方法首行必须调用 `hgorm.RequirePlatformIdentity(ctx, "租户运维管理")` + 校验 `tenantId > 0` 对应租户存在且未软删，全部仅挂在 `/platform` 控制面）：
     - **租户角色运维**：
       - `GET  /tenant/role/list`（`tenantId`）→ 返回目标租户角色树；
       - `POST /tenant/role/edit`（`tenantId` + 角色字段）→ 租户内新增/更新角色（禁止 `key="super"`、同租户 `name`/`key` 唯一、同租户 `pid` 归属校验、强制写入 `tenant_id = in.TenantId`、维护 `level`/`tree`、更新后刷新 Casbin 集群）；
       - `POST /tenant/role/delete`（`tenantId`, `id`）→ 校验归属、无子角色且无同租户成员引用时删除，清理 `hg_admin_role_menu` 并刷新 Casbin 集群；
       - `GET  /tenant/role/permissions`（`tenantId`, `roleId`）→ 校验归属并返回 `menuIds`；
       - `POST /tenant/role/updatePermissions`（`tenantId`, `roleId`, `menuIds`）→ 校验归属 + **复用 `partitionPackageMenuSafety` 严格拒绝任何平台专属菜单及其后代** + 事务覆盖写入 `hg_admin_role_menu` + 刷新 Casbin 集群；
       - `POST /tenant/role/dataScopeEdit`（`tenantId`, `id`, `dataScope`, `customDept`）→ 校验角色与自定义部门均归属 `tenantId`。
     - **租户用户运维**：
       - `GET  /tenant/member/list`（`tenantId` + 分页/关键词/角色/部门/状态筛选）→ 仅查目标 `tenant_id` 成员，脱敏 `passwordHash`/`salt`，补齐部门名、角色名、岗位 IDs 与全局账号状态；
       - `GET  /tenant/member/options`（`tenantId`）→ 返回目标租户的部门树（`deptTree`）、角色树（`roleTree`）、岗位列表（`postList`）；
       - `POST /tenant/member/edit`（`tenantId` + 成员字段）→ 校验 `deptId`/`roleId` 均归属目标租户，**兼容 C 架构全局账号模式**（复用 `accountsync` 双写/关联 `hg_admin_account`，唯一性冲突给出清晰提示，允许空 `avatar` 以走确定性默认头像，禁止修改平台超管，写入强制锁定 `tenant_id = in.TenantId`）；
       - `POST /tenant/member/status`（`tenantId`, `id`, `status`）→ 校验归属并更新状态；
       - `POST /tenant/member/resetPwd`（`tenantId`, `id`, `password`）→ 校验归属、更新密码盐哈希并同步 `hg_admin_account` + 递增 `auth_version`；
       - `POST /tenant/member/delete`（`tenantId`, `id`）→ 校验归属且禁止删除平台超管。
  3. **`p29` 迁移与权限同步**：
     - 在 `system_tenant` 菜单下幂等新增租户用户管理与租户角色管理按钮权限（`/tenant/member/*`、`/tenant/role/*`），并授给平台 `super` 角色；
     - 为既有「角色权限」下 `/role/getPermissions` 对应按钮（或单独按钮）补齐 `/role/grantableMenus` 权限，确保平台和租户管理员角色均可无缝调用 `/role/grantableMenus`（并在 `p29` 中幂等同步存量已拥有 `/role/getPermissions` 的角色）。
- **TDD 必测用例**（`tenant_ops_test.go`）：
  1. 租户身份调用 `/tenant/role/*`、`/tenant/member/*` 全部被拒（`CodeSecurityReason`）；
  2. 跨租户防篡改：对租户 A 提交属于租户 B 的 `roleId` / `deptId` / `memberId` / `customDept`，全部被拒；
  3. 平台对租户角色提交平台专属菜单（如 `system_tenant`、`/cron/`、`permission_menu`），被拒并提示原因；
  4. 端到端闭环：平台为目标租户新增角色 → 授予合法租户业务菜单 → 为该租户新增用户并绑定该角色 → 重置密码 → 验证该用户账号与 `hg_admin_member` 一致且不污染其他租户或平台数据（测试后自动清理夹具）。

---

### UX1-07：平台运营「租户管理」卡片模式与「用户管理 / 角色管理」抽屉 UI

- **改动范围**：
  - 更新 `web/src/api/system/tenant.ts`（新增租户用户/角色运维全部 API 封装，统一走 `http.request`）
  - 更新 `web/src/views/system/tenant/model.ts`（`State` 补齐 `memberCount`、`roleCount`）
  - 新增 `web/src/views/system/tenant/TenantCardGrid.vue`（卡片模式视图）
  - 新增 `web/src/views/system/tenant/TenantMemberDrawer.vue`（租户用户管理抽屉）
  - 新增 `web/src/views/system/tenant/TenantRoleDrawer.vue`（租户角色管理抽屉，菜单权限直接复用 `<PermissionMenuTree />`）
  - 更新 `web/src/views/system/tenant/index.vue`（集成视图模式切换 + 卡片/列表双向联动 + 用户/角色抽屉入口）
- **实现要求**：
  1. **列表模式 / 卡片模式自由切换**：
     - 在 `system/tenant/index.vue` 工具栏右侧增加视图切换控件（`列表` / `卡片`），本地持久化用户偏好；
     - 卡片模式复用上方 `BasicForm` 搜索条件、工具栏按钮（开通租户/导出）与底部分页器（`n-pagination`），不重复写搜索逻辑；
     - 响应式卡片网格（`cols="1 s:1 m:2 l:3 xl:4"`），每张卡片清晰呈现：
       - 顶部：租户名称 + 租户编码 + 状态徽标（启用/停用）；
       - 中部指标/信息：套餐名、成员数、角色数、到期状态（长期有效 / 正常日期 / 已到期红标）、独立域名/创建时间；
       - 底部快捷操作：**「进入租户」**、**「用户管理」**、**「角色管理」**，以及「更多」下拉（编辑 / 续期 / 停用启用 / 删除），全部受 `hasPermission` 控制。
     - 表格模式 `actionColumn` 同样提供 **「进入租户」**、**「用户管理」**、**「角色管理」** 及「更多」下拉（编辑 / 续期 / 停用启用 / 删除），保持操作列整洁不拥挤。
  2. **租户用户管理抽屉（`TenantMemberDrawer.vue`）**：
     - 顶部展示当前操作的租户名、租户编码与租户 ID；
     - 支持搜索（用户名/姓名/状态/角色）、新增用户、编辑用户（部门/角色/岗位下拉完全来自目标租户 `/tenant/member/options`）、启用/停用、重置密码、删除；
     - 头像列直接复用 `<UserAvatar />` 组件，未上传头像用户自动展示确定性几何头像；操作成功后刷新租户列表卡片计数。
  3. **租户角色管理抽屉（`TenantRoleDrawer.vue`）**：
     - 展示目标租户角色树表格；
     - 支持添加角色、添加子角色、编辑、数据权限配置（自定义部门下拉来自目标租户部门树）、删除、**分配菜单权限**；
     - 点击「菜单权限」打开宽抽屉，复用 `<PermissionMenuTree />`，数据源调用 `GetGrantableMenus({ scope: 'tenant' })`——**完全不展示运营平台专属权限**，右侧多选操作权限，支持父子双向联动。
  4. **前端四条红线**：仅用 Naive UI 组件、仅走 `http.request`、字典用 `useDictStore`、**零内联 `style`**。

---

### UX1-08：全量门禁验证、前端类型检查与证据归档

- **文档同步**：更新 `docs/framework-upgrade/README.md` 中 `UPG-UX1` 行状态为 `DONE`。
- **必跑门禁（全部退出码 0，结果写入 `docs/framework-upgrade/evidence/ux1/2026-12-16_UX1-08.log`）**：
  1. `cd web && pnpm test:unit`（涵盖 `theme-preference.test.ts`、`permission-tree.test.ts`、`plane-config.test.ts`、`boring-avatar.test.ts` 等全部纯单测，0 失败）
  2. `cd web && pnpm typecheck`（0 错误）
  3. `bash scripts/verify.sh --fast --json`（`passed=true`）
  4. `bash scripts/verify.sh --full --json`（**8/8 PASS**，含 `arch-doctor` 0 ERROR、Go build/vet、前端构建、独立验证库 `test-tenant.sh --fresh` 完整重放 `p1`～`p29` 迁移与新增 Go 回归测试）
  5. `git diff --check`（0 输出）
  6. 核对：`go.mod` / `web/package.json` 无新增第三方依赖、`p1`～`p27` 迁移文件零修改、`server/internal/library/` 除获授权的 `tenantconf/tenantconf.go` 白名单扩展外零修改。

---

## 2. 完成判据（Definition of Done）

- [x] **全局默认菜单配置（个人优先）**：租户面（`/tenant`）与平台面（`/platform`）的「系统设置 → 配置管理」均可配置「菜单与外观」（交互复刻右上角项目配置）；未自定义偏好的租户成员自动生效租户默认布局；个人在右上角修改后个人配置优先于全局默认，且可一键恢复跟随系统默认。
- [x] **多标签页缓存残留修复**：新开浏览器窗口、重新登录、切换租户或 Handoff 打开租户时，默认仅显示当前落地页标签，不再残留上次会话或跨平面的历史 `localStorage` 标签页缓存；同一标签页内刷新保持正常。
- [x] **租户管理卡片模式**：平台运营「租户管理」支持列表/卡片视图切换，卡片清晰展示租户状态、套餐、到期时间、成员数/角色数与快捷操作。
- [x] **租户用户与角色管理**：平台运营可在租户管理内直接管理任意租户的用户与角色权限（含新增/编辑/删改/改密/数据权限/菜单权限），且后端严格执行平台守卫与跨租户防篡改校验。
- [x] **权限菜单树全面优化**：统一 `<PermissionMenuTree />` 将 `type=3` 操作/数据权限展示在菜单右侧多选区，大幅降低树高度；父子双向联动（选子自动选全父、选父自动选全子）经单测验证并已接入全站 4 处授权树。
- [x] **平台权限严格过滤 + 菜单分类**：租户侧角色权限、平台侧租户角色权限、套餐功能授权、开通租户菜单授权均不再显示运营平台专属菜单与停用菜单，且后端写入口强制兜底拒绝；平台「菜单管理」页支持清晰分类筛选与归属标签。
- [x] **全量门禁全绿**：`bash scripts/verify.sh --full --json` 8/8 PASS，无新增第三方依赖，证据归档完整。
