<template>
  <div class="hosts-page">
    <div class="page-header">
      <h2>主机管理</h2>
      <el-button type="primary" @click="showCreateDialog = true">
        <el-icon><Plus /></el-icon>
        添加主机
      </el-button>
    </div>

    <el-table :data="hosts" style="width: 100%" v-loading="loading">
      <el-table-column prop="hostname" label="主机名" width="150" />
      <el-table-column prop="ip" label="IP地址" width="130" />
      <el-table-column prop="status" label="状态" width="100">
        <template #default="scope">
          <el-tag :type="getStatusType(scope.row.status)">
            {{ getStatusText(scope.row.status) }}
          </el-tag>
        </template>
      </el-table-column>
      <el-table-column prop="cpu_cores" label="CPU核数" width="100" />
      <el-table-column prop="cpu_usage" label="CPU使用率" width="120">
        <template #default="scope">
          <span :class="getUsageClass(scope.row.cpu_usage)">
            {{ scope.row.cpu_usage?.toFixed(2) || '0.00' }}%
          </span>
        </template>
      </el-table-column>
      <el-table-column prop="memory_gb" label="内存(GB)" width="110">
        <template #default="scope">
          {{ scope.row.memory_gb }} GB
        </template>
      </el-table-column>
      <el-table-column prop="memory_usage" label="内存使用率" width="120">
        <template #default="scope">
          <span :class="getUsageClass(scope.row.memory_usage)">
            {{ scope.row.memory_usage?.toFixed(2) || '0.00' }}%
          </span>
        </template>
      </el-table-column>
      <el-table-column prop="disk_usage" label="根分区使用率" width="140">
        <template #default="scope">
          <span :class="getUsageClass(scope.row.disk_usage)">
            {{ scope.row.disk_usage?.toFixed(2) || '0.00' }}%
          </span>
        </template>
      </el-table-column>
      <el-table-column prop="created_at" label="创建时间" width="180">
        <template #default="scope">
          {{ formatDate(scope.row.created_at) }}
        </template>
      </el-table-column>
      <el-table-column label="操作" width="200" fixed="right">
        <template #default="scope">
          <el-button size="small" @click="editHost(scope.row)">编辑</el-button>
          <el-button
            size="small"
            type="danger"
            @click="deleteHost(scope.row.id)"
          >
            删除
          </el-button>
        </template>
      </el-table-column>
    </el-table>

    <!-- 创建/编辑对话框 -->
    <el-dialog
      v-model="showCreateDialog"
      :title="editingHost ? '编辑主机' : '添加主机'"
      width="600px"
    >
      <el-form
        ref="hostFormRef"
        :model="hostForm"
        :rules="hostRules"
        label-width="100px"
      >
        <el-form-item label="主机名" prop="hostname">
          <el-input v-model="hostForm.hostname" placeholder="请输入主机名" />
        </el-form-item>
        <el-form-item label="IP地址" prop="ip">
          <el-input v-model="hostForm.ip" placeholder="如: 192.168.1.100" />
        </el-form-item>
        <el-form-item label="CPU核数" prop="cpu_cores">
          <el-input-number
            v-model="hostForm.cpu_cores"
            :min="1"
            :max="128"
            style="width: 100%"
          />
        </el-form-item>
        <el-form-item label="内存(GB)" prop="memory_gb">
          <el-input-number
            v-model="hostForm.memory_gb"
            :min="0.1"
            :precision="2"
            :step="0.1"
            style="width: 100%"
          />
        </el-form-item>
        <el-form-item label="状态">
          <el-select v-model="hostForm.status" placeholder="请选择状态" style="width: 100%">
            <el-option label="UP" :value="0" />
            <el-option label="DOWN" :value="1" />
            <el-option label="未知" :value="2" />
          </el-select>
        </el-form-item>
        <el-form-item label="CPU使用率(%)">
          <el-input-number
            v-model="hostForm.cpu_usage"
            :min="0"
            :max="100"
            :precision="2"
            :step="0.1"
            style="width: 100%"
          />
        </el-form-item>
        <el-form-item label="内存使用率(%)">
          <el-input-number
            v-model="hostForm.memory_usage"
            :min="0"
            :max="100"
            :precision="2"
            :step="0.1"
            style="width: 100%"
          />
        </el-form-item>
        <el-form-item label="根分区使用率(%)">
          <el-input-number
            v-model="hostForm.disk_usage"
            :min="0"
            :max="100"
            :precision="2"
            :step="0.1"
            style="width: 100%"
          />
        </el-form-item>
      </el-form>
      <template #footer>
        <el-button @click="showCreateDialog = false">取消</el-button>
        <el-button type="primary" @click="saveHost" :loading="saving">
          保存
        </el-button>
      </template>
    </el-dialog>
  </div>
</template>

<script setup>
import { ref, reactive, onMounted } from 'vue'
import { ElMessage, ElMessageBox } from 'element-plus'
import { Plus } from '@element-plus/icons-vue'
import api from '@/utils/api'

const hosts = ref([])
const loading = ref(false)
const saving = ref(false)
const showCreateDialog = ref(false)
const editingHost = ref(null)
const hostFormRef = ref()

