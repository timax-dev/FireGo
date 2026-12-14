# FireGo 用户确定性默认头像升级可执行 Goal（UPG-UI1）

- **Goal ID**：`FG-UPG-UI1-2026Q4`
- **前置基线**：`v3.4.0`（`main@7a403ef0`，当前门禁 `bash scripts/verify.sh --full --json` **8/8 PASS**）
- **需求目标**：为系统所有用户（新注册、后台新增、存量用户、批量导入用户）提供**统一、美观、稳定**的默认几何头像（Boring Avatars 风格）；用户上传自定义头像时优先展示真实图片，未上传或图片加载失败时**自动兜底**为确定性几何头像。
- **架构决策（为什么默认零依赖原生实现）**：
  - 按 `AGENTS.md`「禁止新增第三方依赖 + Absorb & Adapt」原则，Boring Avatars 核心仅为约 120 行纯确定性 SVG 算法（字符串哈希 → 配色板 → `beam` / `marble` 几何图形），**无需 `npm install vue-boring-avatars`**；
  - 原生实现零依赖、零供应链/Vue 版本兼容风险、完全离线可用（不请求外部 CDN）、可纯 Node 单测，且与 Naive UI 无缝集成；
  - **无需改动数据库表结构与后端迁移**：数据库 `avatar` 字段保持原义（为空表示未自定义上传），在前端渲染层按 `seed = username || realName || String(id)` 自动生成确定性 SVG 头像——存量用户、导入用户、新用户**开箱即自动匹配专属头像**。
- **执行原则**：先写失败测试（RED）→ 最小实现（GREEN）→ 每卡留存本地证据 → 跑通门禁；**禁止 `git commit` / `git push`，禁止新增任何 Go/npm 依赖，禁止修改数据库迁移 `p1`～`p27` 与后端 `server/` 业务代码**。

---

## 1. 任务卡（UI1-01 ～ UI1-04）

每张任务卡证据写入 `docs/framework-upgrade/evidence/ui1/2026-12-15_<TASK-ID>.log`（该目录已 `.gitignore`），零 `SKIP`、零未勾选项。

### UI1-01：实现零依赖确定性几何头像引擎（纯函数 + 单测）

- **改动范围**：
  - 新增 `web/src/utils/boringAvatar.ts`
  - 新增 `web/tests/boring-avatar.test.ts`
  - 更新 `web/package.json` 的 `test:unit` 脚本（将 `tests/boring-avatar.test.ts` 加入纯单测链）
- **实现要求**：
  1. 支持导出：
     - `DEFAULT_AVATAR_PALETTE`: 协调耐看、适合后台亮/暗主题的 5 色调色板；
     - `resolveAvatarSeed(user)`: 优先顺序 `username` → `realName` → `id` → `'firego'`（去首尾空白，避免不同对象同一用户算出不同头像）；
     - `generateAvatarSvg(seed, options?)`: 纯函数生成 **SVG 字符串**（默认 `variant: 'beam'`, `size: 40`, `colors: DEFAULT_AVATAR_PALETTE`, `square: false`）；同时支持 `beam`（灵动表情几何风，推荐默认）与 `marble`（流体渐变风）两种风格；
     - `avatarDataUri(seed, options?)`: 返回 `data:image/svg+xml;charset=utf-8,...` Data URI，可直接喂给 Naive UI `<n-avatar :src="..." />` 使用（**避免复杂的 SVG DOM 嵌套，零内联 `style`**）。
  2. **安全与确定性红线**：
     - 同一 `seed` + 同一 `options` 多次调用输出字节级完全一致；
     - 不同常见 `seed`（如 `admin`/`ameng`/`abai`/`asong`/`user123`）产生明显不同配色或几何形态；
     - `seed` 中包含 `<script>`、`"`、`'`、`&` 等特殊字符时**绝不**造成 XSS（哈希后仅生成受控数值/颜色，SVG 内不直接拼接原始 `seed` 文本）；
     - 全部 SVG `<clipPath>` / `<mask>` / `<filter>` ID 使用基于哈希的确定性唯一前缀，防止同一表格多行同时渲染时 ID 冲突导致头像全变成同一张！
- **TDD 必测用例**（`web/tests/boring-avatar.test.ts`）：
  1. 确定性：相同 `seed` 重复调用返回完全相同字符串；
  2. 差异性：`admin`、`ameng`、`abai`、`asong`、`user123` 至少产出多种不同 SVG；
  3. ID 隔离：不同 `seed` 的内部 SVG ID（如 `clipPath`/`mask`）互不冲突；
  4. XSS 防护：传入 `<script>alert(1)</script>"'` 输出中不含 `<script` 或未转义引号；
  5. `avatarDataUri` 返回合法 `data:image/svg+xml` 前缀；
  6. `resolveAvatarSeed` 优先级与空值兜底正确；
  7. 覆盖 `beam` 与 `marble` 两种 `variant`。

