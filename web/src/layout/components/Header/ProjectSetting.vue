<template>
  <n-drawer v-model:show="isDrawer" :width="width" :placement="placement">
    <n-drawer-content :title="title" :native-scrollbar="false">
      <div class="drawer">
        <div class="theme-source">
          <n-tag
            size="small"
            :bordered="false"
            :type="settingStore.getIsPersonalThemeActive ? 'warning' : 'success'"
          >
            {{ settingStore.getThemePreferenceSourceText }}
          </n-tag>
          <span class="theme-source__hint">个人配置优先于系统默认</span>
        </div>

        <n-divider title-placement="center">主题</n-divider>

        <div class="justify-center drawer-setting-item dark-switch">
          <n-tooltip placement="bottom">
            <template #trigger>
              <n-switch
                :value="designStore.darkTheme"
                class="dark-theme-switch"
                @update:value="togDarkTheme"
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
            <span>{{ designStore.darkTheme ? '深' : '浅' }}色主题</span>
          </n-tooltip>
        </div>

        <n-divider title-placement="center">系统主题</n-divider>

        <div class="drawer-setting-item align-items-top">
          <span
            class="theme-item"
            v-for="(item, index) in appThemeList"
            :key="index"
            :class="'theme-color-' + index"
            @click="togTheme(item)"
          >
            <n-icon size="12" v-if="item === designStore.appTheme">
              <CheckOutlined />
            </n-icon>
          </span>
        </div>

        <n-divider title-placement="center">导航栏模式</n-divider>

        <div class="drawer-setting-item align-items-top">
          <div class="drawer-setting-item-style align-items-top">
            <n-tooltip placement="top">
              <template #trigger>
                <img
                  src="~@/assets/images/nav-theme-dark.svg"
                  @click="togNavMode('vertical')"
                  alt="左侧菜单模式"
                />
              </template>
              <span>左侧菜单模式</span>
            </n-tooltip>
            <n-badge dot color="#19be6b" v-show="settingStore.navMode === 'vertical'" />
          </div>

          <div class="drawer-setting-item-style">
            <n-tooltip placement="top">
              <template #trigger>
                <img
                  src="~@/assets/images/nav-horizontal.svg"
                  alt="顶部菜单模式"
                  @click="togNavMode('horizontal')"
                />
              </template>
              <span>顶部菜单模式</span>
            </n-tooltip>
            <n-badge dot color="#19be6b" v-show="settingStore.navMode === 'horizontal'" />
          </div>

          <div class="drawer-setting-item-style">
            <n-tooltip placement="top">
              <template #trigger>
                <img
                  src="~@/assets/images/nav-horizontal-mix.svg"
                  @click="togNavMode('horizontal-mix')"
                  alt="顶部菜单混合模式"
                />
              </template>
              <span>顶部菜单混合模式</span>
            </n-tooltip>
            <n-badge dot color="#19be6b" v-show="settingStore.navMode === 'horizontal-mix'" />
          </div>

          <div class="drawer-setting-item-style">
            <n-tooltip placement="top">
              <template #trigger>
                <img
                  src="~@/assets/images/nav-double-column.svg"
                  @click="togNavMode('double-column')"
                  alt="双栏菜单模式"
                />
              </template>
              <span>双栏菜单模式</span>
            </n-tooltip>
            <n-badge dot color="#19be6b" v-show="settingStore.navMode === 'double-column'" />
          </div>
        </div>

        <n-divider title-placement="center">导航栏风格</n-divider>

        <div class="drawer-setting-item align-items-top">
          <div class="drawer-setting-item-style align-items-top">
            <n-tooltip placement="top">
              <template #trigger>
                <img
                  src="~@/assets/images/nav-theme-dark.svg"
                  alt="暗色侧边栏"
                  @click="togNavTheme('dark')"
                />
              </template>
              <span>暗色侧边栏</span>
            </n-tooltip>
            <n-badge dot color="#19be6b" v-if="settingStore.navTheme === 'dark'" />
          </div>

          <div class="drawer-setting-item-style">
            <n-tooltip placement="top">
              <template #trigger>
                <img
                  src="~@/assets/images/nav-theme-light.svg"
                  alt="白色侧边栏"
                  @click="togNavTheme('light')"
                />
              </template>
              <span>白色侧边栏</span>
            </n-tooltip>
            <n-badge dot color="#19be6b" v-if="settingStore.navTheme === 'light'" />
          </div>

          <div class="drawer-setting-item-style">
            <n-tooltip placement="top">
              <template #trigger>
                <img
                  src="~@/assets/images/header-theme-dark.svg"
                  @click="togNavTheme('header-dark')"
                  alt="暗色顶栏"
                />
              </template>
              <span>暗色顶栏</span>
            </n-tooltip>
            <n-badge dot color="#19be6b" v-if="settingStore.navTheme === 'header-dark'" />
          </div>
        </div>

        <n-divider title-placement="center">界面功能</n-divider>

        <div class="drawer-setting-item" v-if="settingStore.navMode !== 'double-column'">
          <div class="drawer-setting-item-title"> 固定顶栏 </div>
          <div class="drawer-setting-item-action">
            <n-switch
              :value="settingStore.headerSetting.fixed"
              @update:value="(v) => updatePatch({ headerFixed: v })"
            />
          </div>
        </div>

        <div class="drawer-setting-item">
          <div class="drawer-setting-item-title"> 固定多页签 </div>
          <div class="drawer-setting-item-action">
            <n-switch
              :value="settingStore.multiTabsSetting.fixed"
              @update:value="(v) => updatePatch({ multiTabsFixed: v })"
            />
          </div>
        </div>

        <n-divider title-placement="center">界面显示</n-divider>

        <div class="drawer-setting-item">
          <div class="drawer-setting-item-title"> 显示重载页面按钮 </div>
          <div class="drawer-setting-item-action">
            <n-switch
              :value="settingStore.headerSetting.isReload"
              @update:value="(v) => updatePatch({ headerReload: v })"
            />
          </div>
        </div>

        <div class="drawer-setting-item">
          <div class="drawer-setting-item-title"> 显示面包屑导航 </div>
          <div class="drawer-setting-item-action">
            <n-switch
              :value="settingStore.crumbsSetting.show"
              @update:value="(v) => updatePatch({ crumbsShow: v })"
            />
          </div>
        </div>

        <div class="drawer-setting-item">
          <div class="drawer-setting-item-title"> 显示面包屑显示图标 </div>
          <div class="drawer-setting-item-action">
            <n-switch
              :value="settingStore.crumbsSetting.showIcon"
              @update:value="(v) => updatePatch({ crumbsShowIcon: v })"
            />
          </div>
        </div>

        <div class="drawer-setting-item">
          <div class="drawer-setting-item-title"> 显示多页签 </div>
          <div class="drawer-setting-item-action">
            <n-switch
              :value="settingStore.multiTabsSetting.show"
              @update:value="(v) => updatePatch({ multiTabsShow: v })"
            />
          </div>
        </div>

        <n-divider title-placement="center">动画</n-divider>

        <div class="drawer-setting-item">
          <div class="drawer-setting-item-title"> 禁用动画 </div>
          <div class="drawer-setting-item-action">
            <n-switch
              :value="settingStore.isPageAnimate"
              @update:value="(v) => updatePatch({ isPageAnimate: v })"
            />
          </div>
        </div>

        <div class="drawer-setting-item">
          <div class="drawer-setting-item-title"> 动画类型 </div>
          <div class="drawer-setting-item-select">
            <n-select
              :value="settingStore.pageAnimateType"
              :options="animateOptions"
              @update:value="(v) => updatePatch({ pageAnimateType: v })"
            />
          </div>
        </div>

        <n-divider title-placement="center">偏好来源</n-divider>

        <div class="drawer-setting-item drawer-reset">
          <n-button block secondary type="primary" @click="resetPersonal">
            恢复系统默认配置
          </n-button>
          <div class="drawer-reset__tip">
            清除当前平面的个人自定义偏好，立即跟随系统（全局/租户）默认配置
          </div>
        </div>
      </div>
    </n-drawer-content>
  </n-drawer>
