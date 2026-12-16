<template>
  <div>
    <n-alert v-if="!isPlatform" type="info" class="plane-tip" :bordered="false">
      当前为租户工作区，支持自定义本租户的站点品牌展示，以及本租户全局默认菜单/外观配置（个人配置优先，未自定义的成员自动继承）；邮件、短信、支付、存储、登录等基础设施由平台统一配置。
    </n-alert>
    <n-grid cols="24 300:1 600:24" :x-gap="12">
      <n-grid-item v-if="typeTabList.length > 1" span="6">
        <n-card :bordered="false" size="small" class="proCard">
          <n-thing
            class="thing-cell"
            v-for="item in typeTabList"
            :key="item.key"
            :class="{ 'thing-cell-on': type === item.key }"
            @click="switchType(item)"
          >
            <template #header>{{ item.name }}</template>
            <template #description>{{ item.desc }}</template>
          </n-thing>
        </n-card>
      </n-grid-item>
      <n-grid-item :span="typeTabList.length > 1 ? 18 : 24">
        <n-card :bordered="false" size="small" :title="typeTitle" class="proCard">
          <BasicSetting v-if="type === 1" />
          <ThemeSetting v-if="type === 2" />
          <RevealSetting v-if="type === 3" />
          <EmailSetting v-if="type === 4" />
          <SmsSetting v-if="type === 5" />
          <LoginSetting v-if="type === 6" />
          <CashSetting v-if="type === 7" />
          <UploadSetting v-if="type === 8" />
          <GeoSetting v-if="type === 9" />
          <PaySetting v-if="type === 10" />
          <WechatSetting v-if="type === 11" />
        </n-card>
      </n-grid-item>
    </n-grid>
  </div>
</template>
<script lang="ts">
  import { defineAsyncComponent, defineComponent, reactive, toRefs, onMounted } from 'vue';
  import { useRouter } from 'vue-router';
  import { pushHashRouterParameter } from '@/utils/urlUtils';
  import { getAppPlane } from '@/utils/plane';
  import { visibleConfigTabs, normalizeConfigTab } from './planeConfig';
  /** 异步加载的组件，用到的时候再加载组件 */
  const BasicSetting = defineAsyncComponent(() => {
      return import('./BasicSetting.vue');
    }),
    RevealSetting = defineAsyncComponent(() => {
      return import('./RevealSetting.vue');
    }),
    EmailSetting = defineAsyncComponent(() => {
      return import('./EmailSetting.vue');
    }),
    ThemeSetting = defineAsyncComponent(() => {
      return import('./ThemeSetting.vue');
    }),
    CashSetting = defineAsyncComponent(() => {
      return import('./CashSetting.vue');
    }),
    UploadSetting = defineAsyncComponent(() => {
      return import('./UploadSetting.vue');
    }),
    GeoSetting = defineAsyncComponent(() => {
      return import('./GeoSetting.vue');
    }),
    SmsSetting = defineAsyncComponent(() => {
      return import('./SmsSetting.vue');
    }),
    PaySetting = defineAsyncComponent(() => {
      return import('./PaySetting.vue');
    }),
    WechatSetting = defineAsyncComponent(() => {
      return import('./WechatSetting.vue');
    }),
    LoginSetting = defineAsyncComponent(() => {
      return import('./LoginSetting.vue');
    });
  export default defineComponent({
    components: {
      BasicSetting,
      RevealSetting,
      EmailSetting,
      ThemeSetting,
      CashSetting,
      UploadSetting,
      GeoSetting,
      SmsSetting,
      PaySetting,
      WechatSetting,
      LoginSetting,
    },
    setup() {
      const router = useRouter();
      const isPlatform = getAppPlane() === 'platform';
      const state = reactive({
        type: 1,
        typeTitle: '基本设置',
      });
      const typeTabList = visibleConfigTabs(isPlatform);

      function switchType(e) {
        state.type = e.key;
        state.typeTitle = e.name;
        pushHashRouterParameter(window.location.href, 'type', e.key);
      }

      function setDefaultOption() {
        const raw = router.currentRoute.value.query.type as unknown as number | string | undefined;
        const normalized = normalizeConfigTab(raw, isPlatform);
        const target = typeTabList.find((tab) => tab.key === normalized) ?? typeTabList[0];
        state.type = target.key;
        state.typeTitle = target.name;
        // 租户面 URL 强跳 ?type=4..11 时主动把 URL 改写回 type=1，且不发起任何分组请求
        if (String(raw ?? '') !== String(target.key)) {
          pushHashRouterParameter(window.location.href, 'type', target.key);
        }
      }

      onMounted(() => {
        setDefaultOption();
      });

      return {
        ...toRefs(state),
        switchType,
        typeTabList,
        isPlatform,
      };
    },
  });
</script>
<style lang="less" scoped>
  .thing-cell {
    margin: 0 -16px 10px;
    padding: 5px 16px;

    &:hover {
      background: #f3f3f3;
      cursor: pointer;
    }
  }

  .thing-cell-on {
    background: #f0faff;
    color: #2d8cf0;

    ::v-deep(.n-thing-main .n-thing-header .n-thing-header__title) {
      color: #2d8cf0;
    }

    &:hover {
      background: #f0faff;
    }
  }

  .plane-tip {
    margin-bottom: 12px;
  }
</style>
