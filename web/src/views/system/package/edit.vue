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
      <n-scrollbar style="max-height: 82vh" class="pr-5">
        <n-spin :show="loading" description="请稍候...">
          <!-- 左：套餐字段；右：功能授权树 -->
          <n-grid cols="1 s:1 m:1 l:2 xl:2 2xl:2" :x-gap="18" responsive="screen" class="py-4">
            <n-gi span="1">
              <n-form
                ref="formRef"
                :model="formValue"
                :rules="rules"
                :label-placement="settingStore.isMobile ? 'top' : 'left'"
                :label-width="96"
              >
                <n-form-item label="套餐名称" path="name">
                  <n-input placeholder="如：标准版" v-model:value="formValue.name" />
                </n-form-item>
                <n-form-item label="套餐编码" path="code">
                  <n-input placeholder="唯一编码，如：standard" v-model:value="formValue.code" />
                </n-form-item>
                <n-form-item label="月价(元)" path="price">
                  <n-input-number
                    placeholder="仅档案，不含计费"
                    v-model:value="formValue.price"
                    :min="0"
                    style="width: 100%"
                  />
                </n-form-item>
                <n-form-item label="默认开通天数" path="durationDays">
                  <n-input-number
                    placeholder="0 表示不限期"
                    v-model:value="formValue.durationDays"
                    :min="0"
                    style="width: 100%"
                  />
                </n-form-item>
                <n-form-item label="成员数上限" path="memberLimit">
                  <n-input-number
                    placeholder="0 表示不限（当前仅展示）"
                    v-model:value="formValue.memberLimit"
                    :min="0"
                    style="width: 100%"
                  />
                </n-form-item>
                <n-form-item label="排序" path="sort">
                  <n-input-number
                    placeholder="请输入排序"
                    v-model:value="formValue.sort"
                    :min="0"
                    style="width: 100%"
                  />
                </n-form-item>
                <n-form-item label="状态" path="status">
                  <n-radio-group v-model:value="formValue.status">
                    <n-space>
                      <n-radio :value="1">启用</n-radio>
                      <n-radio :value="2">停用</n-radio>
                    </n-space>
                  </n-radio-group>
                </n-form-item>
                <n-form-item label="备注" path="remark">
                  <n-input
                    type="textarea"
                    placeholder="备注"
                    :rows="3"
                    v-model:value="formValue.remark"
                  />
                </n-form-item>
              </n-form>
            </n-gi>

            <n-gi span="1">
              <div class="auth-panel">
                <div class="auth-panel__header">
                  <span class="auth-panel__title">功能授权</span>
                  <n-tag size="small" :bordered="false" type="info">
                    已选 {{ menuIds.length }} 项
                  </n-tag>
                </div>
                <n-alert type="info" :bordered="false" class="mb-2" :show-icon="false">
                  勾选该套餐允许使用的功能。开通租户时若未手工勾选菜单、也未指定模板角色，将自动套用这里的授权。
                  平台专属功能（租户/定时任务/黑名单/菜单/代码生成/插件/许可证/套餐）不可纳入。
                </n-alert>

                <template v-if="formValue.id > 0">
                  <div v-if="moduleGroups.length" class="module-groups">
                    <div class="module-groups__header">
                      <span class="module-groups__title">按模块快捷勾选</span>
                      <n-space :size="8">
                        <n-button text type="primary" size="tiny" @click="selectAllModules"
                          >全选模块</n-button
                        >
                        <n-button text size="tiny" @click="clearAllModules">清空模块</n-button>
                      </n-space>
                    </div>
                    <div
                      v-for="group in moduleGroups"
                      :key="group.name"
                      class="module-groups__item"
                    >
                      <n-checkbox
                        :checked="moduleState(group).all"
                        :indeterminate="moduleState(group).partial"
                        @update:checked="(checked) => toggleModule(group, checked)"
                      >
                        {{ group.label }}
                        <n-text depth="3">{{ group.name }} · {{ group.version }}</n-text>
                      </n-checkbox>
                    </div>
                  </div>
                  <n-input
                    v-model:value="pattern"
                    placeholder="搜索菜单名称或权限路径"
                    class="mb-2"
                    clearable
                  />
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
                    class="auth-panel__tree"
                    @update:checked-keys="onCheckedMenu"
                  />
                </template>
                <n-empty
                  v-else
                  description="套餐保存后即可配置功能授权"
                  class="auth-panel__empty"
                />
              </div>
            </n-gi>
          </n-grid>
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
  import { Edit, View, MaxSort, MenuIds, UpdateMenuIds, ModuleGroups } from '@/api/package';
  import { getMenuList } from '@/api/system/menu';
  import { State, newState, rules } from './model';
  import { useProjectSettingStore } from '@/store/modules/projectSetting';
  import { usePermission } from '@/hooks/web/usePermission';
  import { useMessage } from 'naive-ui';
  import { adaModalWidth } from '@/utils/hotgo';

  const emit = defineEmits(['reloadTable']);
  const message = useMessage();
  const settingStore = useProjectSettingStore();
  const { hasPermission } = usePermission();
  const loading = ref(false);
  const showModal = ref(false);
  const formValue = ref<State>(newState(null));
  const formRef = ref<any>({});
  const formBtnLoading = ref(false);
  // 左字段 + 右树两栏，需要比原来更宽
  const dialogWidth = computed(() => adaModalWidth(1080));

  // 功能授权（套餐 → 菜单集合）
  const menuTree = ref<any[]>([]);
  const menuIds = ref<number[]>([]);
  const moduleGroups = ref<PackageModuleGroup[]>([]);
  const pattern = ref('');

  interface PackageModuleGroup {
    name: string;
    label: string;
    version: string;
    scope: string;
    brief: string;
    rootMenuId: number;
    menuIds: number[];
  }

  function onCheckedMenu(keys: number[]) {
    menuIds.value = keys ?? [];
  }

  function moduleState(group: PackageModuleGroup) {
    const selected = new Set(menuIds.value);
    const count = group.menuIds.filter((id) => selected.has(id)).length;
    return {
      all: group.menuIds.length > 0 && count === group.menuIds.length,
      partial: count > 0 && count < group.menuIds.length,
    };
  }

  function toggleModule(group: PackageModuleGroup, checked: boolean) {
    const selected = new Set(menuIds.value);
    group.menuIds.forEach((id) => {
      if (checked) {
        selected.add(id);
      } else {
        selected.delete(id);
      }
    });
    menuIds.value = Array.from(selected).sort((a, b) => a - b);
  }

  function selectAllModules() {
    const selected = new Set(menuIds.value);
    moduleGroups.value.forEach((group) => group.menuIds.forEach((id) => selected.add(id)));
    menuIds.value = Array.from(selected).sort((a, b) => a - b);
  }

  function clearAllModules() {
    const moduleMenuIds = new Set(moduleGroups.value.flatMap((group) => group.menuIds));
    menuIds.value = menuIds.value.filter((id) => !moduleMenuIds.has(id));
  }

  async function loadModuleGroups() {
    if (!hasPermission(['/package/moduleGroups'])) {
      moduleGroups.value = [];
      return;
    }
    try {
      const res = await ModuleGroups();
      moduleGroups.value = res?.list ?? [];
    } catch {
      moduleGroups.value = [];
    }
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
            // 新增时后端回填并返回 id；拿不到就跳过授权保存（下次编辑再配）。
            const pkgId = formValue.value.id > 0 ? formValue.value.id : (res?.id ?? 0);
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
      Promise.all([MaxSort(), loadMenuTree(), loadModuleGroups()])
        .then(([res]) => {
          formValue.value.sort = res?.sort ?? 0;
        })
        .finally(() => {
          loading.value = false;
        });
      return;
    }
    loading.value = true;
    Promise.all([
      View({ id: state.id }),
      loadMenuTree(),
      MenuIds({ id: state.id }),
      loadModuleGroups(),
    ])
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

