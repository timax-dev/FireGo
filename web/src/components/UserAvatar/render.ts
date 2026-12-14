import { h, type VNode } from 'vue';
import UserAvatar from './index.vue';
import type { AvatarVariant } from '@/utils/boringAvatar';

export interface UserAvatarRenderOptions {
  src?: string | null;
  username?: string | number | null;
  name?: string | null;
  seed?: string | number | null;
  size?: number | 'small' | 'medium' | 'large';
  round?: boolean;
  variant?: AvatarVariant;
}

/** 供 columns.ts 等纯 TS `h()` 渲染函数复用的统一头像 VNode 工厂。 */
export function renderUserAvatar(options: UserAvatarRenderOptions = {}): VNode {
  return h(UserAvatar, {
    src: options.src ?? '',
    username: options.username == null ? '' : String(options.username),
    name: options.name ?? '',
    seed: options.seed ?? undefined,
    size: options.size ?? 'small',
    round: options.round ?? true,
    variant: options.variant ?? 'beam',
  });
}
