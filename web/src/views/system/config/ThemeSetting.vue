<template>
  <div>
    <n-spin :show="show" description="请稍候...">
      <n-alert type="info" :bordered="false" class="theme-tip">
        全局默认菜单与外观配置对当前{{ isPlatform ? '平台' : '租户' }}全部成员生效；成员在右上角「项目配置」中的个人自定义优先级更高，并支持一键恢复跟随系统默认。
      </n-alert>

      <div class="theme-section">
        <n-divider title-placement="left">主题</n-divider>

        <div class="theme-item-row theme-item-row--center">
          <n-tooltip placement="bottom">
            <template #trigger>
              <n-switch
                :value="formValue.themeDarkTheme === 'dark'"
                class="dark-theme-switch"
                @update:value="onDarkThemeChange"
              >
                <template #checked>
                  <n-icon size="14" color="#ffd93b">
                    <SunnySharp />
                  </n-icon>
                </template>
                <template #unchecked>
                  <n-icon size="14" color="#ffd93b">
                    <Moon />
                  </n-icon>
                </template>
              </n-switch>
            </template>
            <span>{{ formValue.themeDarkTheme === 'dark' ? '深' : '浅' }}色主题</span>
          </n-tooltip>
        </div>

        <n-divider title-placement="left">系统主题</n-divider>

        <div class="theme-item-row">
          <span
            v-for="(item, index) in appThemeList"
            :key="index"
            class="theme-color-item"
            :class="'theme-color-' + index"
            @click="formValue.themeAppTheme = item"
          >
            <n-icon size="12" v-if="item === formValue.themeAppTheme">
              <CheckOutlined />
            </n-icon>
          </span>
        </div>

        <n-divider title-placement="left">导航栏模式</n-divider>

        <div class="theme-item-row">
          <div
            v-for="mode in navModes"
            :key="mode.value"
            class="theme-thumb-item"
          >
            <n-tooltip placement="top">
              <template #trigger>
                <img :src="mode.img" :alt="mode.label" @click="togNavMode(mode.value)" />
              </template>
              <span>{{ mode.label }}</span>
            </n-tooltip>
            <n-badge dot color="#19be6b" v-show="formValue.themeNavMode === mode.value" />
          </div>
        </div>

        <n-divider title-placement="left">导航栏风格</n-divider>

        <div class="theme-item-row">
          <div
            v-for="theme in navThemes"
            :key="theme.value"
            class="theme-thumb-item"
            :class="{
              'theme-thumb-item--disabled':
                formValue.themeNavMode === 'horizontal' && theme.value === 'light',
            }"
          >
            <n-tooltip placement="top">
              <template #trigger>
                <img :src="theme.img" :alt="theme.label" @click="togNavTheme(theme.value)" />
              </template>
              <span>{{ theme.label }}</span>
            </n-tooltip>
            <n-badge dot color="#19be6b" v-show="formValue.themeNavTheme === theme.value" />
          </div>
        </div>

        <n-divider title-placement="left">界面功能</n-divider>

        <div class="theme-item-row theme-switch-row" v-if="formValue.themeNavMode !== 'double-column'">
          <div class="theme-switch-row__title">固定顶栏</div>
          <div class="theme-switch-row__action">
            <n-switch
              :value="formValue.themeHeaderFixed"
              @update:value="(v) => (formValue.themeHeaderFixed = v)"
            />
          </div>
        </div>

        <div class="theme-item-row theme-switch-row">
          <div class="theme-switch-row__title">固定多页签</div>
          <div class="theme-switch-row__action">
            <n-switch
              :value="formValue.themeMultiTabsFixed"
              @update:value="(v) => (formValue.themeMultiTabsFixed = v)"
            />
          </div>
        </div>

        <n-divider title-placement="left">界面显示</n-divider>

        <div class="theme-item-row theme-switch-row">
          <div class="theme-switch-row__title">显示重载页面按钮</div>
          <div class="theme-switch-row__action">
            <n-switch
              :value="formValue.themeHeaderReload"
              @update:value="(v) => (formValue.themeHeaderReload = v)"
            />
          </div>
        </div>

        <div class="theme-item-row theme-switch-row">
          <div class="theme-switch-row__title">显示面包屑导航</div>
          <div class="theme-switch-row__action">
            <n-switch
              :value="formValue.themeCrumbsShow"
              @update:value="(v) => (formValue.themeCrumbsShow = v)"
            />
          </div>
        </div>

        <div class="theme-item-row theme-switch-row">
          <div class="theme-switch-row__title">显示面包屑显示图标</div>
          <div class="theme-switch-row__action">
            <n-switch
              :value="formValue.themeCrumbsShowIcon"
              @update:value="(v) => (formValue.themeCrumbsShowIcon = v)"
            />
          </div>
        </div>

        <div class="theme-item-row theme-switch-row">
          <div class="theme-switch-row__title">显示多页签</div>
          <div class="theme-switch-row__action">
            <n-switch
              :value="formValue.themeMultiTabsShow"
              @update:value="(v) => (formValue.themeMultiTabsShow = v)"
            />
          </div>
        </div>

        <n-divider title-placement="left">路由动画</n-divider>

        <div class="theme-item-row theme-switch-row">
          <div class="theme-switch-row__title">启用路由动画</div>
          <div class="theme-switch-row__action">
            <n-switch
              :value="formValue.themeIsPageAnimate"
              @update:value="(v) => (formValue.themeIsPageAnimate = v)"
            />
          </div>
        </div>

        <div class="theme-item-row theme-switch-row">
          <div class="theme-switch-row__title">动画类型</div>
          <div class="theme-switch-row__select">
            <n-select
              :value="formValue.themePageAnimateType"
              :options="animateOptions"
              @update:value="(v) => (formValue.themePageAnimateType = v)"
            />
          </div>
        </div>

        <n-divider />

        <n-space>
          <n-button type="primary" :loading="saving" @click="formSubmit">
            保存为全局默认配置
          </n-button>
          <n-button secondary @click="resetFactoryDefault">恢复出厂默认</n-button>
        </n-space>
      </div>
    </n-spin>
  </div>