</template>

<script lang="ts">
  import { defineComponent, reactive, toRefs } from 'vue';
  import { useMessage } from 'naive-ui';
  import { useProjectSettingStore } from '@/store/modules/projectSetting';
  import { useDesignSettingStore } from '@/store/modules/designSetting';
  import { CheckOutlined } from '@vicons/antd';
  import { Moon, SunnySharp } from '@vicons/ionicons5';
  import { animates as animateOptions } from '@/settings/animateSetting';

  export default defineComponent({
    name: 'ProjectSetting',
    components: { CheckOutlined, Moon, SunnySharp },
    props: {
      title: {
        type: String,
        default: '项目配置',
      },
      width: {
        type: Number,
        default: 280,
      },
    },
    setup(props) {
      const message = useMessage();
      const settingStore = useProjectSettingStore();
      const designStore = useDesignSettingStore();
      const state = reactive({
        width: props.width,
        title: props.title,
        isDrawer: false,
        placement: 'right',
        appThemeList: designStore.appThemeList,
      });

      function updatePatch(patch: Record<string, any>) {
        settingStore.updatePersonalThemePatch(patch);
      }

      function openDrawer() {
        state.isDrawer = true;
      }

      function closeDrawer() {
        state.isDrawer = false;
      }

      // 深色/浅色主题切换：同时联动导航风格（保持历史交互：深色→暗色顶栏，浅色→暗色侧边栏）
      function togDarkTheme(value: boolean) {
        settingStore.updatePersonalThemePatch({
          darkTheme: value,
          navTheme: value ? 'header-dark' : 'dark',
        });
      }

      function togNavTheme(theme: string) {
        if (settingStore.navMode === 'horizontal' && theme === 'light') {
          updatePatch({ navTheme: 'dark' });
          return;
        }
        updatePatch({ navTheme: theme });
      }

      function togTheme(color: string) {
        updatePatch({ appTheme: color });
      }

      function togNavMode(mode: string) {
        updatePatch({ navMode: mode });
      }

      function resetPersonal() {
        settingStore.resetPersonalThemeOverride();
        message.success('已恢复跟随系统默认配置');
      }

      return {
        ...toRefs(state),
        settingStore,
        designStore,
        updatePatch,
        togNavTheme,
        togNavMode,
        togTheme,
        togDarkTheme,
        resetPersonal,
        openDrawer,
        closeDrawer,
        animateOptions,
      };
    },
  });
