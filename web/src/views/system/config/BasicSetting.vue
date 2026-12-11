<template>
  <div>
    <n-spin :show="show" description="请稍候...">
      <n-form :label-width="80" :model="formValue" :rules="rules" ref="formRef">
        <n-form-item label="网站名称" path="basicName">
          <n-input v-model:value="formValue.basicName" placeholder="请输入网站名称" />
        </n-form-item>

        <n-form-item label="网站logo" path="basicLogo">
          <FileChooser v-model:value="formValue.basicLogo" file-type="image" />
        </n-form-item>

        <template v-if="isPlatform">
          <n-form-item label="网站域名" path="basicDomain">
            <n-input v-model:value="formValue.basicDomain" placeholder="请输入网站域名" />
            <template #feedback>
              如果客户端通过本地或内网访问，则认为是调试模式，走实际请求地址，否则走该配置
            </template>
          </n-form-item>

          <n-form-item label="websocket地址" path="basicWsAddr">
            <n-input v-model:value="formValue.basicWsAddr" placeholder="请输入websocket地址" />
            <template #feedback>
              如果客户端通过本地或内网访问，则认为是调试模式，走实际请求地址，否则走该配置
            </template>
          </n-form-item>

          <n-form-item label="网站开启访问" path="basicSystemOpen">
            <n-switch
              size="large"
              v-model:value="formValue.basicSystemOpen"
              @update:value="systemOpenChange"
            />
          </n-form-item>
        </template>

        <n-form-item label="网站关闭提示" path="basicCloseText">
          <n-input
            v-model:value="formValue.basicCloseText"
            type="textarea"
            placeholder="请输入网站关闭提示"
          />
        </n-form-item>

        <n-form-item label="备案编号" path="basicIcpCode">
          <n-input placeholder="请输入备案编号" v-model:value="formValue.basicIcpCode" />
        </n-form-item>

        <n-form-item label="版权所有" path="basicCopyright">
          <n-input placeholder="版权所有" v-model:value="formValue.basicCopyright" />
        </n-form-item>

        <div>
          <n-space>
            <n-button type="primary" @click="formSubmit">保存更新</n-button>
          </n-space>
        </div>
      </n-form>
    </n-spin>
  </div>
</template>

<script lang="ts" setup>
  import { ref, onMounted } from 'vue';
  import { useDialog, useMessage } from 'naive-ui';
  import { getConfig, updateConfig } from '@/api/sys/config';
  import FileChooser from '@/components/FileChooser/index.vue';
  import { getAppPlane } from '@/utils/plane';
  import { buildBasicConfigPayload } from './planeConfig';

  const group = ref('basic');
  const show = ref(false);
  const formRef: any = ref(null);
  const message = useMessage();
  const dialog = useDialog();
  const isPlatform = getAppPlane() === 'platform';

  const formValue = ref({
    basicName: 'FireGo',
    basicLogo: '',
    basicDomain: '',
    basicWsAddr: '',
    basicIcpCode: '',
    basicCopyright: '© 2026 FireGo All Rights Reserved.',
    basicCloseText:
      '网站维护中，暂时无法访问！本网站正在进行系统维护和技术升级，网站暂时无法访问，敬请谅解！',
    basicSystemOpen: true,
  });

  const rules = {
    basicName: {
      required: true,
      message: '请输入网站名称',
      trigger: 'blur',
    },
  };

  function systemOpenChange(value) {
    if (!value) {
      dialog.warning({
        title: '提示',
        content: '您确定要关闭系统访问吗？该操作保存后立马生效，请慎重操作！',
        positiveText: '确定',
        negativeText: '取消',
        onPositiveClick: () => {
          // message.success('操作成功');
        },
        onNegativeClick: () => {
          formValue.value.basicSystemOpen = true;
        },
      });
    }
  }

  function formSubmit() {
    formRef.value.validate((errors) => {
      if (errors) {
        message.error('验证失败，请填写完整信息');
        return;
      }
      // 按面分流提交 payload：租户面仅 5 个可覆盖白名单键，平台面剔除历史死字段
      const payload = buildBasicConfigPayload(formValue.value, isPlatform);
      updateConfig({ group: group.value, list: payload })
        .then(() => {
          message.success('更新成功');
          load();
        })
        .catch(() => {
          // 后端拦截信息已由全局错误拦截提示，避免 unhandled rejection
        });
    });
  }

  onMounted(() => {
    load();
  });

  function load() {
    show.value = true;
    getConfig({ group: group.value })
      .then((res) => {
        formValue.value = { ...formValue.value, ...res.list };
      })
      .catch(() => {
        // 读取失败时全局拦截器已提示；保持表单默认，避免渲染异常
      })
      .finally(() => {
        show.value = false;
      });
  }
</script>