</template>

<script lang="ts" setup>
  import { ref, onMounted } from 'vue';
  import { useMessage } from 'naive-ui';
  import { getConfig, updateConfig } from '@/api/sys/config';
  import { getAppPlane } from '@/utils/plane';
  import { useDesignSettingStore } from '@/store/modules/designSetting';
  import { applyServerThemeDefaults } from '@/store/modules/projectSetting';
  import { animates as animateOptions } from '@/settings/animateSetting';
  import { CheckOutlined } from '@vicons/antd';
  import { Moon, SunnySharp } from '@vicons/ionicons5';
  import { baselineToThemeForm, themeFormToServerConfig } from '@/utils/themePreference';

  const group = 'theme';
  const show = ref(false);
  const saving = ref(false);
  const message = useMessage();
  const designStore = useDesignSettingStore();
  const isPlatform = getAppPlane() === 'platform';
  const appThemeList = designStore.appThemeList;

  const navModes = [
    { value: 'vertical', label: '左侧菜单模式', img: new URL('../../../assets/images/nav-theme-dark.svg', import.meta.url).href },
    { value: 'horizontal', label: '顶部菜单模式', img: new URL('../../../assets/images/nav-horizontal.svg', import.meta.url).href },
    {
      value: 'horizontal-mix',
      label: '顶部菜单混合模式',
      img: new URL('../../../assets/images/nav-horizontal-mix.svg', import.meta.url).href,
    },
    {
      value: 'double-column',
      label: '双栏菜单模式',
      img: new URL('../../../assets/images/nav-double-column.svg', import.meta.url).href,
    },
  ];

  const navThemes = [
    { value: 'dark', label: '暗色侧边栏', img: new URL('../../../assets/images/nav-theme-dark.svg', import.meta.url).href },
    { value: 'light', label: '白色侧边栏', img: new URL('../../../assets/images/nav-theme-light.svg', import.meta.url).href },
    { value: 'header-dark', label: '暗色顶栏', img: new URL('../../../assets/images/header-theme-dark.svg', import.meta.url).href },
  ];

  const formValue = ref<Record<string, any>>(baselineToThemeForm() as Record<string, any>);

  function onDarkThemeChange(value: boolean) {
    formValue.value.themeDarkTheme = value ? 'dark' : 'light';
    formValue.value.themeNavTheme = value ? 'header-dark' : 'dark';
  }

  function togNavMode(mode: string) {
    formValue.value.themeNavMode = mode;
    if (mode === 'horizontal' && formValue.value.themeNavTheme === 'light') {
      formValue.value.themeNavTheme = 'dark';
    }
  }

  function togNavTheme(theme: string) {
    if (formValue.value.themeNavMode === 'horizontal' && theme === 'light') {
      message.warning('顶部菜单模式不支持白色侧边栏，已保持暗色');
      formValue.value.themeNavTheme = 'dark';
      return;
    }
    formValue.value.themeNavTheme = theme;
  }

  function resetFactoryDefault() {
    formValue.value = baselineToThemeForm() as Record<string, any>;
    message.info('已回填出厂默认配置，点击「保存为全局默认配置」后生效');
  }

  function formSubmit() {
    saving.value = true;
    const payload = themeFormToServerConfig(formValue.value);
    updateConfig({ group, list: payload })
      .then(() => {
        // 保存后立即更新内存中的 serverDefault 并重算生效配置（个人覆盖仍优先）
        applyServerThemeDefaults(payload);
        message.success('全局默认配置保存成功');
        load();
      })
      .catch(() => {
        // 全局拦截器已提示错误
      })
      .finally(() => {
        saving.value = false;
      });
  }

  function load() {
    show.value = true;
    getConfig({ group })
      .then((res) => {
        const list = res?.list ?? {};
        formValue.value = { ...baselineToThemeForm(), ...list } as Record<string, any>;
        // 用服务端生效配置刷新内存默认值
        applyServerThemeDefaults(themeFormToServerConfig(formValue.value));
      })
      .catch(() => {
        // 读取失败保持基线展示
      })
      .finally(() => {
        show.value = false;
      });
  }

  onMounted(() => {
    load();
  });