const hostForm = reactive({
  hostname: '',
  ip: '',
  cpu_cores: 1,
  memory_gb: 1.0,
  status: 2, // 默认未知
  cpu_usage: 0,
  memory_usage: 0,
  disk_usage: 0
})

// IP地址验证函数
const validateIP = (rule, value, callback) => {
  const ipRegex = /^(\d{1,3}\.){3}\d{1,3}$/
  if (!value) {
    callback(new Error('请输入IP地址'))
  } else if (!ipRegex.test(value)) {
    callback(new Error('请输入有效的IP地址'))
  } else {
    const parts = value.split('.')
    const valid = parts.every(part => {
      const num = parseInt(part, 10)
      return num >= 0 && num <= 255
    })
    if (valid) {
      callback()
    } else {
      callback(new Error('IP地址格式不正确'))
    }
  }
}

const hostRules = {
  hostname: [{ required: true, message: '请输入主机名', trigger: 'blur' }],
  ip: [{ required: true, validator: validateIP, trigger: 'blur' }],
  cpu_cores: [{ required: true, message: '请输入CPU核数', trigger: 'blur' }],
  memory_gb: [{ required: true, message: '请输入内存大小', trigger: 'blur' }]
}

onMounted(() => {
  loadHosts()
})

const formatDate = (dateString) => {
  if (!dateString) return ''
  const date = new Date(dateString)
  return date.toLocaleString('zh-CN', {
    year: 'numeric',
    month: '2-digit',
    day: '2-digit',
    hour: '2-digit',
    minute: '2-digit',
    second: '2-digit'
  })
}

const loadHosts = async () => {
  loading.value = true
  try {
    const response = await api.get('/hosts')
    hosts.value = response.data
  } catch (error) {
    ElMessage.error('加载主机列表失败')
  } finally {
    loading.value = false
  }
}

const resetForm = () => {
  hostForm.hostname = ''
  hostForm.ip = ''
  hostForm.cpu_cores = 1
  hostForm.memory_gb = 1.0
  hostForm.status = 2
  hostForm.cpu_usage = 0
  hostForm.memory_usage = 0
  hostForm.disk_usage = 0
  editingHost.value = null
}

const editHost = (host) => {
  editingHost.value = host
  hostForm.hostname = host.hostname
  hostForm.ip = host.ip
  hostForm.cpu_cores = host.cpu_cores
  hostForm.memory_gb = host.memory_gb
  hostForm.status = host.status !== undefined ? host.status : 2
  hostForm.cpu_usage = host.cpu_usage || 0
  hostForm.memory_usage = host.memory_usage || 0
  hostForm.disk_usage = host.disk_usage || 0
  showCreateDialog.value = true
}

const saveHost = async () => {
  if (!hostFormRef.value) return

  await hostFormRef.value.validate(async (valid) => {
    if (valid) {
      saving.value = true
      try {
        if (editingHost.value) {
          await api.put(`/hosts/${editingHost.value.id}`, hostForm)
          ElMessage.success('更新成功')
        } else {
          await api.post('/hosts', hostForm)
          ElMessage.success('创建成功')
        }
        showCreateDialog.value = false
        resetForm()
        loadHosts()
      } catch (error) {
        ElMessage.error(error.response?.data?.error || '保存失败')
      } finally {
        saving.value = false
      }
    }
  })
}

const deleteHost = async (id) => {
  try {
    await ElMessageBox.confirm('确定要删除这台主机吗？', '提示', {
      confirmButtonText: '确定',
      cancelButtonText: '取消',
      type: 'warning'
    })
    await api.delete(`/hosts/${id}`)
    ElMessage.success('删除成功')
    loadHosts()
  } catch (error) {
    if (error !== 'cancel') {
      ElMessage.error('删除失败')
    }
  }
}

// 获取状态文本
const getStatusText = (status) => {
  const statusMap = {
    0: 'UP',
    1: 'DOWN',
    2: '未知'
  }
  return statusMap[status] || '未知'
}

// 获取状态类型（用于标签颜色）
const getStatusType = (status) => {
  const typeMap = {
    0: 'success', // UP - 绿色
    1: 'danger',  // DOWN - 红色
    2: 'info'     // 未知 - 灰色
  }
  return typeMap[status] || 'info'
}

// 根据使用率获取CSS类名
const getUsageClass = (usage) => {
  const value = usage || 0
  if (value < 60) {
    return 'usage-low' // 绿色
  } else if (value < 80) {
    return 'usage-medium' // 黄色
  } else {
    return 'usage-high' // 红色
  }
}
</script>

<style scoped>
.hosts-page {
  background: white;
  padding: 20px;
  border-radius: 4px;
}

.page-header {
  display: flex;
  justify-content: space-between;
  align-items: center;
  margin-bottom: 20px;
}

.page-header h2 {
  margin: 0;
}

/* 使用率颜色样式 */
.usage-low {
  display: inline-block;
  padding: 2px 8px;
  border-radius: 4px;
  background-color: #67c23a;
  color: white;
  font-weight: 500;
}

.usage-medium {
  display: inline-block;
  padding: 2px 8px;
  border-radius: 4px;
  background-color: #e6a23c;
  color: white;
  font-weight: 500;
}

.usage-high {
  display: inline-block;
  padding: 2px 8px;
  border-radius: 4px;
  background-color: #f56c6c;
  color: white;
  font-weight: 500;
}
</style>

