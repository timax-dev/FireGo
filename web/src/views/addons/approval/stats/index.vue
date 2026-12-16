<template>
  <div>
    <n-card :bordered="false" class="proCard">
      <div class="stats-toolbar">
        <n-radio-group v-model:value="range" size="small" @update:value="handleRangeChange">
          <n-radio-button v-for="r in ranges" :key="r.value" :value="r.value">
            {{ r.label }}
          </n-radio-button>
        </n-radio-group>
        <template v-if="range === 'custom'">
          <n-date-picker
            v-model:formatted-value="startDate"
            type="date"
            size="small"
            value-format="yyyy-MM-dd"
            placeholder="开始日期"
          />
          <n-date-picker
            v-model:formatted-value="endDate"
            type="date"
            size="small"
            value-format="yyyy-MM-dd"
            placeholder="结束日期"
          />
        </template>
        <n-space>
          <n-button size="small" type="primary" :loading="loading" @click="loadOverview">查询</n-button>
          <n-button size="small" :loading="exporting" @click="exportCsv">导出 CSV 报告</n-button>
        </n-space>
      </div>

      <n-spin :show="loading" description="请稍候...">
        <n-grid cols="1 s:2 m:4 l:4 xl:4 2xl:4" responsive="screen" :x-gap="12" :y-gap="12" class="kpi-grid">
          <n-gi>
            <n-card size="small" :bordered="false" class="kpi-card">
              <div class="kpi-label">待我审批</div>
              <div class="kpi-value">{{ overview.todoCount || 0 }}</div>
              <div class="kpi-sub">区间内发起 {{ overview.applicationInRange || 0 }} 单</div>
            </n-card>
          </n-gi>
          <n-gi>
            <n-card size="small" :bordered="false" class="kpi-card">
              <div class="kpi-label">区间已办</div>
              <div class="kpi-value">{{ overview.filteredCount || 0 }}</div>
              <div class="kpi-sub">今日完成 {{ overview.todayCompleted || 0 }} 单</div>
            </n-card>
          </n-gi>
          <n-gi>
            <n-card size="small" :bordered="false" class="kpi-card">
              <div class="kpi-label">驳回数量</div>
              <div class="kpi-value">{{ overview.rejectedCount || 0 }}</div>
              <div class="kpi-sub">驳回率 {{ formatRate(overview.rejectionRate) }}</div>
            </n-card>
          </n-gi>
          <n-gi>
            <n-card size="small" :bordered="false" class="kpi-card">
              <div class="kpi-label">超时数量</div>
              <div class="kpi-value">{{ overview.overtimeCount || 0 }}</div>
              <div class="kpi-sub">超时率 {{ formatRate(overview.overtimeRate) }}</div>
            </n-card>
          </n-gi>
        </n-grid>

        <n-grid cols="1 s:1 m:2 l:2 xl:2 2xl:2" responsive="screen" :x-gap="12" :y-gap="12" class="chart-grid">
          <n-gi>
            <n-card title="审批完成趋势" size="small" :bordered="false">
              <div ref="trendChartRef" class="chart-box"></div>
            </n-card>
          </n-gi>
          <n-gi>
            <n-card title="流程类型分布" size="small" :bordered="false">
              <div ref="typeChartRef" class="chart-box"></div>
            </n-card>
          </n-gi>
        </n-grid>

        <n-card title="审批效率指标" size="small" :bordered="false" class="efficiency-card">
          <n-grid cols="1 s:2 m:3 l:5 xl:5 2xl:5" responsive="screen" :x-gap="12" :y-gap="12">
            <n-gi>
              <div class="eff-item">
                <span class="eff-label">平均耗时</span>
                <span class="eff-value">{{ formatDuration(overview.avgDuration) }}</span>
              </div>
            </n-gi>
            <n-gi>
              <div class="eff-item">
                <span class="eff-label">最快耗时</span>
                <span class="eff-value">{{ formatDuration(overview.minDuration) }}</span>
              </div>
            </n-gi>
            <n-gi>
              <div class="eff-item">
                <span class="eff-label">最慢耗时</span>
                <span class="eff-value">{{ formatDuration(overview.maxDuration) }}</span>
              </div>
            </n-gi>
            <n-gi>
              <div class="eff-item">
                <span class="eff-label">本月完成</span>
                <span class="eff-value">{{ overview.monthCompleted || 0 }}</span>
              </div>
            </n-gi>
            <n-gi>
              <div class="eff-item">
                <span class="eff-label">抄送数量</span>
                <span class="eff-value">{{ overview.ccCount || 0 }}</span>
              </div>
            </n-gi>
          </n-grid>
        </n-card>
      </n-spin>
    </n-card>
  </div>
