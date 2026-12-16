// DP3-02 前端系统配置双面分流 helper 单测
import assert from 'node:assert/strict';

const cfg = await import('../src/views/system/config/planeConfig');

// T1 visibleConfigTabs：平台面 10 项、租户面 2 项（key=1 基本设置 + key=2 菜单与外观）
{
  const platform = cfg.visibleConfigTabs(true);
  const tenant = cfg.visibleConfigTabs(false);
  assert.equal(platform.length, 10, '平台面必须 10 个 Tab');
  assert.equal(tenant.length, 2, '租户面必须 2 个 Tab');
  assert.deepEqual(
    tenant.map((t) => t.key),
    [1, 2],
    '租户面 Tab 必须为 基本设置 + 菜单与外观',
  );
  const platformKeys = platform.map((t) => t.key).sort((a, b) => a - b);
  assert.deepEqual(platformKeys, [1, 2, 4, 5, 6, 7, 8, 9, 10, 11], '平台面 10 Tab 键集合固定');
  // 双向隔离：租户面不得包含任何平台专属 key（4..11）
  const platformOnlyKeys = [4, 5, 6, 7, 8, 9, 10, 11];
  for (const key of platformOnlyKeys) {
    assert.ok(!tenant.some((t) => t.key === key), `租户面不应出现 key=${key}`);
  }
}

// T2 normalizeConfigTab：租户面 URL ?type=10 → 1；平台面 ?type=10 → 10
{
  assert.equal(cfg.normalizeConfigTab('10', false), 1, '租户面 ?type=10 必须回落 1');
  assert.equal(cfg.normalizeConfigTab(10, false), 1, '租户面数字 10 必须回落 1');
  assert.equal(cfg.normalizeConfigTab('4', false), 1, '租户面 ?type=4（邮件）必须回落 1');
  assert.equal(cfg.normalizeConfigTab(undefined, false), 1, '租户面空值回落 1');
  assert.equal(cfg.normalizeConfigTab('1', false), 1, '租户面 1 保持 1');
  assert.equal(cfg.normalizeConfigTab('2', false), 2, '租户面 2（菜单与外观）放行');
  assert.equal(cfg.normalizeConfigTab(2, false), 2, '租户面数字 2 放行');
  assert.equal(cfg.normalizeConfigTab('3', false), 1, '租户面 ?type=3 回落 1');
  assert.equal(cfg.normalizeConfigTab('4', false), 1, '租户面 ?type=4（邮件）仍回落 1');
  assert.equal(cfg.normalizeConfigTab('10', true), 10, '平台面 ?type=10 保持 10');
  assert.equal(cfg.normalizeConfigTab('99', true), 1, '平台面非法值回落 1');
  assert.equal(cfg.normalizeConfigTab(undefined, true), 1, '平台面空值回落 1');
}

// T3 buildBasicConfigPayload：租户面仅 5 个白名单键；平台面剔除死字段
{
  const form = {
    basicName: 'T-Name',
    basicLogo: '/logo.png',
    basicDomain: 'https://evil.example.com',
    basicWsAddr: 'wss://evil.example.com',
    basicSystemOpen: true,
    basicCloseText: 'close',
    basicIcpCode: 'ICP-1',
    basicCopyright: '©T',
    basicLoginCode: 1, // 死字段
    basicRegisterSwitch: 1, // 死字段
    basicCaptchaSwitch: 1, // 死字段
  };
  const tenantPayload = cfg.buildBasicConfigPayload(form, false);
  assert.deepEqual(
    Object.keys(tenantPayload).sort(),
    ['basicCloseText', 'basicCopyright', 'basicIcpCode', 'basicLogo', 'basicName'],
    '租户面 payload 必须恰好 5 个白名单键',
  );
  for (const banned of [
    'basicDomain',
    'basicWsAddr',
    'basicSystemOpen',
    'basicLoginCode',
    'basicRegisterSwitch',
    'basicCaptchaSwitch',
  ]) {
    assert.ok(!(banned in tenantPayload), `租户面 payload 不得含 ${banned}`);
  }

  const platformPayload = cfg.buildBasicConfigPayload(form, true);
  assert.ok('basicDomain' in platformPayload, '平台面必须含 basicDomain');
  assert.ok('basicWsAddr' in platformPayload, '平台面必须含 basicWsAddr');
  assert.ok('basicSystemOpen' in platformPayload, '平台面必须含 basicSystemOpen');
  assert.ok('basicName' in platformPayload && 'basicLogo' in platformPayload);
  for (const dead of ['basicLoginCode', 'basicRegisterSwitch', 'basicCaptchaSwitch']) {
    assert.ok(!(dead in platformPayload), `平台面 payload 不得含死字段 ${dead}`);
  }
}

// T4 isPlatformOnlyBasicKey 与 TENANT_OVERRIDABLE_BASIC_KEYS 双向一致
{
  for (const key of cfg.TENANT_OVERRIDABLE_BASIC_KEYS) {
    assert.ok(!cfg.isPlatformOnlyBasicKey(key), `白名单键 ${key} 不应被标为平台运维项`);
  }
  for (const key of cfg.PLATFORM_ONLY_BASIC_KEYS) {
    assert.ok(cfg.isPlatformOnlyBasicKey(key), `${key} 必须被识别为平台运维项`);
  }
}

console.log('PASS plane-config: tenant basic+theme tabs + URL fallback + payload whitelist');
