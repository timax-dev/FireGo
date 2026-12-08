<template>
  <n-alert :show-icon="false" title="说明">
    <n-p
      >这里主要演示多租户业务下，不同用户身份如何在同一页面下展示不同的表格功能和字段数据，以及添加/编辑购买订单时服务端如何自动维护多租户关系</n-p
    >
    <n-p style="font-weight: 600">不同身份的数据可见范围</n-p>
    <n-table :bordered="false" :single-line="false" size="small">
      <thead>
        <tr>
          <th class="table-center">身份</th>
          <th>身份描述</th>
        </tr>
      </thead>
      <tbody>
        <tr v-for="role in roles" :key="role.type">
          <td class="table-center">{{ role.type }}</td>
          <td>{{ role.dc }}</td>
        </tr>
      </tbody>
    </n-table>
    <n-p depth="3" style="margin-top: 8px">
      演示账号口令由部署方在种子数据中配置并在上线前强制修改，此处不再展示明文凭据。
    </n-p>
  </n-alert>
</template>

<script setup lang="ts">
  // 仅描述各身份的可见范围，不硬编码任何账号、ID 或口令（安全：避免种子凭据随前端产物泄露）
  interface RoleDesc {
    type: string;
    dc: string;
  }

  const roles: RoleDesc[] = [
    {
      type: '公司',
      dc: '可见全部数据。管理整个平台，包括商户和用户账户',
    },
    {
      type: '租户',
      dc: '可见自己下面的商户和用户数据。多租户系统中顶层实体，有自己的多个商户、用户、产品、订单等',
    },
    {
      type: '商户',
      dc: '可见自己下面的用户数据。受租户的监管和管理，可以独立经营的实体，提供产品或服务，管理自己的业务，包括库存管理、订单处理、结算等',
    },
    {
      type: '用户',
      dc: '只能看到自己数据。真正购买产品或享受服务的人，与商户互动，管理个人信息等个性化功能',
    },
  ];
</script>

<style scoped lang="less">
  .table-center {
    text-align: center;
    min-width: 80px;
  }
</style>