---

### UI1-02：封装统一 `<UserAvatar />` 组件与渲染 helper

- **改动范围**：
  - 新增 `web/src/components/UserAvatar/index.vue`
  - 可选新增 `web/src/components/UserAvatar/render.ts`（供 `columns.ts` 等纯 TS `h()` 渲染函数复用）
- **实现要求**：
  1. Props：
     - `src?: string`（用户自定义上传头像 URL，为空时自动走默认几何头像）
     - `name?: string`（显示名或 `realName`）
     - `username?: string`（登录名，优先作为确定性哈希种子）
     - `seed?: string | number`（显式种子，如用户 ID）
     - `size?: number | 'small' | 'medium' | 'large'`（默认 `30`）
     - `round?: boolean`（默认 `true`）
     - `variant?: 'beam' | 'marble'`（默认 `'beam'`）
  2. **自动回退机制**：
     - 当 `src` 非空且加载成功时展示真实上传图片；
     - 当 `src` 为空或触发 `@error` 图片加载失败时，自动切换回 `avatarDataUri(resolveAvatarSeed(...))`，**绝不出现破图图标或单调纯灰文字头像**；
     - `src` 变化时自动重置错误状态，支持用户在个人中心上传新头像后立即刷新。
  3. **遵守前端四条红线**：
     - 仅使用 Naive UI `<n-avatar>`；
     - **禁止内联 `style`**（样式用 props 或 scoped CSS）；
     - 类型完整，不引入 `any` 泛滥。

---

### UI1-03：全站核心用户头像位统一接入

- **改动范围**（仅替换既有头像渲染点，不改动无关布局与业务逻辑）：
  1. `web/src/layout/components/Header/index.vue`（顶部导航栏当前登录用户头像）
  2. `web/src/views/org/user/columns.ts`（组织权限 → 用户列表头像列）
  3. `web/src/views/monitor/online/columns.ts`（在线用户监控头像列）
  4. `web/src/views/home/message/list.vue`（站内消息发送人头像，有 `senderAvatar` 或发送人信息时使用，系统图标消息保持原有逻辑）
  5. `web/src/views/home/account/BasicSetting.vue`（个人设置页：若用户未上传自定义头像，在上传框旁展示当前生效的默认几何头像预览，提示“未上传时自动使用专属默认头像”）
- **检查要求**：
  - 保留用户上传自定义头像功能（`FileChooser`）不变；
  - 批量导入用户（或未设 `avatar` 的新建用户）只要有 `username` / `realName` / `id`，在上述页面立即自动展示稳定一致的专属头像；
  - 遵守前端四条红线（禁用内联 `style`，无新增 `console.log`）。

---

### UI1-04：全量验证、构建与证据归档

- **文档同步**：更新 `docs/framework-upgrade/README.md` 中 `UPG-UI1` 状态为 `DONE`。
- **必跑门禁（全部退出码 0，写入 `docs/framework-upgrade/evidence/ui1/2026-12-15_UI1-04.log`）**：
  1. `cd web && pnpm test:unit`（含新增 `boring-avatar.test.ts`，全部 PASS）
  2. `cd web && pnpm typecheck`（0 错误）
  3. `cd web && pnpm build`（0 报错）
  4. `bash scripts/verify.sh --fast --json`（`passed=true`）
  5. `git diff --check`（0 输出）
  6. 确认 `web/package.json` **未新增任何依赖**（仅 `test:unit` 脚本追加 `boring-avatar.test.ts`），`server/` **零改动**。

---

## 2. 完成判据（Definition of Done）

- [x] 零新增 npm / Go 依赖，零后端/数据库迁移改动
- [x] `boringAvatar.ts` 纯函数实现 `beam`/`marble` 两种确定性 SVG 风格，含 XSS 防护与 SVG ID 冲突隔离
- [x] `<UserAvatar />` 统一组件支持真实图片优先 + 空值/加载失败自动回退
- [x] 顶部导航栏、用户列表、在线用户、消息列表、个人设置页已全部接入，导入/未上传用户自动显示一致专属头像
- [x] `pnpm test:unit`、`pnpm typecheck`、`pnpm build`、`verify.sh --fast --json`、`git diff --check` 全绿
- [x] `docs/framework-upgrade/evidence/ui1/2026-12-15_UI1-01.log` ～ `UI1-04.log` 齐全，零 `SKIP`、零未勾选项，未执行 `git commit` / `git push`
