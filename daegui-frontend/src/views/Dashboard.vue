<template>
  <div class="dashboard">
    <el-row :gutter="20">
      <el-col :span="24">
        <el-card shadow="hover" class="status-card">
          <template #header>
            <div class="card-header">
              <span>Dae 服务状态</span>
              <el-button type="primary" :icon="Refresh" circle @click="fetchStatus" :loading="loading" />
            </div>
          </template>
          
          <div class="status-indicator">
            <el-tag :type="statusType" effect="dark" size="large" class="status-tag">
              {{ statusText }}
            </el-tag>
          </div>
        </el-card>
      </el-col>
    </el-row>

    <el-row :gutter="20" style="margin-top: 20px;">
      <el-col :span="24">
        <el-card shadow="hover">
          <template #header>
            <div class="card-header">
              <span>最近运行日志</span>
              <el-button size="small" @click="fetchLogs" :loading="logLoading">刷新日志</el-button>
            </div>
          </template>
          <div class="terminal-box">
            <pre>{{ logs || '暂无日志...' }}</pre>
          </div>
        </el-card>
      </el-col>
    </el-row>
  </div>
</template>

<script setup>
import { ref, computed, onMounted } from 'vue'
import { Refresh } from '@element-plus/icons-vue'
import axios from 'axios'
import { ElMessage } from 'element-plus'

// 生产环境走同源 /api，开发环境可通过 VITE_API_BASE 覆盖
const API_BASE = import.meta.env.VITE_API_BASE || '/api'

const rawStatus = ref('unknown')
const logs = ref('')
const loading = ref(false)
const logLoading = ref(false)

// 计算状态标签的颜色和文本
const statusType = computed(() => {
  if (rawStatus.value === 'active') return 'success'
  if (rawStatus.value === 'inactive') return 'info'
  if (rawStatus.value === 'failed') return 'danger'
  return 'warning'
})

const statusText = computed(() => {
  if (rawStatus.value === 'active') return '运行中 (Active)'
  if (rawStatus.value === 'inactive') return '已停止 (Inactive)'
  if (rawStatus.value === 'failed') return '启动失败 (Failed)'
  return '获取中...'
})

// 获取服务状态
const fetchStatus = async () => {
  loading.value = true
  try {
    const res = await axios.get(`${API_BASE}/status`)
    rawStatus.value = res.data.status
  } catch (error) {
    ElMessage.error('无法连接到后端服务')
    rawStatus.value = 'error'
  } finally {
    loading.value = false
  }
}

// 获取系统日志
const fetchLogs = async () => {
  logLoading.value = true
  try {
    const res = await axios.get(`${API_BASE}/logs`)
    logs.value = res.data.logs
  } catch (error) {
    ElMessage.error('获取日志失败')
  } finally {
    logLoading.value = false
  }
}

// 页面加载时自动获取一次数据
onMounted(() => {
  fetchStatus()
  fetchLogs()
})
</script>

<style scoped>
.card-header {
  display: flex;
  justify-content: space-between;
  align-items: center;
}
.status-indicator {
  display: flex;
  justify-content: center;
  padding: 20px 0;
}
.status-tag {
  font-size: 18px;
  padding: 15px 30px;
}
.terminal-box {
  background-color: #1e1e1e;
  color: #a6e22e;
  padding: 15px;
  border-radius: 4px;
  height: 400px;
  overflow-y: auto;
  font-family: "Courier New", Courier, monospace;
}
.terminal-box pre {
  margin: 0;
  white-space: pre-wrap;
  word-wrap: break-word;
}
</style>
