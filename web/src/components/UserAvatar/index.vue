<template>
  <n-avatar
    class="user-avatar"
    :src="displaySrc"
    :size="size"
    :round="round"
    :bordered="false"
    @error="handleError"
  >
    <template #fallback>
      <img class="user-avatar__fallback" :src="fallbackSrc" alt="" />
    </template>
  </n-avatar>
</template>

<script lang="ts" setup>
  import { computed, ref, watch } from 'vue';
  import { avatarDataUri, resolveAvatarSeed, type AvatarVariant } from '@/utils/boringAvatar';

  export interface Props {
    /** 用户自定义上传头像 URL，为空时自动走默认几何头像 */
    src?: string;
    /** 显示名或 realName */
    name?: string;
    /** 登录名，优先作为确定性哈希种子 */
    username?: string;
    /** 显式种子，如用户 ID */
    seed?: string | number;
    /** 头像尺寸，默认 30 */
    size?: number | 'small' | 'medium' | 'large';
    /** 是否圆形，默认 true */
    round?: boolean;
    /** 默认几何头像风格，默认 beam */
    variant?: AvatarVariant;
  }

  const props = withDefaults(defineProps<Props>(), {
    src: '',
    name: '',
    username: '',
    seed: undefined,
    size: 30,
    round: true,
    variant: 'beam',
  });

  const loadFailed = ref(false);

  // src 变化时重置错误状态，支持上传新头像后立即刷新。
  watch(
    () => props.src,
    () => {
      loadFailed.value = false;
    }
  );

  const seedValue = computed(() =>
    resolveAvatarSeed({
      username: props.username,
      realName: props.name,
      id: props.seed,
    })
  );

  const fallbackSrc = computed(() =>
    avatarDataUri(seedValue.value, { variant: props.variant })
  );

  const customSrc = computed(() => (typeof props.src === 'string' ? props.src.trim() : ''));

  const displaySrc = computed(() =>
    customSrc.value !== '' && !loadFailed.value ? customSrc.value : fallbackSrc.value
  );

  function handleError() {
    loadFailed.value = true;
  }
</script>

<style scoped>
  .user-avatar {
    display: inline-flex;
  }

  .user-avatar__fallback {
    width: 100%;
    height: 100%;
    object-fit: cover;
  }
</style>
