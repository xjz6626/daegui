<template>
  <div class="global-settings">
    <el-card shadow="hover">
      <template #header>
        <div class="card-header">
          <span>配置编辑器</span>
          <div class="header-actions">
            <el-button :disabled="loading || saving" @click="fetchConfig">重新加载</el-button>
            <el-button type="primary" :loading="saving" :disabled="loading" @click="saveConfig">
              保存并应用
            </el-button>
          </div>
        </div>
      </template>

      <el-alert
        type="info"
        show-icon
        :closable="false"
        title="支持两种编辑方式：常用参数用表单编辑；复杂配置可切到 JSON 直接修改全量配置。"
        style="margin-bottom: 16px"
      />

      <el-tabs v-model="activeTab" v-loading="loading">
        <el-tab-pane label="全局参数表单" name="global">
          <el-form :model="formData" label-width="220px">
            <el-divider content-position="left">基础设置</el-divider>

            <el-form-item label="日志级别 (log_level)">
              <el-select v-model="formData.log_level" placeholder="选择日志级别">
                <el-option label="error" value="error" />
                <el-option label="warn" value="warn" />
                <el-option label="info" value="info" />
                <el-option label="debug" value="debug" />
                <el-option label="trace" value="trace" />
              </el-select>
            </el-form-item>

            <el-form-item label="透明代理端口 (tproxy_port)">
              <el-input-number v-model="formData.tproxy_port" :min="1" :max="65535" />
            </el-form-item>

            <el-form-item label="保护代理端口 (tproxy_port_protect)">
              <el-switch v-model="formData.tproxy_port_protect" />
            </el-form-item>

            <el-form-item label="允许不安全 TLS (allow_insecure)">
              <el-switch v-model="formData.allow_insecure" />
              <div class="form-tip">非极端场景不建议开启。</div>
            </el-form-item>

            <el-form-item label="开启 MPTCP (mptcp)">
              <el-switch v-model="formData.mptcp" />
            </el-form-item>

            <el-divider content-position="left">接口与网络</el-divider>

            <el-form-item label="局域网接口 (lan_interface)">
              <el-select
                v-model="formData.lan_interface"
                multiple
                filterable
                allow-create
                default-first-option
                placeholder="例如: docker0, eth1 (输入后回车)"
                style="width: 100%"
              />
              <div class="form-tip">需要代理局域网设备时填写。</div>
            </el-form-item>

            <el-form-item label="广域网接口 (wan_interface)">
              <el-select
                v-model="formData.wan_interface"
                multiple
                filterable
                allow-create
                default-first-option
                placeholder="通常填 auto 即可"
                style="width: 100%"
              >
                <el-option label="auto" value="auto" />
              </el-select>
              <div class="form-tip">需要代理本机流量时填写。</div>
            </el-form-item>

            <el-form-item label="自动配置内核参数">
              <el-switch v-model="formData.auto_config_kernel_parameter" />
            </el-form-item>

            <el-divider content-position="left">健康检查与拨号</el-divider>

            <el-form-item label="TCP 检测地址 (tcp_check_url)">
              <el-input v-model="formData.tcp_check_url" placeholder="https://cp.cloudflare.com" />
            </el-form-item>

            <el-form-item label="TCP 检测方法 (tcp_check_http_method)">
              <el-select v-model="formData.tcp_check_http_method" placeholder="GET/HEAD/POST">
                <el-option label="GET" value="GET" />
                <el-option label="HEAD" value="HEAD" />
                <el-option label="POST" value="POST" />
              </el-select>
            </el-form-item>

            <el-form-item label="UDP 检测 DNS (udp_check_dns)">
              <el-input v-model="formData.udp_check_dns" placeholder="dns.google:53" />
            </el-form-item>

            <el-form-item label="检查间隔 (check_interval)">
              <el-input v-model="formData.check_interval" placeholder="10s" />
            </el-form-item>

            <el-form-item label="容错阈值 (check_tolerance)">
              <el-input v-model="formData.check_tolerance" placeholder="50ms" />
            </el-form-item>

            <el-form-item label="拨号模式 (dial_mode)">
              <el-select v-model="formData.dial_mode">
                <el-option label="ip" value="ip" />
                <el-option label="domain" value="domain" />
                <el-option label="domain+" value="domain+" />
                <el-option label="domain++" value="domain++" />
              </el-select>
            </el-form-item>
          </el-form>
        </el-tab-pane>

        <el-tab-pane label="节点 Node" name="node">
          <div class="section-actions">
            <el-button type="primary" plain @click="addNode">新增节点</el-button>
          </div>

          <el-empty v-if="!fullConfig.node.length" description="暂无节点，点击上方按钮新增" />

          <el-card
            v-for="(item, index) in fullConfig.node"
            :key="`node-${index}`"
            class="item-card"
            shadow="never"
          >
            <template #header>
              <div class="item-card-header">
                <span>节点 {{ index + 1 }}</span>
                <el-button type="danger" link @click="removeNode(index)">删除</el-button>
              </div>
            </template>

            <el-form label-width="100px">
              <el-form-item label="Tag">
                <el-input v-model="item.tag" placeholder="例如: hk_node_1" />
              </el-form-item>
              <el-form-item label="URL">
                <el-input v-model="item.url" type="textarea" :rows="2" placeholder="vless://..." />
              </el-form-item>
            </el-form>
          </el-card>
        </el-tab-pane>

        <el-tab-pane label="DNS" name="dns">
          <el-form label-width="240px">
            <el-form-item label="IP 版本偏好 (ipversion_prefer)">
              <el-input-number v-model="fullConfig.dns.ipversion_prefer" :min="0" :max="6" />
            </el-form-item>
          </el-form>

          <el-divider content-position="left">Upstream</el-divider>
          <div class="section-actions">
            <el-button type="primary" plain @click="addUpstream">新增 DNS 上游</el-button>
          </div>
          <el-empty v-if="!fullConfig.dns.upstream.length" description="暂无 DNS upstream" />
          <el-card
            v-for="(upstream, index) in fullConfig.dns.upstream"
            :key="`upstream-${index}`"
            class="item-card"
            shadow="never"
          >
            <template #header>
              <div class="item-card-header">
                <span>Upstream {{ index + 1 }}</span>
                <el-button type="danger" link @click="removeUpstream(index)">删除</el-button>
              </div>
            </template>

            <el-form label-width="100px">
              <el-form-item label="Tag">
                <el-input v-model="upstream.tag" placeholder="例如: googledns" />
              </el-form-item>
              <el-form-item label="URL">
                <el-input v-model="upstream.url" placeholder="例如: udp://dns.google:53" />
              </el-form-item>
            </el-form>
          </el-card>

          <el-divider content-position="left">Request 规则</el-divider>
          <el-form label-width="180px">
            <el-form-item label="Request Fallback">
              <el-input v-model="fullConfig.dns.routing.request.fallback" placeholder="例如: accept" />
            </el-form-item>
          </el-form>
          <div class="section-actions">
            <el-button type="primary" plain @click="addDnsRequestRule">新增 Request 规则</el-button>
          </div>
          <el-empty v-if="!fullConfig.dns.routing.request.rules.length" description="暂无 request 规则" />
          <el-row
            v-for="(rule, index) in fullConfig.dns.routing.request.rules"
            :key="`dns-request-${index}`"
            :gutter="10"
            class="rule-row"
          >
            <el-col :span="11">
              <el-input v-model="rule.condition" placeholder="条件，如 qtype(https)" />
            </el-col>
            <el-col :span="11">
              <el-input v-model="rule.target" placeholder="目标，如 reject" />
            </el-col>
            <el-col :span="2" class="rule-action">
              <el-button type="danger" link @click="removeDnsRequestRule(index)">删</el-button>
            </el-col>
          </el-row>

          <el-divider content-position="left">Response 规则</el-divider>
          <el-form label-width="180px">
            <el-form-item label="Response Fallback">
              <el-input v-model="fullConfig.dns.routing.response.fallback" placeholder="例如: accept" />
            </el-form-item>
          </el-form>
          <div class="section-actions">
            <el-button type="primary" plain @click="addDnsResponseRule">新增 Response 规则</el-button>
          </div>
          <el-empty v-if="!fullConfig.dns.routing.response.rules.length" description="暂无 response 规则" />
          <el-row
            v-for="(rule, index) in fullConfig.dns.routing.response.rules"
            :key="`dns-response-${index}`"
            :gutter="10"
            class="rule-row"
          >
            <el-col :span="11">
              <el-input v-model="rule.condition" placeholder="条件，如 upstream(googledns)" />
            </el-col>
            <el-col :span="11">
              <el-input v-model="rule.target" placeholder="目标，如 accept" />
            </el-col>
            <el-col :span="2" class="rule-action">
              <el-button type="danger" link @click="removeDnsResponseRule(index)">删</el-button>
            </el-col>
          </el-row>
        </el-tab-pane>

        <el-tab-pane label="Group" name="group">
          <div class="section-actions">
            <el-button type="primary" plain @click="addGroup">新增 Group</el-button>
          </div>

          <el-empty v-if="!fullConfig.group.length" description="暂无 Group" />
          <el-card
            v-for="(group, groupIndex) in fullConfig.group"
            :key="`group-${groupIndex}`"
            class="item-card"
            shadow="never"
          >
            <template #header>
              <div class="item-card-header">
                <span>Group {{ groupIndex + 1 }}</span>
                <el-button type="danger" link @click="removeGroup(groupIndex)">删除</el-button>
              </div>
            </template>

            <el-form label-width="100px">
              <el-form-item label="Tag">
                <el-input v-model="group.tag" placeholder="例如: my_proxy_group" />
              </el-form-item>
              <el-form-item label="Policy">
                <el-input v-model="group.policy" placeholder="例如: min_moving_avg" />
              </el-form-item>
            </el-form>

            <el-divider content-position="left">Filters</el-divider>
            <div class="section-actions section-actions-tight">
              <el-button type="primary" plain @click="addGroupFilter(groupIndex)">新增 Filter</el-button>
            </div>
            <el-empty v-if="!group.filters?.length" description="暂无 filter" />
            <el-row
              v-for="(filter, filterIndex) in group.filters"
              :key="`group-${groupIndex}-filter-${filterIndex}`"
              :gutter="10"
              class="rule-row"
            >
              <el-col :span="22">
                <el-input v-model="group.filters[filterIndex]" placeholder="例如: name(keyword: HK)" />
              </el-col>
              <el-col :span="2" class="rule-action">
                <el-button type="danger" link @click="removeGroupFilter(groupIndex, filterIndex)">删</el-button>
              </el-col>
            </el-row>
          </el-card>
        </el-tab-pane>

        <el-tab-pane label="Routing" name="routing">
          <el-form label-width="180px">
            <el-form-item label="Routing Fallback">
              <el-input v-model="fullConfig.routing.fallback" placeholder="例如: my_proxy_group" />
            </el-form-item>
          </el-form>

          <div class="section-actions">
            <el-button type="primary" plain @click="addRoutingRule">新增路由规则</el-button>
          </div>
          <el-empty v-if="!fullConfig.routing.rules.length" description="暂无 routing 规则" />

          <el-row
            v-for="(rule, index) in fullConfig.routing.rules"
            :key="`routing-${index}`"
            :gutter="10"
            class="rule-row"
          >
            <el-col :span="11">
              <el-input v-model="rule.condition" placeholder="条件，如 domain(geosite:cn)" />
            </el-col>
            <el-col :span="11">
              <el-input v-model="rule.target" placeholder="目标，如 direct" />
            </el-col>
            <el-col :span="2" class="rule-action">
              <el-button type="danger" link @click="removeRoutingRule(index)">删</el-button>
            </el-col>
          </el-row>
        </el-tab-pane>

        <el-tab-pane label="原始 JSON（全量配置）" name="json">
          <div class="json-actions">
            <el-button :disabled="saving" @click="syncJsonFromState">从当前状态刷新 JSON</el-button>
            <el-button :disabled="saving" @click="formatJson">格式化 JSON</el-button>
          </div>

          <el-input
            v-model="jsonEditor"
            type="textarea"
            :rows="22"
            resize="vertical"
            placeholder="在这里编辑完整配置 JSON"
          />
          <div class="form-tip" style="margin-top: 8px">
            JSON 模式可编辑完整配置（subscription、node、dns、group、routing）。
          </div>
        </el-tab-pane>
      </el-tabs>
    </el-card>
  </div>
