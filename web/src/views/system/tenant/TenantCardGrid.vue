<template>
  <div class="tenant-cards">
    <n-grid cols="1 s:1 m:2 l:2 xl:3 2xl:3" responsive="screen" :x-gap="14" :y-gap="14">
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

          <div class="tenant-card__grid">
            <div class="tenant-card__cell">
              <span class="tenant-card__cell-label">已开通模块</span>
              <div class="tenant-card__cell-value">
                <template v-if="item.moduleNames && item.moduleNames.length">
                  <div class="tenant-card__modules">
                    <n-tag
                      v-for="name in item.moduleNames"
                      :key="name"
                      size="tiny"
                      :bordered="false"
                      type="info"
                    >
                      {{ name }}
                    </n-tag>
                    <span class="tenant-card__menu-count">{{ item.menuCount ?? 0 }} 项菜单</span>
                  </div>
                </template>
                <span v-else class="tenant-card__muted">
                  0 个模块 · {{ item.menuCount ?? 0 }} 项菜单
                </span>
              </div>
            </div>

            <div class="tenant-card__cell">
              <span class="tenant-card__cell-label">到期状态</span>
              <div class="tenant-card__cell-value">
                <n-tag
                  size="tiny"
                  :bordered="false"
                  :type="expireInfo(item).type"
                  :title="expireInfo(item).title"
                  class="tenant-card__expire-tag"
                >
                  {{ expireInfo(item).text }}
                </n-tag>
              </div>
            </div>

            <div class="tenant-card__cell">
              <span class="tenant-card__cell-label">成员数</span>
              <div class="tenant-card__cell-value">
                {{ item.memberCount ?? 0 }} / {{ item.memberLimit && item.memberLimit > 0 ? item.memberLimit : '不限' }}
              </div>
            </div>

            <div class="tenant-card__cell">
              <span class="tenant-card__cell-label">角色数</span>
              <div class="tenant-card__cell-value">{{ item.roleCount ?? 0 }}</div>
            </div>

            <div class="tenant-card__cell">
              <span class="tenant-card__cell-label">独立域名</span>
              <div class="tenant-card__cell-value tenant-card__ellipsis" :title="item.domain || ''">
                {{ item.domain || '—' }}
              </div>
            </div>

            <div class="tenant-card__cell">
              <span class="tenant-card__cell-label">创建时间</span>
              <div
                class="tenant-card__cell-value tenant-card__ellipsis"
                :title="item.createdAt || ''"
              >
                {{ shortDate(item.createdAt) }}
              </div>
            </div>
          </div>

          <template #footer>
            <div class="tenant-card__actions">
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
                v-if="hasPermission(['/tenant/auth/get'])"
                size="small"
                type="primary"
                secondary
                @click="emit('auth', item)"
              >
                功能授权
              </n-button>
              <n-button
                v-if="hasPermission(['/tenant/member/list'])"
                size="small"
                type="info"
                secondary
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
              <n-button
                v-if="hasPermission(['/tenant/edit'])"
                size="small"
                tertiary
                @click="emit('edit', item)"
              >
                编辑
              </n-button>
              <n-button
                v-if="hasPermission(['/tenant/renew'])"
                size="small"
                tertiary
                @click="emit('renew', item)"
              >
                续期
              </n-button>
              <n-button
                v-if="hasPermission(['/tenant/status'])"
                size="small"
                :type="item.status === TenantStatusEnum.Enabled ? 'warning' : 'success'"
                tertiary
                @click="emit('toggleStatus', item)"
              >
                {{ item.status === TenantStatusEnum.Enabled ? '停用' : '启用' }}
              </n-button>
              <n-button
                v-if="hasPermission(['/tenant/delete'])"
                size="small"
                type="error"
                tertiary
                @click="emit('delete', item)"
              >
                删除
              </n-button>
            </div>
          </template>
        </n-card>
      </n-grid-item>
    </n-grid>
    <n-empty v-if="!data || !data.length" description="暂无租户数据" class="tenant-cards__empty" />
  </div>
</template>

<script lang="ts" setup>
  import { useDictStore } from '@/store/modules/dict';
  import { usePermission } from '@/hooks/web/usePermission';
  import { useUserStore } from '@/store/modules/user';
  import { TENANT_STATUS_DICT, TenantStatusEnum } from '@/enums/tenantEnum';
  import type { State } from './model';

  withDefaults(
    defineProps<{
      data?: State[];
    }>(),
    { data: () => [] },
  );

  const emit = defineEmits<{
    (e: 'enter', record: any): void;
    (e: 'auth', record: any): void;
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

  function parseDateMs(value?: string | null): number {
    if (!value) return Number.NaN;
    const raw = String(value).trim();
    const normalized = raw.includes('T') ? raw : raw.replace(/-/g, '/');
    return new Date(normalized).getTime();
  }

  function shortYmd(value?: string | null): string {
    if (!value) return '—';
    const text = String(value).trim();
    return text.length >= 10 ? text.slice(0, 10) : text;
  }

  function expireInfo(
    item: State,
  ): { text: string; title: string; type: 'success' | 'error' | 'default' } {
    if (!item.expireAt) {
      return { text: '长期有效', title: '长期有效', type: 'success' };
    }
    const ts = parseDateMs(item.expireAt);
    const expired = Number.isFinite(ts) && ts < Date.now();
    const day = shortYmd(item.expireAt);
    if (expired) {
      return {
        text: `${day}（已到期）`,
        title: `${item.expireAt}（已到期）`,
        type: 'error',
      };
    }
    return { text: day, title: String(item.expireAt), type: 'default' };
  }

  function shortDate(value?: string) {
    if (!value) return '—';
    const text = String(value);
    return text.length >= 16 ? text.slice(0, 16) : text;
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
      padding-top: 10px;
      padding-bottom: 10px;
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

    &__grid {
      display: grid;
      grid-template-columns: repeat(2, minmax(0, 1fr));
      gap: 8px 14px;
    }

    &__cell {
      display: flex;
      flex-direction: column;
      gap: 3px;
      min-width: 0;
    }

    &__cell-label {
      font-size: 12px;
      color: #8c8c8c;
      line-height: 16px;
    }

    &__cell-value {
      font-size: 13px;
      min-height: 24px;
      line-height: 20px;
      display: flex;
      align-items: center;
      min-width: 0;
    }

    &__modules {
      display: flex;
      align-items: center;
      flex-wrap: wrap;
      gap: 4px;
    }

    &__menu-count {
      font-size: 12px;
      color: #8c8c8c;
      margin-left: 2px;
    }

    &__muted {
      color: #999;
    }

    &__expire-tag {
      max-width: 100%;

      :deep(.n-tag__content) {
        overflow: hidden;
        text-overflow: ellipsis;
        white-space: nowrap;
      }
    }

    &__ellipsis {
      display: block;
      overflow: hidden;
      text-overflow: ellipsis;
      white-space: nowrap;
      line-height: 24px;
    }

    &__actions {
      display: flex;
      flex-wrap: wrap;
      align-items: center;
      gap: 6px;
    }
  }
</style>