</template>

<script lang="ts" setup>
  import { onBeforeUnmount, onMounted, reactive, ref, nextTick } from 'vue';
  import * as echarts from 'echarts';
  import { useMessage } from 'naive-ui';
  import { StatsOverview, StatsExport } from '@/api/addons/approval';

  const message = useMessage();
  const loading = ref(false);
  const exporting = ref(false);
  const range = ref('month');
  const startDate = ref<string | null>(null);
  const endDate = ref<string | null>(null);
  const trendChartRef = ref<HTMLElement | null>(null);
  const typeChartRef = ref<HTMLElement | null>(null);
  let trendChart: any = null;
  let typeChart: any = null;

  const ranges = [
    { label: '今日', value: 'today' },
    { label: '本周', value: 'week' },
    { label: '本月', value: 'month' },
    { label: '本季', value: 'quarter' },
    { label: '本年', value: 'year' },
    { label: '自定义', value: 'custom' },
  ];

  const overview = reactive<Record<string, any>>({
    todoCount: 0,
    doneCount: 0,
    ccCount: 0,
    myApplicationCount: 0,
    totalCount: 0,
    applicationInRange: 0,
    filteredCount: 0,
    todayCompleted: 0,
    weekCompleted: 0,
    monthCompleted: 0,
    avgDuration: 0,
    minDuration: 0,
    maxDuration: 0,
    overtimeCount: 0,
    overtimeRate: 0,
    rejectedCount: 0,
    rejectionRate: 0,
    trendData: [],
    typeDistribution: [],
  });

  function buildParams() {
    const params: Record<string, any> = { range: range.value };
    if (range.value === 'custom') {
      if (startDate.value) params.startDate = startDate.value;
      if (endDate.value) params.endDate = endDate.value;
    }
    return params;
  }

  function formatRate(v: any) {
    const n = Number(v || 0);
    return `${n.toFixed(1)}%`;
  }

  function formatDuration(ms: any) {
    const n = Number(ms || 0);
    if (n <= 0) return '0 分钟';
    if (n < 60 * 1000) return `${Math.round(n / 1000)} 秒`;
    if (n < 60 * 60 * 1000) return `${Math.round(n / 60000)} 分钟`;
    if (n < 24 * 60 * 60 * 1000) return `${(n / 3600000).toFixed(1)} 小时`;
    return `${(n / 86400000).toFixed(1)} 天`;
  }

  function renderCharts() {
    if (trendChartRef.value) {
      if (!trendChart) trendChart = echarts.init(trendChartRef.value);
      const trend = overview.trendData || [];
      trendChart.setOption({
        tooltip: { trigger: 'axis' },
        grid: { left: 40, right: 20, top: 30, bottom: 30 },
        xAxis: { type: 'category', data: trend.map((t: any) => String(t.date || '')) },
        yAxis: { type: 'value', minInterval: 1 },
        series: [
          {
            name: '完成数量',
            type: 'line',
            smooth: true,
            areaStyle: {},
            data: trend.map((t: any) => Number(t.count || 0)),
          },
        ],
      });
    }
    if (typeChartRef.value) {
      if (!typeChart) typeChart = echarts.init(typeChartRef.value);
      const dist = overview.typeDistribution || [];
      typeChart.setOption({
        tooltip: { trigger: 'item' },
        legend: { bottom: 0 },
        series: [
          {
            name: '流程类型',
            type: 'pie',
            radius: ['35%', '65%'],
            data: dist.map((d: any) => ({
              name: String(d.type || '其他'),
              value: Number(d.count || 0),
            })),
          },
        ],
      });
    }
  }

  function loadOverview() {
    if (range.value === 'custom' && (!startDate.value || !endDate.value)) {
      message.warning('请选择自定义开始与结束日期');
      return;
    }
    loading.value = true;
    StatsOverview(buildParams())
      .then((res) => {
        const d = res || {};
        overview.todoCount = d.todoCount ?? d.TodoCount ?? 0;
        overview.doneCount = d.doneCount ?? d.DoneCount ?? 0;
        overview.ccCount = d.ccCount ?? d.CcCount ?? 0;
        overview.myApplicationCount = d.myApplicationCount ?? d.MyApplicationCount ?? 0;
        overview.totalCount = d.totalCount ?? d.TotalCount ?? 0;
        overview.applicationInRange = d.applicationInRange ?? d.ApplicationInRange ?? 0;
        overview.filteredCount = d.filteredCount ?? d.FilteredCount ?? 0;
        overview.todayCompleted = d.todayCompleted ?? d.TodayCompleted ?? 0;
        overview.weekCompleted = d.weekCompleted ?? d.WeekCompleted ?? 0;
        overview.monthCompleted = d.monthCompleted ?? d.MonthCompleted ?? 0;
        overview.avgDuration = d.avgDuration ?? d.AvgDuration ?? 0;
        overview.minDuration = d.minDuration ?? d.MinDuration ?? 0;
        overview.maxDuration = d.maxDuration ?? d.MaxDuration ?? 0;
        overview.overtimeCount = d.overtimeCount ?? d.OvertimeCount ?? 0;
        overview.overtimeRate = d.overtimeRate ?? d.OvertimeRate ?? 0;
        overview.rejectedCount = d.rejectedCount ?? d.RejectedCount ?? 0;
        overview.rejectionRate = d.rejectionRate ?? d.RejectionRate ?? 0;
        overview.trendData = d.trendData || d.TrendData || [];
        overview.typeDistribution = d.typeDistribution || d.TypeDistribution || [];
        nextTick(() => renderCharts());
      })
      .finally(() => {
        loading.value = false;
      });
  }

  function handleRangeChange() {
    if (range.value === 'custom') return;
    loadOverview();
  }

  function exportCsv() {
    if (range.value === 'custom' && (!startDate.value || !endDate.value)) {
      message.warning('请选择自定义开始与结束日期');
      return;
    }
    exporting.value = true;
    StatsExport(buildParams())
      .then((res) => {
        const content = res?.content || '';
        const blob = new Blob([content], { type: 'text/csv;charset=utf-8' });
        const url = URL.createObjectURL(blob);
        const link = document.createElement('a');
        link.href = url;
        link.download = res?.filename || 'approval_stats.csv';
        document.body.appendChild(link);
        link.click();
        document.body.removeChild(link);
        URL.revokeObjectURL(url);
        message.success('统计报告已导出');
      })
      .finally(() => {
        exporting.value = false;
      });
  }

  function handleResize() {
    trendChart?.resize();
    typeChart?.resize();
  }

  onMounted(() => {
    loadOverview();
    window.addEventListener('resize', handleResize);
  });

  onBeforeUnmount(() => {
    window.removeEventListener('resize', handleResize);
    trendChart?.dispose();
    typeChart?.dispose();
    trendChart = null;
    typeChart = null;
  });
</script>

<style lang="less" scoped>
  .stats-toolbar {
    display: flex;
    align-items: center;
    flex-wrap: wrap;
    gap: 10px;
    margin-bottom: 16px;
  }

  .kpi-grid {
    margin-bottom: 12px;
  }

  .kpi-card {
    background: #fafafa;
  }

  .kpi-label {
    font-size: 13px;
    color: #8c8c8c;
    margin-bottom: 8px;
  }

  .kpi-value {
    font-size: 26px;
    font-weight: 600;
    color: #333;
    margin-bottom: 6px;
  }

  .kpi-sub {
    font-size: 12px;
    color: #bfbfbf;
  }

  .chart-grid {
    margin-bottom: 12px;
  }

  .chart-box {
    width: 100%;
    height: 280px;
  }

  .efficiency-card {
    margin-top: 4px;
  }

  .eff-item {
    display: flex;
    flex-direction: column;
    gap: 6px;
    padding: 10px;
    background: #fafafa;
    border-radius: 4px;
  }

  .eff-label {
    font-size: 12px;
    color: #8c8c8c;
  }

  .eff-value {
    font-size: 16px;
    font-weight: 600;
    color: #333;
  }
</style>
