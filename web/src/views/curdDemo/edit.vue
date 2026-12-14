<template>
  <div>
    <!-- 新增/编辑统一使用抽屉（与当前生成模板一致） -->
    <n-drawer v-model:show="showModal" :width="dialogWidth" placement="right">
      <n-drawer-content :title="formValue.id > 0 ? '编辑CURD列表 #' + formValue.id : '添加CURD列表'" closable :native-scrollbar="false">
        <n-spin :show="loading" description="请稍候...">
          <n-form
            ref="formRef"
            :model="formValue"
            :rules="rules"
            :label-placement="settingStore.isMobile ? 'top' : 'left'"
            :label-width="100"
            class="py-2"
          >
            <n-grid cols="1 s:1 m:2 l:2 xl:2 2xl:2" responsive="screen">
              <n-gi span="1">
                <n-form-item label="标题" path="title">
                  <n-input placeholder="请输入标题" v-model:value="formValue.title" />
                </n-form-item>
              </n-gi>
              <n-gi span="2">
                <n-form-item label="描述" path="description">
                  <n-input type="textarea" placeholder="描述" v-model:value="formValue.description" />
                </n-form-item>
              </n-gi>
              <n-gi span="2">
                <n-form-item label="内容" path="content">
                  <Editor class="editor-field" id="content" v-model:value="formValue.content" />
                </n-form-item>
              </n-gi>
              <n-gi span="1">
                <n-form-item label="单图" path="image">
                  <UploadImage :maxNumber="1" v-model:value="formValue.image" />
                </n-form-item>
              </n-gi>
              <n-gi span="1">
                <n-form-item label="附件" path="attachfile">
                  <UploadFile :maxNumber="1" v-model:value="formValue.attachfile" />
                </n-form-item>
              </n-gi>
              <n-gi span="1">
                <n-form-item label="所在城市" path="cityId">
                  <CitySelector v-model:value="formValue.cityId" />
                </n-form-item>
              </n-gi>
              <n-gi span="1">
                <n-form-item label="显示开关" path="switch">
                  <n-switch :unchecked-value="2" :checked-value="1" v-model:value="formValue.switch"
        />
                </n-form-item>
              </n-gi>
              <n-gi span="1">
                <n-form-item label="排序" path="sort">
                  <n-input-number placeholder="请输入排序" v-model:value="formValue.sort" />
                </n-form-item>
              </n-gi>
            </n-grid>
          </n-form>
        </n-spin>
        <template #footer>
          <n-space>
            <n-space>
          <n-button @click="closeForm">
            取消
          </n-button>
          <n-button type="info" :loading="formBtnLoading" :disabled="!isFormValid" @click="confirmForm">
            确定
          </n-button>
        </n-space>
          </n-space>
        </template>
      </n-drawer-content>
    </n-drawer>
  </div>
</template>

<script lang="ts" setup>
  import { ref, computed } from 'vue';
  import { Edit, View, MaxSort } from '@/api/curdDemo';
  import { State, newState, rules } from './model';
  import Editor from '@/components/Editor/editor.vue';
  import UploadImage from '@/components/Upload/uploadImage.vue';
  import UploadFile from '@/components/Upload/uploadFile.vue';
  import CitySelector from '@/components/CitySelector/citySelector.vue';
  import { useProjectSettingStore } from '@/store/modules/projectSetting';
  import { useMessage } from 'naive-ui';
  import { adaModalWidth } from '@/utils/hotgo';

  const emit = defineEmits(['reloadTable']);
  const message = useMessage();
  const settingStore = useProjectSettingStore();
  const loading = ref(false);
  const showModal = ref(false);
  const formValue = ref<State>(newState(null));
  const formRef = ref<any>({});
  const formBtnLoading = ref(false);
  const dialogWidth = computed(() => {
    return adaModalWidth(840);
  });
  const isFormValid = ref(true);

  // 提交表单
  function confirmForm(e) {
    e.preventDefault();
    formRef.value.validate((errors) => {
      if (!errors) {
        formBtnLoading.value = true;
        Edit(formValue.value)
          .then((_res) => {
            message.success('操作成功');
            closeForm();
            emit('reloadTable');
          })
          .finally(() => {
            formBtnLoading.value = false;
          });
      } else {
        message.error('请填写完整信息');
      }
    });
  }

  // 关闭表单
  function closeForm() {
    showModal.value = false;
    loading.value = false;
  }

  // 打开模态框
  function openModal(state: State) {
    showModal.value = true;

    // 新增
    if (!state || state.id < 1) {
      formValue.value = newState(state);

      loading.value = true;
      MaxSort()
        .then((res) => {
          formValue.value.sort = res.sort;
        })
        .finally(() => {
          loading.value = false;
        });
      return;
    }

    // 编辑
    loading.value = true;
    View({ id: state.id })
      .then((res) => {
        formValue.value = newState(res as State);
      })
      .finally(() => {
        loading.value = false;
      });
  }

  defineExpose({
    openModal,
  });
</script>

<style lang="less">
.editor-field {
  height: 450px;
}
</style>
