// 部门/字典双面分流 helper（DP3-04，Goal FG-UPG-DP3-2026Q4）
//
// 规则：
//   - 部门类型单选：租户面过滤掉 value='company'，且默认类型必须是合法租户类型；
//   - 字典类型/字典数据：tenantId=0 平台默认项租户面只读，禁止直接编辑/删除。

export interface DictOption {
  value: string;
  label: string;
}

/** 部门类型选项按面过滤：租户面剔除 company */
export function filterDeptTypeOptions(options: DictOption[], isPlatform: boolean): DictOption[] {
  if (isPlatform) return options;
  return options.filter((opt) => opt.value !== 'company');
}

/** 计算部门新建时的默认 type：
 *  - 平台面：默认 company（保持原行为）；
 *  - 租户面：默认过滤后的第一个非 company 选项（通常为 department），无任何合法选项时回退 'department'。
 */
export function defaultDeptType(isPlatform: boolean, options: DictOption[]): string {
  if (isPlatform) return 'company';
  const first = filterDeptTypeOptions(options, false)[0];
  return first?.value ?? 'department';
}

/** 字典可写判定：平台面全部可写；租户面 tenantId=0 只读，tenantId>0 可写 */
export function canEditDict(tenantId: number, isPlatform: boolean): boolean {
  if (isPlatform) return true;
  return tenantId > 0;
}

/** 字典只读来源标签：租户面平台默认项显示「平台默认（只读）」 */
export function dictReadonlyBadge(tenantId: number, isPlatform: boolean): string {
  if (isPlatform) return '';
  return tenantId === 0 ? '平台默认（只读）' : '';
}
