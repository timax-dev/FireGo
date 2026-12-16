<template>
  <div class="tenant-cards">
    <n-grid cols="1 s:1 m:2 l:3 xl:4" responsive="screen" :x-gap="14" :y-gap="14">
      <n-grid-item v-for="item in data" :key="item.id">
        <n-card size="small" :bordered="true" class="tenant-card">
          <template #header>
            <div class="tenant-card__header">
              <div class="tenant-card__identity">
                <span class="tenant-card__name" :title="item.name">{{ item.name }}</span>
                <span class="tenant-card__code">{{ item.code }}</span>
              </div>
              <n-tag
                size="small"
                :bordered="false"
                :type="item.status === TenantStatusEnum.Enabled ? 'success' : 'error'"
              >
                {{ dict.getLabel(TENANT_STATUS_DICT, item.status) }}
              </n-tag>
            </div>
          </template>

          <div class="tenant-card__metrics">
            <div class="tenant-card__metric">
              <span class="tenant-card__metric-label">套餐</span>
              <span class="tenant-card__metric-value">
                {{ item.packageName || (item.packageId > 0 ? '#' + item.packageId : '—') }}
              </span>
            </div>
            <div class="tenant-card__metric">
              <span class="tenant-card__metric-label">成员数</span>
              <span class="tenant-card__metric-value">{{ item.memberCount ?? 0 }}</span>
            </div>
            <div class="tenant-card__metric">
              <span class="tenant-card__metric-label">角色数</span>
              <span class="tenant-card__metric-value">{{ item.roleCount ?? 0 }}</span>
            </div>
            <div class="tenant-card__metric">
              <span class="tenant-card__metric-label">到期状态</span>
              <span class="tenant-card__metric-value">
                <n-tag size="tiny" :bordered="false" :type="expireInfo(item).type">
                  {{ expireInfo(item).text }}
                </n-tag>
              </span>
            </div>
            <div class="tenant-card__metric">
              <span class="tenant-card__metric-label">独立域名</span>
              <span class="tenant-card__metric-value">{{ item.domain || '—' }}</span>
            </div>
            <div class="tenant-card__metric">
              <span class="tenant-card__metric-label">创建时间</span>
              <span class="tenant-card__metric-value">{{ item.createdAt || '—' }}</span>
            </div>
          </div>

          <template #footer>
            <div class="tenant-card__footer">
              <n-button
                v-if="hasPermission(['/tenant/handoff'])"
                size="small"
                type="primary"
                :disabled="
                  !(userStore.isPlatformView || userStore.isImpersonating) ||
                  item.status !== TenantStatusEnum.Enabled
                "
                @click="emit('enter', item)"
              >
                进入租户
              </n-button>
              <n-button
                v-if="hasPermission(['/tenant/member/list'])"
                size="small"
                type="info"
                @click="emit('members', item)"
              >
                用户管理
              </n-button>
              <n-button
                v-if="hasPermission(['/tenant/role/list'])"
                size="small"
                type="default"
                @click="emit('roles', item)"
              >
                角色管理
              </n-button>
              <n-dropdown
                v-if="moreOptions(item).length"
                trigger="hover"
                :options="moreOptions(item)"
                @select="(key) => onMoreSelect(item, String(key))"
              >
                <n-button size="small" type="default" icon-placement="right">
                  <div class="tenant-card__more">
                    <span>更多</span>
                    <n-icon size="14" class="tenant-card__more-icon">
                      <DownOutlined />
                    </n-icon>
                  </div>
                </n-button>
              </n-dropdown>
            </div>
          </template>
        </n-card>
      </n-grid-item>
    </n-grid>
    <n-empty v-if="!data || !data.length" description="暂无租户数据" class="tenant-cards__empty" />
  </div>
</template>

<script lang="ts" setup>
  import { DownOutlined } from '@vicons/antd';
  import { useDictStore } from '@/store/modules/dict';
  import { usePermission } from '@/hooks/web/usePermission';
  import { useUserStore } from '@/store/modules/user';
  import { TENANT_STATUS_DICT, TenantStatusEnum } from '@/enums/tenantEnum';
  import type { State } from './model';

  withDefaults(
    defineProps<{
      data?: State[];
    }>(),
    { data: () => [] }
  );

  const emit = defineEmits<{
    (e: 'enter', record: any): void;
    (e: 'members', record: any): void;
    (e: 'roles', record: any): void;
    (e: 'edit', record: any): void;
    (e: 'renew', record: any): void;
    (e: 'toggleStatus', record: any): void;
    (e: 'delete', record: any): void;
  }>();

  const dict = useDictStore();
  const { hasPermission } = usePermission();
  const userStore = useUserStore();

  function expireInfo(item: State) {
    if (!item.expireAt) {
      return { text: '长期有效', type: 'success' };
    }
    const expired = new Date(item.expireAt).getTime() < Date.now();
    if (expired) {
      return { text: `${item.expireAt}（已到期）`, type: 'error' };
    }
    return { text: item.expireAt, type: 'default' };
  }

  function moreOptions(item: State) {
    const options: Array<{ label: string; key: string }> = [];
    if (hasPermission(['/tenant/edit'])) options.push({ label: '编辑', key: 'edit' });
    if (hasPermission(['/tenant/renew'])) options.push({ label: '续期', key: 'renew' });
    if (hasPermission(['/tenant/status'])) {
      options.push({
        label: item.status === TenantStatusEnum.Enabled ? '停用' : '启用',
        key: 'toggleStatus',
      });
    }
    if (hasPermission(['/tenant/delete'])) options.push({ label: '删除', key: 'delete' });
    return options;
  }

  function onMoreSelect(item: State, key: string) {
    if (key === 'edit') emit('edit', item);
    else if (key === 'renew') emit('renew', item);
    else if (key === 'toggleStatus') emit('toggleStatus', item);
    else if (key === 'delete') emit('delete', item);
  }
</script>

<style lang="less" scoped>
  .tenant-cards {
    padding: 4px 0 12px;

    &__empty {
      padding: 40px 0;
    }
  }

  .tenant-card {
    height: 100%;

    :deep(.n-card__content) {
      padding-top: 8px;
      padding-bottom: 8px;
    }

    :deep(.n-card-header) {
      padding-top: 10px;
      padding-bottom: 10px;
    }

    :deep(.n-card__footer) {
      padding-top: 8px;
      padding-bottom: 10px;
    }

    &__header {
      display: flex;
      align-items: flex-start;
      justify-content: space-between;
      gap: 8px;
      width: 100%;
    }

    &__identity {
      display: flex;
      flex-direction: column;
      min-width: 0;
    }

    &__name {
      font-size: 15px;
      font-weight: 600;
      overflow: hidden;
      text-overflow: ellipsis;
      white-space: nowrap;
    }

    &__code {
      font-size: 12px;
      color: #999;
    }

    &__metrics {
      display: flex;
      flex-direction: column;
      gap: 6px;
    }

    &__metric {
      display: flex;
      align-items: center;
      justify-content: space-between;
      gap: 8px;
      font-size: 13px;
    }

    &__metric-label {
      color: #888;
      flex: 0 0 auto;
    }

    &__metric-value {
      flex: 1 1 auto;
      text-align: right;
      overflow: hidden;
      text-overflow: ellipsis;
      white-space: nowrap;
    }

    &__footer {
      display: flex;
      flex-wrap: wrap;
      gap: 8px;
    }

    &__more {
      display: flex;
      align-items: center;
    }

    &__more-icon {
      margin-left: 4px;
    }
  }
</style>