<style lang="less" scoped>
  /* 右侧授权面板：固定高度 + 内部滚动，与左侧字段区视觉对齐 */
  .auth-panel {
    display: flex;
    flex-direction: column;
    height: 100%;
    min-height: 420px;

    &__header {
      display: flex;
      align-items: center;
      justify-content: space-between;
      padding-bottom: 8px;
      margin-bottom: 10px;
      border-bottom: 1px solid var(--n-border-color, #efeff5);
    }

    &__title {
      font-size: 15px;
      font-weight: 600;
    }

    &__tree {
      flex: 1 1 auto;
      max-height: 46vh;
      overflow: auto;
      padding: 4px;
      border: 1px solid var(--n-border-color, #efeff5);
      border-radius: 4px;
    }

    &__empty {
      padding: 60px 0;
    }
  }

  .module-groups {
    display: flex;
    flex-direction: column;
    gap: 8px;
    padding: 10px;
    margin-bottom: 12px;
    border: 1px solid var(--n-border-color, #efeff5);
    border-radius: 4px;

    &__header {
      display: flex;
      align-items: center;
      justify-content: space-between;
    }

    &__title {
      font-weight: 600;
    }

    &__item {
      display: flex;
      align-items: center;
      gap: 8px;
    }
  }

  /* 窄屏（左字段与右树改为上下堆叠）时不再限制高度，避免页面过长 */
  @media screen and (max-width: 992px) {
    .auth-panel {
      min-height: auto;

      &__tree {
        max-height: 320px;
      }
    }
  }
</style>
