import { computed, h, ref } from 'vue';
import { NTag, NSwitch, NText } from 'naive-ui';
import { FormSchema } from '@/components/Form';
import { useDictStore } from '@/store/modules/dict';

const dict = useDictStore();

export interface ModulePackageRef {
  id: number;
  name: string;
  code: string;
}

export interface ModuleItem {
  label: string;
  name: string;
  scope: string;
  menuRoot: string;
  repo: string;
  group: number;
  brief: string;
  version: string;
  routePrefix: string;
  enabled: boolean;
  menuId: number;
  menuCount: number;
  packages: ModulePackageRef[];
  tenantCount: number;
  statusLoading?: boolean;
}

export const schemas = ref<FormSchema[]>([
  {
    field: 'name',
    component: 'NInput',
    label: '模块',
    componentProps: {
      placeholder: '名称、编码或简介',
      clearable: true,
    },
  },
  {
    field: 'group',
    component: 'NSelect',
    label: '分类',
    componentProps: {
      placeholder: '全部分类',
      clearable: true,
      options: computed(() => dict.getOptionUnRef('addonsGroupOptions') ?? []),
    },
  },
  {
    field: 'scope',
    component: 'NSelect',
    label: '归属域',
    componentProps: {
      placeholder: '全部归属域',
      clearable: true,
      options: computed(() => dict.getOptionUnRef('moduleScopeOptions') ?? []),
    },
  },
  {
    field: 'enabled',
    component: 'NSelect',
    label: '运行状态',
    componentProps: {
      placeholder: '全部状态',
      clearable: true,
      options: computed(() =>
        (dict.getOptionUnRef('addonsRuntimeStatus') ?? []).map((option) => ({
          ...option,
          value: option.value === 3 ? 2 : option.value,
        }))
      ),
    },
  },
]);

interface ColumnActions {
  canStatus: () => boolean;
  onStatus: (row: ModuleItem, enabled: boolean) => void;
  onPackage: () => void;
}

export function createColumns(actions: ColumnActions) {
  return [
    {
      title: '模块名称 / 编码',
      key: 'name',
      width: 180,
      render(row: ModuleItem) {
        return h('div', { class: 'module-name' }, [
          h('div', { class: 'module-name__label' }, row.label),
          h('div', { class: 'module-name__code' }, row.name),
        ]);
      },
    },
    { title: '版本', key: 'version', width: 100 },
    {
      title: '分类',
      key: 'group',
      width: 110,
      render(row: ModuleItem) {
        return h(
          NTag,
          { size: 'small', type: 'info', bordered: false },
          { default: () => dict.getLabel('addonsGroupOptions', row.group) }
        );
      },
    },
    {
      title: '归属域',
      key: 'scope',
      width: 110,
      render(row: ModuleItem) {
        return h(
          NTag,
          { size: 'small', type: dict.getType('moduleScopeOptions', row.scope), bordered: false },
          { default: () => dict.getLabel('moduleScopeOptions', row.scope) }
        );
      },
    },
    {
      title: '路由前缀',
      key: 'routePrefix',
      width: 160,
      render(row: ModuleItem) {
        return h(NText, { code: true }, { default: () => row.routePrefix });
      },
    },
    {
      title: '已纳入套餐',
      key: 'packages',
      width: 190,
      render(row: ModuleItem) {
        if (!row.packages?.length) {
          return h(NText, { depth: 3 }, { default: () => '未纳入' });
        }
        return h(
          'div',
          { class: 'module-tags' },
          row.packages.map((pkg) =>
            h(
              NTag,
              {
                key: pkg.id,
                size: 'small',
                type: 'primary',
                class: 'module-tag--clickable',
                onClick: actions.onPackage,
              },
              { default: () => pkg.name }
            )
          )
        );
      },
    },
    { title: '覆盖租户数', key: 'tenantCount', width: 110 },
    { title: '简介', key: 'brief', width: 220, ellipsis: { tooltip: true } },
    {
      title: '运行状态',
      key: 'enabled',
      width: 110,
      fixed: 'right',
      render(row: ModuleItem) {
        return h(NSwitch, {
          value: row.enabled,
          loading: row.statusLoading,
          disabled: !actions.canStatus(),
          'onUpdate:value': (enabled: boolean) => actions.onStatus(row, enabled),
        });
      },
    },
  ];
}

export function loadOptions() {
  dict.loadOptions(['addonsGroupOptions', 'moduleScopeOptions', 'addonsRuntimeStatus']);
}