</template>

<script setup>
import { ref, onMounted } from 'vue'
import { ElMessage } from 'element-plus'
import axios from 'axios'

const API_BASE = import.meta.env.VITE_API_BASE || '/api'
const activeTab = ref('global')
const loading = ref(false)
const saving = ref(false)

const createDefaultGlobal = () => ({
  tproxy_port: 12345,
  tproxy_port_protect: false,
  log_level: 'info',
  lan_interface: [],
  wan_interface: ['auto'],
  auto_config_kernel_parameter: true,
  tcp_check_url: '',
  tcp_check_http_method: 'GET',
  udp_check_dns: '',
  check_interval: '',
  check_tolerance: '',
  dial_mode: 'domain',
  allow_insecure: false,
  mptcp: false
})

const createEmptyConfig = () => ({
  global: createDefaultGlobal(),
  subscription: [],
  node: [],
  dns: {
    ipversion_prefer: 0,
    upstream: [],
    routing: {
      request: { rules: [], fallback: '' },
      response: { rules: [], fallback: '' }
    }
  },
  group: [],
  routing: { rules: [], fallback: '' }
})

const fullConfig = ref(createEmptyConfig())
const jsonEditor = ref('')
const formData = ref(createDefaultGlobal())

const normalizeArray = (value) => {
  if (!Array.isArray(value)) {
    return []
  }
  return value.filter((item) => typeof item === 'string' && item.trim() !== '')
}

