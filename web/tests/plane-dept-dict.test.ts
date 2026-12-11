// DP3-04 部门/字典租户面体验收口单测
import assert from 'node:assert/strict';

const dept = await import('../src/views/org/dept/planeDept');

const OPTIONS = [
  { value: 'company', label: '公司' },
  { value: 'tenant', label: '租户' },
  { value: 'department', label: '部门' },
];

// T1 部门类型过滤：租户面剔除 company
{
  const tenant = dept.filterDeptTypeOptions(OPTIONS, false);
  assert.ok(!tenant.some((o) => o.value === 'company'), '租户面不应出现 company');
  assert.equal(tenant.length, 2);
  const platform = dept.filterDeptTypeOptions(OPTIONS, true);
  assert.equal(platform.length, 3, '平台面保留全部类型');
  assert.ok(platform.some((o) => o.value === 'company'));
}

// T2 默认部门类型：平台 company，租户取过滤后首个非 company 选项
{
  assert.equal(dept.defaultDeptType(true, OPTIONS), 'company');
  const defTenant = dept.defaultDeptType(false, OPTIONS);
  assert.notEqual(defTenant, 'company');
  assert.equal(defTenant, 'tenant'); // OPTIONS 里 tenant 在非 company 中排第一
  // 没有 tenant 选项时回退 department
  const noTenant = [
    { value: 'company', label: '公司' },
    { value: 'department', label: '部门' },
  ];
  assert.equal(dept.defaultDeptType(false, noTenant), 'department');
  // 空数组回退 department
  assert.equal(dept.defaultDeptType(false, []), 'department');
}

// T3 字典可写判定：平台面可写 tenantId=0；租户面 tenantId=0 只读、tenantId>0 可写
{
  assert.equal(dept.canEditDict(0, true), true, '平台面可编辑平台默认字典');
  assert.equal(dept.canEditDict(8, true), true, '平台面可编辑租户字典');
  assert.equal(dept.canEditDict(0, false), false, '租户面平台默认字典只读');
  assert.equal(dept.canEditDict(8, false), true, '租户面本租户字典可编辑');
}

// T4 字典只读标签：租户面 tenantId=0 显示「平台默认（只读）」，其余情况为空
{
  assert.equal(dept.dictReadonlyBadge(0, false), '平台默认（只读）');
  assert.equal(dept.dictReadonlyBadge(8, false), '');
  assert.equal(dept.dictReadonlyBadge(0, true), '');
  assert.equal(dept.dictReadonlyBadge(8, true), '');
}

console.log('PASS plane-dept-dict: dept company filter + dict readonly badge');
