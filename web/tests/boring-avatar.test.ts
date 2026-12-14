import assert from 'node:assert/strict';
import { existsSync, readFileSync } from 'node:fs';
import { fileURLToPath } from 'node:url';
import {
  DEFAULT_AVATAR_PALETTE,
  resolveAvatarSeed,
  generateAvatarSvg,
  avatarDataUri,
  resolveUserAvatarState,
} from '../src/utils/boringAvatar';

// UI1-01: 调色板与种子解析
assert.equal(DEFAULT_AVATAR_PALETTE.length, 5);
assert.equal(new Set(DEFAULT_AVATAR_PALETTE).size, 5);
assert.ok(DEFAULT_AVATAR_PALETTE.every((color) => /^#[0-9a-fA-F]{6}$/.test(color)));

assert.equal(resolveAvatarSeed({ username: ' admin ', realName: '管理员', id: 1 }), 'admin');
assert.equal(resolveAvatarSeed({ username: '   ', realName: ' 张三 ', id: 1 }), '张三');
assert.equal(resolveAvatarSeed({ username: '', realName: '', id: 42 }), '42');
assert.equal(resolveAvatarSeed({ username: ' ', realName: ' ', id: '' }), 'firego');
assert.equal(resolveAvatarSeed({}), 'firego');
assert.equal(resolveAvatarSeed(null), 'firego');

// 确定性：同 seed + 同 options 字节级一致
for (const variant of ['beam', 'marble'] as const) {
  const a = generateAvatarSvg('admin', { variant });
  const b = generateAvatarSvg('admin', { variant });
  assert.equal(a, b);
  assert.ok(a.startsWith('<svg'));
  assert.ok(a.includes('width="40"'));
  assert.ok(a.includes('height="40"'));
  assert.equal(avatarDataUri('admin', { variant }), avatarDataUri('admin', { variant }));
}

// 差异性：常见种子至少产出多种不同 SVG
const seeds = ['admin', 'ameng', 'abai', 'asong', 'user123'];
const beamSvgs = seeds.map((seed) => generateAvatarSvg(seed));
assert.ok(new Set(beamSvgs).size >= 4, `expected distinct beam avatars, got ${new Set(beamSvgs).size}`);
const marbleSvgs = seeds.map((seed) => generateAvatarSvg(seed, { variant: 'marble' }));
assert.ok(new Set(marbleSvgs).size >= 4, `expected distinct marble avatars, got ${new Set(marbleSvgs).size}`);

// 两种 variant 形态不同且含对应结构（beam 含笑脸五官：双目 + 微笑路径 + 明暗对比色）
const beam = generateAvatarSvg('admin', { variant: 'beam' });
const marble = generateAvatarSvg('admin', { variant: 'marble' });
assert.notEqual(beam, marble);
assert.ok(beam.includes('<clipPath'));
assert.ok(beam.includes('viewBox="0 0 36 36"'));
assert.ok(beam.includes('<path d="M'), 'beam avatar must render smiling mouth path');
assert.ok(
  beam.includes('width="1.5" height="2"') && (beam.includes('#000000') || beam.includes('#FFFFFF')),
  'beam avatar must render contrasting eyes'
);
assert.ok(marble.includes('<clipPath'));
assert.ok(marble.includes('<filter'));

// SVG 内部 ID 隔离：不同 seed 的 clipPath/mask/filter ID 互不冲突
const extractIds = (svg: string) => [...svg.matchAll(/\bid="([^"]+)"/g)].map((m) => m[1]);
for (const variant of ['beam', 'marble'] as const) {
  const idsA = extractIds(generateAvatarSvg('admin', { variant }));
  const idsB = extractIds(generateAvatarSvg('ameng', { variant }));
  assert.ok(idsA.length > 0);
  assert.ok(idsB.length > 0);
  for (const id of idsA) assert.ok(!idsB.includes(id), `duplicate SVG id ${id} between seeds`);
  assert.deepEqual(idsA, extractIds(generateAvatarSvg('admin', { variant })));
}

// XSS 防护：特殊字符 seed 不进入 SVG 文本，不产生 script/未转义文本
const evilSeed = `<script>alert(1)</script>"'`;
for (const variant of ['beam', 'marble'] as const) {
  const svg = generateAvatarSvg(evilSeed, { variant });
  const lower = svg.toLowerCase();
  assert.ok(!lower.includes('<script'));
  assert.ok(!lower.includes('alert(1)'));
  assert.ok(!svg.includes(evilSeed));
}
const evilSvg = generateAvatarSvg(evilSeed);
assert.ok(!evilSvg.toLowerCase().includes('<script'));
assert.ok(!evilSvg.includes('alert(1)'));
const evilUri = avatarDataUri(evilSeed);
assert.ok(!evilUri.toLowerCase().includes('<script'));
assert.ok(evilUri.startsWith('data:image/svg+xml;charset=utf-8,'));

// avatarDataUri 合法前缀与可还原内容
const uri = avatarDataUri('user123');
assert.ok(uri.startsWith('data:image/svg+xml;charset=utf-8,'));
assert.equal(decodeURIComponent(uri.slice('data:image/svg+xml;charset=utf-8,'.length)), generateAvatarSvg('user123'));

// 选项：size / colors / square
const customPalette = ['#112233', '#445566', '#778899'];
const custom = generateAvatarSvg('admin', {
  size: 64,
  square: true,
  colors: customPalette,
});
assert.ok(custom.includes('width="64"'));
assert.ok(custom.includes('height="64"'));
assert.equal(
  customPalette.filter((color) => custom.includes(color)).length,
  2,
  'beam avatar should pick distinct background and face colors from custom palette'
);

console.log('PASS boring-avatar: palette/seed/determinism/diversity/id-isolation/xss/data-uri/variants');

// UI1-02: 统一头像状态解析（真实图片优先 + 空值/失败回退默认几何头像）
const customState = resolveUserAvatarState({
  src: ' https://cdn.example.com/avatar.png ',
  username: ' admin ',
  name: '管理员',
  seed: 1,
  variant: 'marble',
});
assert.equal(customState.seed, 'admin');
assert.equal(customState.hasCustomSrc, true);
assert.equal(customState.imageSrc, 'https://cdn.example.com/avatar.png');
assert.equal(customState.fallbackSrc, avatarDataUri('admin', { variant: 'marble' }));

const emptyState = resolveUserAvatarState({ src: '   ', username: '  ', name: '', seed: 42 });
assert.equal(emptyState.seed, '42');
assert.equal(emptyState.hasCustomSrc, false);
assert.equal(emptyState.imageSrc, emptyState.fallbackSrc);
assert.ok(emptyState.imageSrc.startsWith('data:image/svg+xml;charset=utf-8,'));

const failedState = resolveUserAvatarState({
  src: 'https://cdn.example.com/broken.png',
  username: 'ameng',
  failed: true,
});
assert.equal(failedState.hasCustomSrc, true);
assert.equal(failedState.imageSrc, failedState.fallbackSrc);
assert.equal(failedState.fallbackSrc, avatarDataUri('ameng'));

const componentPath = fileURLToPath(
  new URL('../src/components/UserAvatar/index.vue', import.meta.url)
);
assert.ok(existsSync(componentPath), 'UserAvatar component must exist');
const componentSource = readFileSync(componentPath, 'utf8');
assert.ok(componentSource.includes('<n-avatar'), 'component must use Naive UI n-avatar');
assert.ok(!/\bstyle\s*=/.test(componentSource), 'component must not use inline style attributes');
assert.ok(
  componentSource.includes('@error') ||
    componentSource.includes('on-error') ||
    componentSource.includes('onError'),
  'component must handle image error fallback'
);
assert.ok(componentSource.includes('watch('), 'component must reset error state on src change');
assert.ok(componentSource.includes('avatarDataUri'), 'component must render deterministic data URI');
assert.ok(componentSource.includes('resolveAvatarSeed') || componentSource.includes('resolveUserAvatarState'));

const renderPath = fileURLToPath(
  new URL('../src/components/UserAvatar/render.ts', import.meta.url)
);
assert.ok(existsSync(renderPath), 'UserAvatar/render.ts must exist for h() columns');
const renderSource = readFileSync(renderPath, 'utf8');
assert.ok(renderSource.includes('h(UserAvatar'));

console.log('PASS user-avatar: state resolution/fallback/component/render');

// UI1-03: 全站核心用户头像位接入（静态断言）
const readWebSource = (relativePath: string) =>
  readFileSync(fileURLToPath(new URL(relativePath, import.meta.url)), 'utf8');

const headerSource = readWebSource('../src/layout/components/Header/index.vue');
assert.ok(headerSource.includes('UserAvatar'), 'Header must use UserAvatar');
assert.ok(headerSource.includes('userStore.avatar'), 'Header must keep user avatar source');
assert.ok(!headerSource.includes('{{ userStore.realName }}'), 'Header must not fall back to plain text avatar');

const userColumnsSource = readWebSource('../src/views/org/user/columns.ts');
assert.ok(userColumnsSource.includes('UserAvatar'), 'org/user columns must use UserAvatar');
assert.ok(
  userColumnsSource.includes('row.username') && userColumnsSource.includes('row.realName'),
  'org/user columns must pass username/realName as avatar seed context'
);

const onlineColumnsSource = readWebSource('../src/views/monitor/online/columns.ts');
assert.ok(onlineColumnsSource.includes('UserAvatar'), 'monitor/online columns must use UserAvatar');
assert.ok(onlineColumnsSource.includes('row.username'), 'online columns must pass username');

const messageListSource = readWebSource('../src/views/home/message/list.vue');
assert.ok(messageListSource.includes('UserAvatar'), 'message list must use UserAvatar');
assert.ok(messageListSource.includes('n-icon-wrapper'), 'system icon messages must keep original logic');
assert.ok(
  messageListSource.includes('senderAvatar') && messageListSource.includes('createdBy'),
  'message list must use senderAvatar or sender info with system-message fallback'
);

const basicSettingSource = readWebSource('../src/views/home/account/BasicSetting.vue');
assert.ok(basicSettingSource.includes('UserAvatar'), 'BasicSetting must show default avatar preview');
assert.ok(
  basicSettingSource.includes('未上传时自动使用专属默认头像'),
  'BasicSetting must show default-avatar hint'
);
assert.ok(basicSettingSource.includes('FileChooser'), 'BasicSetting must keep FileChooser upload capability');

const utilSource = readWebSource('../src/utils/boringAvatar.ts');
assert.ok(!utilSource.includes('console.log'), 'avatar engine must not use console.log');
assert.ok(!componentSource.includes('console.log'), 'UserAvatar component must not use console.log');
assert.ok(!componentSource.includes('style="') && !componentSource.includes('style={{'));

console.log('PASS user-avatar-integration: header/user-list/online/message/account-setting');