const normalizeConfig = (payload) => {
  const normalized = {
    ...createEmptyConfig(),
    ...(payload || {})
  }

  normalized.global = {
    ...createDefaultGlobal(),
    ...(normalized.global || {})
  }
  normalized.global.lan_interface = normalizeArray(normalized.global.lan_interface)
  normalized.global.wan_interface = normalizeArray(normalized.global.wan_interface)

  normalized.subscription = Array.isArray(normalized.subscription) ? normalized.subscription : []
  normalized.node = Array.isArray(normalized.node) ? normalized.node : []
  normalized.group = Array.isArray(normalized.group) ? normalized.group : []

  const fallbackDns = createEmptyConfig().dns
  normalized.dns = normalized.dns || fallbackDns
  normalized.dns.upstream = Array.isArray(normalized.dns.upstream) ? normalized.dns.upstream : []
  normalized.dns.routing = normalized.dns.routing || fallbackDns.routing
  normalized.dns.routing.request = normalized.dns.routing.request || { rules: [], fallback: '' }
  normalized.dns.routing.response = normalized.dns.routing.response || { rules: [], fallback: '' }
  normalized.dns.routing.request.rules = Array.isArray(normalized.dns.routing.request.rules)
    ? normalized.dns.routing.request.rules
    : []
  normalized.dns.routing.response.rules = Array.isArray(normalized.dns.routing.response.rules)
    ? normalized.dns.routing.response.rules
    : []

  normalized.routing = normalized.routing || { rules: [], fallback: '' }
  normalized.routing.rules = Array.isArray(normalized.routing.rules) ? normalized.routing.rules : []

  normalized.dns.routing.request.rules = normalized.dns.routing.request.rules
    .map((item) => ({
      condition: item?.condition || '',
      target: item?.target || ''
    }))
  normalized.dns.routing.response.rules = normalized.dns.routing.response.rules
    .map((item) => ({
      condition: item?.condition || '',
      target: item?.target || ''
    }))
  normalized.routing.rules = normalized.routing.rules
    .map((item) => ({
      condition: item?.condition || '',
      target: item?.target || ''
    }))

  normalized.node = normalized.node.map((item) => ({
    tag: item?.tag || '',
    url: item?.url || ''
  }))

  normalized.group = normalized.group.map((item) => ({
    tag: item?.tag || '',
    policy: item?.policy || '',
    filters: Array.isArray(item?.filters) ? item.filters : []
  }))

  normalized.dns.upstream = normalized.dns.upstream.map((item) => ({
    tag: item?.tag || '',
    url: item?.url || ''
  }))

  return normalized
}

