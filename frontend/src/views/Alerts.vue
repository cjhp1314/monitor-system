<template>
  <div class="alerts-page">
    <div class="page-header">
      <h2>告警规则管理</h2>
      <el-button type="primary" @click="showCreateDialog = true">
        <el-icon><Plus /></el-icon>
        新建告警规则
      </el-button>
    </div>

    <el-table :data="alertRules" style="width: 100%" v-loading="loading">
      <el-table-column prop="name" label="规则名称" width="150" />
      <el-table-column prop="description" label="描述" />
      <el-table-column prop="metric" label="指标" width="120" />
      <el-table-column label="条件" width="120">
        <template #default="scope">
          {{ scope.row.condition }} {{ scope.row.threshold }}
        </template>
      </el-table-column>
      <el-table-column prop="duration" label="持续时间(秒)" width="120" />
      <el-table-column label="状态" width="100">
        <template #default="scope">
          <el-tag :type="scope.row.enabled ? 'success' : 'info'">
            {{ scope.row.enabled ? '启用' : '禁用' }}
          </el-tag>
        </template>
      </el-table-column>
      <el-table-column label="操作" width="200">
        <template #default="scope">
          <el-button size="small" @click="editAlert(scope.row)">编辑</el-button>
          <el-button
            size="small"
            type="danger"
            @click="deleteAlert(scope.row.id)"
          >
            删除
          </el-button>
        </template>
      </el-table-column>
    </el-table>

    <!-- 创建/编辑对话框 -->
    <el-dialog
      v-model="showCreateDialog"
      :title="editingAlert ? '编辑告警规则' : '新建告警规则'"
      width="600px"
    >
      <el-form
        ref="alertFormRef"
        :model="alertForm"
        :rules="alertRulesForm"
        label-width="100px"
      >
        <el-form-item label="规则名称" prop="name">
          <el-input v-model="alertForm.name" placeholder="请输入规则名称" />
        </el-form-item>
        <el-form-item label="描述" prop="description">
          <el-input
            v-model="alertForm.description"
            type="textarea"
            placeholder="请输入描述"
          />
        </el-form-item>
        <el-form-item label="指标" prop="metric">
          <el-input v-model="alertForm.metric" placeholder="如: cpu_usage" />
        </el-form-item>
        <el-form-item label="条件" prop="condition">
          <el-select v-model="alertForm.condition" placeholder="请选择条件">
            <el-option label="大于 >" value=">" />
            <el-option label="小于 <" value="<" />
            <el-option label="大于等于 >=" value=">=" />
            <el-option label="小于等于 <=" value="<=" />
            <el-option label="等于 ==" value="==" />
          </el-select>
        </el-form-item>
        <el-form-item label="阈值" prop="threshold">
          <el-input-number
            v-model="alertForm.threshold"
            :precision="2"
            style="width: 100%"
          />
        </el-form-item>
        <el-form-item label="持续时间(秒)" prop="duration">
          <el-input-number
            v-model="alertForm.duration"
            :min="1"
            style="width: 100%"
          />
        </el-form-item>
        <el-form-item label="启用">
          <el-switch v-model="alertForm.enabled" />
        </el-form-item>
      </el-form>
      <template #footer>
        <el-button @click="showCreateDialog = false">取消</el-button>
        <el-button type="primary" @click="saveAlert" :loading="saving">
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

const alertRules = ref([])
const loading = ref(false)
const saving = ref(false)
const showCreateDialog = ref(false)
const editingAlert = ref(null)
const alertFormRef = ref()

const alertForm = reactive({
  name: '',
  description: '',
  metric: '',
  condition: '>',
  threshold: 0,
  duration: 60,
  enabled: true
})

const alertRulesForm = {
  name: [{ required: true, message: '请输入规则名称', trigger: 'blur' }],
  metric: [{ required: true, message: '请输入指标', trigger: 'blur' }],
  condition: [{ required: true, message: '请选择条件', trigger: 'change' }],
  threshold: [{ required: true, message: '请输入阈值', trigger: 'blur' }],
  duration: [{ required: true, message: '请输入持续时间', trigger: 'blur' }]
}

onMounted(() => {
  loadAlerts()
})

const loadAlerts = async () => {
  loading.value = true
  try {
    const response = await api.get('/alerts')
    alertRules.value = response.data
  } catch (error) {
    ElMessage.error('加载告警规则失败')
  } finally {
    loading.value = false
  }
}

const resetForm = () => {
  alertForm.name = ''
  alertForm.description = ''
  alertForm.metric = ''
  alertForm.condition = '>'
  alertForm.threshold = 0
  alertForm.duration = 60
  alertForm.enabled = true
  editingAlert.value = null
}

const editAlert = (alert) => {
  editingAlert.value = alert
  alertForm.name = alert.name
  alertForm.description = alert.description
  alertForm.metric = alert.metric
  alertForm.condition = alert.condition
  alertForm.threshold = alert.threshold
  alertForm.duration = alert.duration
  alertForm.enabled = alert.enabled
  showCreateDialog.value = true
}

const saveAlert = async () => {
  if (!alertFormRef.value) return

  await alertFormRef.value.validate(async (valid) => {
    if (valid) {
      saving.value = true
      try {
        if (editingAlert.value) {
          await api.put(`/alerts/${editingAlert.value.id}`, alertForm)
          ElMessage.success('更新成功')
        } else {
          await api.post('/alerts', alertForm)
          ElMessage.success('创建成功')
        }
        showCreateDialog.value = false
        resetForm()
        loadAlerts()
      } catch (error) {
        ElMessage.error(error.response?.data?.error || '保存失败')
      } finally {
        saving.value = false
      }
    }
  })
}

const deleteAlert = async (id) => {
  try {
    await ElMessageBox.confirm('确定要删除这条告警规则吗？', '提示', {
      confirmButtonText: '确定',
      cancelButtonText: '取消',
      type: 'warning'
    })
    await api.delete(`/alerts/${id}`)
    ElMessage.success('删除成功')
    loadAlerts()
  } catch (error) {
    if (error !== 'cancel') {
      ElMessage.error('删除失败')
    }
  }
}
</script>

<style scoped>
.alerts-page {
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
</style>

