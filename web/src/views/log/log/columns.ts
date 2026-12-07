import { h } from 'vue';
import Column from './components/Column.vue';

export const columns = [
  {
    title: '记录ID',
    key: 'id',
    width: 100,
  },
  {
    title: '访客',
    key: 'name',
    width: 180,
    render(row) {
      return h(Column, {
        state: row,
        column: 'visitor',
      });
    },
  },
  {
    title: '请求接口',
    key: 'name',
    width: 260,
    render(row) {
      return h(Column, {
        state: row,
        column: 'request',
      });
    },
  },
  {
    title: '接口响应',
    key: 'name',
    width: 260,
    render(row) {
      return h(Column, {
        state: row,
        column: 'response',
      });
    },
  },
  {
    title: '代管租户',
    key: 'viewTenantId',
    width: 110,
    render(row) {
      // G-08：平台超管代管某租户期间的操作，这里标出目标租户，便于跨租户回溯。
      // 非代管操作显示占位符，避免与「租户ID」列混淆。
      return h('span', {}, row.viewTenantId > 0 ? `代管 #${row.viewTenantId}` : '—');
    },
  },
  {
    title: '访问时间',
    key: 'createdAt',
    width: 180,
  },
];
