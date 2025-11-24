<template>
  <div class="dashboard">
    <h2>监控仪表板</h2>
    
    <el-card class="metrics-card">
      <template #header>
        <div class="card-header">
          <span>选择指标</span>
          <el-select v-model="selectedMetric" placeholder="请选择指标" style="width: 200px">
            <el-option
              v-for="metric in metrics"
              :key="metric"
              :label="metric"
              :value="metric"
            />
          </el-select>
          <el-button type="primary" @click="loadMetrics" :loading="loading">
            查询
          </el-button>
        </div>
      </template>
      <v-chart
        class="chart"
        :option="chartOption"
        autoresize
        v-if="chartOption"
      />
    </el-card>
  </div>
</template>

<script setup>
import { ref, onMounted } from 'vue'
import { use } from 'echarts/core'
import { CanvasRenderer } from 'echarts/renderers'
import { LineChart } from 'echarts/charts'
import {
  TitleComponent,
  TooltipComponent,
  LegendComponent,
  GridComponent
} from 'echarts/components'
import VChart from 'vue-echarts'
import api from '@/utils/api'
import { ElMessage } from 'element-plus'

use([
  CanvasRenderer,
  LineChart,
  TitleComponent,
  TooltipComponent,
  LegendComponent,
  GridComponent
])

const metrics = ref([])
const selectedMetric = ref('cpu_usage')
const loading = ref(false)
const chartOption = ref(null)

onMounted(async () => {
  await loadMetricsList()
  await loadMetrics()
})

const loadMetricsList = async () => {
  try {
    const response = await api.get('/metrics/list')
    metrics.value = response.data.metrics || []
    if (metrics.value.length > 0 && !selectedMetric.value) {
      selectedMetric.value = metrics.value[0]
    }
  } catch (error) {
    ElMessage.error('加载指标列表失败')
  }
}

const loadMetrics = async () => {
  if (!selectedMetric.value) {
    ElMessage.warning('请先选择指标')
    return
  }

  loading.value = true
  try {
    const end = new Date()
    const start = new Date(end.getTime() - 3600 * 1000) // 最近1小时

    const response = await api.get('/metrics/query', {
      params: {
        query: selectedMetric.value,
        start: start.toISOString(),
        end: end.toISOString()
      }
    })

    const data = response.data
    if (data.status === 'success' && data.data?.result?.length > 0) {
      const result = data.data.result[0]
      const times = result.values.map(v => new Date(v[0] * 1000))
      const values = result.values.map(v => v[1])

      chartOption.value = {
        title: {
          text: selectedMetric.value,
          left: 'center'
        },
        tooltip: {
          trigger: 'axis',
          formatter: (params) => {
            const param = params[0]
            return `${param.name}<br/>${param.seriesName}: ${param.value}`
          }
        },
        xAxis: {
          type: 'category',
          data: times.map(t => t.toLocaleTimeString())
        },
        yAxis: {
          type: 'value'
        },
        series: [
          {
            name: selectedMetric.value,
            type: 'line',
            data: values,
            smooth: true,
            areaStyle: {}
          }
        ]
      }
    } else {
      ElMessage.warning('暂无数据')
      chartOption.value = {
        title: {
          text: selectedMetric.value,
          left: 'center'
        },
        xAxis: { type: 'category', data: [] },
        yAxis: { type: 'value' },
        series: [{ type: 'line', data: [] }]
      }
    }
  } catch (error) {
    ElMessage.error('加载监控数据失败: ' + (error.response?.data?.error || error.message))
  } finally {
    loading.value = false
  }
}
</script>

<style scoped>
.dashboard h2 {
  margin-bottom: 20px;
}

.metrics-card {
  margin-top: 20px;
}

.card-header {
  display: flex;
  justify-content: space-between;
  align-items: center;
  gap: 10px;
}

.chart {
  height: 400px;
  width: 100%;
}
</style>