const syncFormFromState = () => {
  formData.value = {
    ...createDefaultGlobal(),
    ...(fullConfig.value.global || {})
  }
}

const syncJsonFromState = () => {
  jsonEditor.value = JSON.stringify(fullConfig.value, null, 2)
}

const fetchConfig = async () => {
  loading.value = true
  try {
    const res = await axios.get(`${API_BASE}/config`)
    fullConfig.value = normalizeConfig(res.data)
    syncFormFromState()
    syncJsonFromState()
  } catch (error) {
    ElMessage.error('读取配置失败，请检查后端运行状态')
  } finally {
    loading.value = false
  }
}

const savePayload = async (payload) => {
  saving.value = true
  try {
    const normalizedPayload = normalizeConfig(payload)
    const res = await axios.post(`${API_BASE}/config`, normalizedPayload)
    fullConfig.value = normalizedPayload
    syncFormFromState()
    syncJsonFromState()
    ElMessage.success(res.data.message || '配置已成功生效！')
  } catch (error) {
    const errorMsg = error.response?.data?.error || error.message
    ElMessage.error({
      message: `保存失败: ${errorMsg}`,
      duration: 7000
    })
  } finally {
    saving.value = false
  }
}

const saveConfig = async () => {
  if (activeTab.value === 'json') {
    try {
      const parsed = JSON.parse(jsonEditor.value)
      await savePayload(parsed)
    } catch (error) {
      ElMessage.error(`JSON 解析失败: ${error.message}`)
    }
    return
  }

  const payload = {
    ...normalizeConfig(fullConfig.value),
    global: {
      ...createDefaultGlobal(),
      ...formData.value,
      lan_interface: normalizeArray(formData.value.lan_interface),
      wan_interface: normalizeArray(formData.value.wan_interface)
    }
  }

  await savePayload(payload)
}

