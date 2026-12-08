<template>
  <div>
    <div class="n-layout-page-header">
      <n-card :bordered="false" title="关于">
        {{ projectName }} 是基于 GoFrame2、Vue3、Naive UI、Vite、TypeScript
        构建的多租户 SaaS 管理平台，支持「全局账号 + 租户成员关系」的 C 架构，
        租户间行级数据隔离，平台侧可跨租户审计与只读代管。
      </n-card>
    </div>
    <n-card
      :bordered="false"
      title="项目信息"
      class="mt-4 proCard"
      size="small"
      :segmented="{ content: true }"
    >
      <n-descriptions bordered label-placement="left" class="py-2">
        <n-descriptions-item :label="`${brandName} 版本`">
          <n-tag type="info"> {{ config?.version }}</n-tag>
        </n-descriptions-item>
        <n-descriptions-item label="最后编译时间">
          <n-tag type="info"> {{ lastBuildTime }} </n-tag>
        </n-descriptions-item>
        <n-descriptions-item label="技术基线">
          <n-tag type="success">HotGo v2（MIT）二次开发</n-tag>
        </n-descriptions-item>
        <n-descriptions-item label="技术文档">
          <div class="flex items-center">
            <a
              href="https://github.com/bufanyun/hotgo/tree/v2.0/docs/guide-zh-CN"
              class="py-2"
              target="_blank"
              >上游框架文档</a
            >
          </div>
        </n-descriptions-item>
      </n-descriptions>
    </n-card>

    <n-card
      :bordered="false"
      title="开发环境依赖"
      class="mt-4 proCard"
      size="small"
      :segmented="{ content: true }"
    >
      <n-descriptions bordered label-placement="left" class="py-2">
        <n-descriptions-item v-for="item in devSchema" :key="item.field" :label="item.field">
          {{ item.label }}
        </n-descriptions-item>
      </n-descriptions>
    </n-card>

    <n-card
      :bordered="false"
      title="生产环境依赖"
      class="mt-4 proCard"
      size="small"
      :segmented="{ content: true }"
    >
      <n-descriptions bordered label-placement="left" class="py-2">
        <n-descriptions-item v-for="item in schema" :key="item.field" :label="item.field">
          {{ item.label }}
        </n-descriptions-item>
      </n-descriptions>
    </n-card>
  </div>
</template>

<script lang="ts" setup>
  import { ref } from 'vue';
  import { useUserStoreWidthOut } from '@/store/modules/user';

  const useUserStore = useUserStoreWidthOut();
  const config = ref(useUserStore.config);

  // 品牌名统一取后端下发的 projectName（后端 consts.BrandAppName 为唯一来源），
  // 避免「关于页写死一个名字、侧边栏又是另一个名字」。
  const projectName = useUserStore.loginConfig?.projectName ?? 'FireGo管理系统';
  const brandName = 'FireGo';

  export interface schemaItem {
    field: string;
    label: string;
  }

  const { pkg, lastBuildTime } = __APP_INFO__;
  const { dependencies, devDependencies } = pkg;

  const schema: schemaItem[] = [];
  const devSchema: schemaItem[] = [];

  Object.keys(dependencies).forEach((key) => {
    schema.push({ field: key, label: dependencies[key] });
  });

  Object.keys(devDependencies).forEach((key) => {
    devSchema.push({ field: key, label: devDependencies[key] });
  });
</script>

<style lang="less" scoped></style>