</script>

<style lang="less" scoped>
  .drawer {
    .n-divider:not(.n-divider--vertical) {
      margin: 10px 0;
    }

    .theme-source {
      display: flex;
      align-items: center;
      gap: 8px;
      padding: 4px 0 2px;

      &__hint {
        font-size: 12px;
        color: #999;
      }
    }

    &-setting-item {
      display: flex;
      align-items: center;
      padding: 12px 0;
      flex-wrap: wrap;

      &-style {
        display: inline-block;
        position: relative;
        margin-right: 16px;
        cursor: pointer;
        text-align: center;
      }

      &-title {
        flex: 1 1;
        font-size: 14px;
      }

      &-action {
        flex: 0 0 auto;
      }

      &-select {
        flex: 1;
      }

      .theme-item {
        width: 20px;
        min-width: 20px;
        height: 20px;
        cursor: pointer;
        border: 1px solid #eee;
        border-radius: 2px;
        margin: 0 5px 5px 0;
        text-align: center;
        line-height: 14px;

        .n-icon {
          color: #fff;
        }
      }
    }

    .drawer-reset {
      flex-direction: column;
      align-items: stretch;

      &__tip {
        margin-top: 8px;
        font-size: 12px;
        color: #999;
        line-height: 1.5;
      }
    }

    .align-items-top {
      align-items: flex-start;
      padding: 2px 0;
    }

    .justify-center {
      justify-content: center;
    }

    .dark-switch .n-switch {
      ::v-deep(.n-switch__rail) {
        background-color: #000e1c;
      }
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