</script>

<style lang="less" scoped>
  .theme-tip {
    margin-bottom: 12px;
  }

  .theme-section {
    max-width: 760px;
  }

  .theme-item-row {
    display: flex;
    align-items: flex-start;
    flex-wrap: wrap;
    padding: 6px 0;

    &--center {
      justify-content: flex-start;
    }
  }

  .theme-color-item {
    width: 20px;
    min-width: 20px;
    height: 20px;
    cursor: pointer;
    border: 1px solid #eee;
    border-radius: 2px;
    margin: 0 8px 8px 0;
    text-align: center;
    line-height: 14px;

    .n-icon {
      color: #fff;
    }
  }

  .theme-thumb-item {
    display: inline-block;
    position: relative;
    margin-right: 16px;
    cursor: pointer;
    text-align: center;

    &--disabled {
      opacity: 0.45;
    }
  }

  .theme-switch-row {
    align-items: center;
    padding: 10px 0;

    &__title {
      flex: 1 1 auto;
      font-size: 14px;
    }

    &__action {
      flex: 0 0 auto;
    }

    &__select {
      width: 220px;
    }
  }

  .dark-theme-switch {
    :deep(.n-switch__rail) {
      background-color: #000e1c;
    }
  }

  .theme-color-0 { background-color: #2d8cf0; }
  .theme-color-1 { background-color: #0960bd; }
  .theme-color-2 { background-color: #0084f4; }
  .theme-color-3 { background-color: #009688; }
  .theme-color-4 { background-color: #536dfe; }
  .theme-color-5 { background-color: #ff5c93; }
  .theme-color-6 { background-color: #ee4f12; }
  .theme-color-7 { background-color: #0096c7; }
  .theme-color-8 { background-color: #9c27b0; }
  .theme-color-9 { background-color: #ff9800; }
  .theme-color-10 { background-color: #ff3d68; }
  .theme-color-11 { background-color: #00c1d4; }
  .theme-color-12 { background-color: #71efa3; }
  .theme-color-13 { background-color: #171010; }
  .theme-color-14 { background-color: #78dec7; }
  .theme-color-15 { background-color: #1768ac; }
  .theme-color-16 { background-color: #fb9300; }
  .theme-color-17 { background-color: #fc5404; }
</style>