const formatJson = () => {
  try {
    const parsed = JSON.parse(jsonEditor.value)
    jsonEditor.value = JSON.stringify(parsed, null, 2)
    ElMessage.success('JSON 已格式化')
  } catch (error) {
    ElMessage.error(`JSON 解析失败: ${error.message}`)
  }
}

const addNode = () => {
  fullConfig.value.node.push({ tag: '', url: '' })
}

const removeNode = (index) => {
  fullConfig.value.node.splice(index, 1)
}

const addUpstream = () => {
  fullConfig.value.dns.upstream.push({ tag: '', url: '' })
}

const removeUpstream = (index) => {
  fullConfig.value.dns.upstream.splice(index, 1)
}

const addDnsRequestRule = () => {
  fullConfig.value.dns.routing.request.rules.push({ condition: '', target: '' })
}

const removeDnsRequestRule = (index) => {
  fullConfig.value.dns.routing.request.rules.splice(index, 1)
}

const addDnsResponseRule = () => {
  fullConfig.value.dns.routing.response.rules.push({ condition: '', target: '' })
}

const removeDnsResponseRule = (index) => {
  fullConfig.value.dns.routing.response.rules.splice(index, 1)
}

const addGroup = () => {
  fullConfig.value.group.push({ tag: '', policy: '', filters: [] })
}

const removeGroup = (index) => {
  fullConfig.value.group.splice(index, 1)
}

const addGroupFilter = (groupIndex) => {
  if (!Array.isArray(fullConfig.value.group[groupIndex].filters)) {
    fullConfig.value.group[groupIndex].filters = []
  }
  fullConfig.value.group[groupIndex].filters.push('')
}

const removeGroupFilter = (groupIndex, filterIndex) => {
  fullConfig.value.group[groupIndex].filters.splice(filterIndex, 1)
}

const addRoutingRule = () => {
  fullConfig.value.routing.rules.push({ condition: '', target: '' })
}

const removeRoutingRule = (index) => {
  fullConfig.value.routing.rules.splice(index, 1)
}

onMounted(() => {
  fetchConfig()
})
</script>

<style scoped>
.card-header {
  display: flex;
  justify-content: space-between;
  align-items: center;
}

.header-actions {
  display: flex;
  gap: 10px;
}

.json-actions {
  display: flex;
  gap: 10px;
  margin-bottom: 12px;
}

.section-actions {
  display: flex;
  justify-content: flex-end;
  margin-bottom: 12px;
}

.section-actions-tight {
  margin-bottom: 8px;
}

.item-card {
  margin-bottom: 12px;
}

.item-card-header {
  display: flex;
  justify-content: space-between;
  align-items: center;
}

.rule-row {
  margin-bottom: 8px;
}

.rule-action {
  display: flex;
  align-items: center;
  justify-content: center;
}

.form-tip {
  width: 100%;
  font-size: 12px;
  color: #909399;
  line-height: 1.4;
  margin-top: 4px;
}
</style>
