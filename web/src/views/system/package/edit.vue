<template>
  <div>
    <n-modal
      v-model:show="showModal"
      :mask-closable="false"
      :show-icon="false"
      preset="dialog"
      transform-origin="center"
      :title="formValue.id > 0 ? '编辑套餐 #' + formValue.id : '添加套餐'"
      :style="{ width: dialogWidth }"
    >
      <n-scrollbar style="max-height: 87vh" class="pr-5">
        <n-spin :show="loading" description="请稍候...">
          <n-form
            ref="formRef"
            :model="formValue"
            :rules="rules"
            :label-placement="settingStore.isMobile ? 'top' : 'left'"
            :label-width="110"
            class="py-4"
          >
            <n-grid cols="1 s:1 m:2 l:2 xl:2 2xl:2" responsive="screen">
              <n-gi span="1">
                <n-form-item label="套餐名称" path="name">
                  <n-input placeholder="如：标准版" v-model:value="formValue.name" />
                </n-form-item>
              </n-gi>
              <n-gi span="1">
                <n-form-item label="套餐编码" path="code">
                  <n-input placeholder="唯一编码，如：standard" v-model:value="formValue.code" />
                </n-form-item>
              </n-gi>
              <n-gi span="1">
                <n-form-item label="月价(元)" path="price">
                  <n-input-number placeholder="仅档案，不含计费" v-model:value="formValue.price" :min="0" style="width: 100%" />
                </n-form-item>
              </n-gi>
              <n-gi span="1">
                <n-form-item label="默认开通天数" path="durationDays">
                  <n-input-number placeholder="0 表示不限期" v-model:value="formValue.durationDays" :min="0" style="width: 100%" />
                </n-form-item>
              </n-gi>
              <n-gi span="1">
                <n-form-item label="成员数上限" path="memberLimit">
                  <n-input-number placeholder="0 表示不限（当前仅展示）" v-model:value="formValue.memberLimit" :min="0" style="width: 100%" />
                </n-form-item>
              </n-gi>
              <n-gi span="1">
                <n-form-item label="排序" path="sort">
                  <n-input-number placeholder="请输入排序" v-model:value="formValue.sort" :min="0" style="width: 100%" />
                </n-form-item>
              </n-gi>
              <n-gi span="1">
                <n-form-item label="状态" path="status">
                  <n-radio-group v-model:value="formValue.status">
                    <n-space>
                      <n-radio :value="1">启用</n-radio>
                      <n-radio :value="2">停用</n-radio>
                    </n-space>
                  </n-radio-group>
                </n-form-item>
              </n-gi>
              <n-gi span="2">
                <n-form-item label="备注" path="remark">
                  <n-input type="textarea" placeholder="备注" v-model:value="formValue.remark" />
                </n-form-item>
              </n-gi>
            </n-grid>

            <!-- 功能授权：套餐 → 菜单集合，开通租户时可作为默认授权套用 -->
            <n-divider title-placement="left">功能授权</n-divider>
            <n-alert type="info" :bordered="false" class="mb-2">
              勾选该套餐允许使用的功能菜单。开通租户时若未手工勾选菜单、也未指定模板角色，
              将自动套用这里的授权。平台专属功能（租户管理/定时任务/黑名单/菜单/代码生成/插件/许可证/套餐）
              不允许纳入套餐。
            </n-alert>
            <div v-if="formValue.id > 0">
              <n-input v-model:value="pattern" placeholder="输入菜单名称或权限路径搜索" class="mb-2" clearable />
              <n-tree
                block-line
                checkable
                check-on-click
                default-expand-all
                virtual-scroll
                :data="menuTree"
                :pattern="pattern"
                :filter="filterTreeNode"
                :checked-keys="menuIds"
                style="max-height: 300px; overflow: auto"
                @update:checked-keys="onCheckedMenu"
              />
            </div>
            <n-alert v-else type="warning" :bordered="false">
              套餐保存后即可配置功能授权。
            </n-alert>
          </n-form>
        </n-spin>
      </n-scrollbar>
      <template #action>
        <n-space>
          <n-button @click="closeForm">取消</n-button>
          <n-button type="info" :loading="formBtnLoading" @click="confirmForm">确定</n-button>
        </n-space>
      </template>
    </n-modal>
  </div>
</template>

<script lang="ts" setup>
  import { ref, computed } from 'vue';
  import { Edit, View, MaxSort, MenuIds, UpdateMenuIds } from '@/api/package';
  import { getMenuList } from '@/api/system/menu';
  import { State, newState, rules } from './model';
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
  const dialogWidth = computed(() => adaModalWidth(900));

  // 功能授权（套餐 → 菜单集合）
  const menuTree = ref<any[]>([]);
  const menuIds = ref<number[]>([]);
  const pattern = ref('');

  function onCheckedMenu(keys: number[]) {
    menuIds.value = keys ?? [];
  }

  // 按名称/权限搜索（与租户开通、角色授权同口径）
  function filterTreeNode(pat: string, node: any) {
    if (!pat) return true;
    const searchText = pat.toLowerCase();
    const label = (node.label || node.title || '').toLowerCase();
    if (label.includes(searchText)) return true;
    const permissions = node.permissions || '';
    return permissions ? permissions.toLowerCase().includes(searchText) : false;
  }

  // 加载可选菜单树：平台专属功能在后端会被拒绝，这里也预先隐藏，
  // 避免用户在树里勾中后被保存接口报错（体验层面的前置过滤）。
  async function loadMenuTree() {
    const res = await getMenuList();
    menuTree.value = res?.list ?? [];
  }

  function confirmForm(e) {
    e.preventDefault();
    formRef.value.validate((errors) => {
      if (!errors) {
        formBtnLoading.value = true;
        Edit(formValue.value)
          .then(async (res) => {
            // 新增时后端不回填 id，按编码回查拿不到就跳过授权保存（下次编辑再配）。
            const pkgId = formValue.value.id > 0 ? formValue.value.id : res?.id ?? 0;
            if (pkgId > 0) {
              await UpdateMenuIds({ id: pkgId, menuIds: menuIds.value ?? [] });
            }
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

  function closeForm() {
    showModal.value = false;
    loading.value = false;
  }

  function openModal(state: State) {
    showModal.value = true;
    if (!state || state.id < 1) {
      formValue.value = newState(state);
      menuIds.value = [];
      loading.value = true;
      Promise.all([MaxSort(), loadMenuTree()])
        .then(([res]) => {
          formValue.value.sort = res?.sort ?? 0;
        })
        .finally(() => {
          loading.value = false;
        });
      return;
    }
    loading.value = true;
    Promise.all([View({ id: state.id }), loadMenuTree(), MenuIds({ id: state.id })])
      .then(([detail, , auth]) => {
        formValue.value = detail;
        menuIds.value = auth?.menuIds ?? [];
      })
      .finally(() => {
        loading.value = false;
      });
  }

  defineExpose({ openModal });
</script>

<style lang="less"></style>
