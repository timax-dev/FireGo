// 租户相关枚举
// 与后端 server/internal/consts/tenant.go 及代码注册字典 `tenantStatus` 对齐。
// 注意：租户（tenant）与部门类型（deptType）是两个独立维度，勿与 deptEnum 混用。

// 租户状态
export enum TenantStatusEnum {
  // 启用
  Enabled = 1,

  // 停用
  Disabled = 2,
}

// 平台租户ID：平台用户与平台数据固定为 0，非平台用户必大于 0
export const PLATFORM_TENANT_ID = 0;

// 字典类型名（后端 dict.RegisterEnums 注册，前端经 useDictStore 加载）
export const TENANT_STATUS_DICT = 'tenantStatus';