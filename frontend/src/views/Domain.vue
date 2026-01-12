<template>
  <div>
    <n-card title="域名管理" style="margin-bottom: 16px">
      <template #header-extra>
        <n-space>
          <n-button @click="loadDomains" :loading="loading">
            <template #icon>
              <n-icon><RefreshOutline /></n-icon>
            </template>
            刷新
          </n-button>
          <n-button type="primary" @click="showAddModal = true" :disabled="stats.domain_count >= stats.domain_limit">
            添加域名
          </n-button>
        </n-space>
      </template>
      
      <n-alert type="info" style="margin-bottom: 16px">
        <template #icon>
          <n-icon><InformationCircleOutline /></n-icon>
        </template>
        当前域名：{{ userInfo.domain || '未配置' }}
      </n-alert>
      
      <n-alert type="info" style="margin-bottom: 16px">
        <template #icon>
          <n-icon><InformationCircleOutline /></n-icon>
        </template>
        域名数量：{{ stats.domain_count || 0 }} / {{ stats.domain_limit || 0 }}
        <n-tag v-if="stats.domain_count >= stats.domain_limit" type="warning" style="margin-left: 8px">
          已达上限
        </n-tag>
      </n-alert>
      
      <n-alert type="info" style="margin-bottom: 16px">
        <template #icon>
          <n-icon><InformationCircleOutline /></n-icon>
        </template>
        请将域名A记录解析到{{ stats.database_host || '未配置' }}
      </n-alert>
      
      <n-data-table
        :columns="columns"
        :data="domains"
        :loading="loading"
        :pagination="false"
      />
    </n-card>
    
    <!-- 添加域名模态框 -->
    <n-modal v-model:show="showAddModal" preset="dialog" title="添加域名">
      <n-form ref="formRef" :model="form" :rules="rules">
        <n-form-item label="域名" path="domain">
          <n-input 
            v-model:value="form.domain" 
            placeholder="请输入域名，如：example.com"
          />
        </n-form-item>
      </n-form>
      
      <template #action>
        <n-space>
          <n-button @click="showAddModal = false">取消</n-button>
          <n-button type="primary" @click="handleAddDomain" :loading="adding">
            添加
          </n-button>
        </n-space>
      </template>
    </n-modal>
  </div>
</template>

<script setup lang="ts">
import { ref, onMounted, h } from 'vue'
import { NButton, NTag, useMessage } from 'naive-ui'
import { InformationCircleOutline, RefreshOutline } from '@vicons/ionicons5'
import { api } from '../api'
import type { UserStats } from '../api'
import type { DataTableColumns } from 'naive-ui'

const message = useMessage()

interface Domain {
  name: string
  status: boolean
  isDefault: boolean
  addedAt: string
}

interface UserInfo {
  domain: string
  baota_site_id?: number
}

const domains = ref<Domain[]>([])
const loading = ref(false)
const showAddModal = ref(false)
const adding = ref(false)
const userInfo = ref<UserInfo>({ domain: '' })

const form = ref({
  domain: '',
  deleteDefault: false
})

const rules = {
  domain: { 
    required: true, 
    message: '请输入域名',
    // 使用更宽松的验证规则，支持国际化域名
    validator: (_rule: any, value: string) => {
      if (!value) return new Error('请输入域名')
      // 基本格式检查：至少包含一个点，不能以点开头或结尾
      if (!/^[^.].+\.[^.]+$/.test(value)) {
        return new Error('请输入有效的域名格式')
      }
      // 检查长度
      if (value.length > 253) {
        return new Error('域名长度不能超过253个字符')
      }
      return true
    },
    trigger: 'blur'
  }
}

const formRef = ref()

const columns: DataTableColumns<Domain> = [
  { title: '域名', key: 'name' },
  {
    title: '状态',
    key: 'status',
    render: (row) => h(
      NTag,
      { type: row.status ? 'success' : 'error' },
      { default: () => row.status ? '正常' : '异常' }
    )
  },
  {
    title: '类型',
    key: 'isDefault',
    render: (row) => h(
      NTag,
      { type: row.isDefault ? 'info' : 'default' },
      { default: () => row.isDefault ? '默认域名' : '自定义域名' }
    )
  },
  { title: '添加时间', key: 'addedAt' },
  {
    title: '操作',
    key: 'actions',
    render: (row) => row.isDefault ? null : h(
      NButton,
      { 
        size: 'small', 
        type: 'error',
        onClick: () => handleDeleteDomain(row.name) 
      },
      { default: () => '删除' }
    )
  }
]

const loadUserInfo = async () => {
  try {
    const stats = await api.getUserStats()
    userInfo.value = {
      domain: stats.domain || '',
      baota_site_id: stats.baota_site_id
    }
    
    // 加载真实的域名列表
    await loadDomains()
  } catch (error: any) {
    message.error('获取用户信息失败: ' + error.message)
  }
}

const handleAddDomain = async () => {
  try {
    // 检查域名数量限制
    if (stats.value.domain_count >= stats.value.domain_limit) {
      message.error(`域名数量已达上限 (${stats.value.domain_limit})`)
      return
    }
    
    await formRef.value?.validate()
    adding.value = true
    
    // 调用添加域名API
    await api.addDomain({
      domain: form.value.domain,
      deleteDefault: form.value.deleteDefault
    })
    
    message.success('域名添加成功')
    showAddModal.value = false
    
    // 重新加载域名列表和统计信息
    await loadDomains()
    await loadStats()
    
    // 重置表单
    form.value = {
      domain: '',
      deleteDefault: false
    }
  } catch (error: any) {
    message.error(error.message || '添加域名失败')
  } finally {
    adding.value = false
  }
}

const handleDeleteDomain = async (domain: string) => {
  try {
    await api.deleteDomain(domain)
    message.success('域名删除成功')
    await loadDomains()
    await loadStats() // 重新加载统计信息以更新域名数量
  } catch (error: any) {
    message.error(error.message || '删除域名失败')
  }
}

const loadDomains = async () => {
  loading.value = true
  try {
    const domainList = await api.getDomains()
    // 确保domainList是数组，如果为null或undefined则使用空数组
    domains.value = Array.isArray(domainList) ? domainList : []
  } catch (error: any) {
    message.error('获取域名列表失败: ' + error.message)
    // 出错时也要确保domains是空数组而不是null
    domains.value = []
  } finally {
    loading.value = false
  }
}

onMounted(() => {
  loadUserInfo()
  loadStats()
})

const stats = ref<UserStats>({
  web_space_used: 0,
  web_space_limit: 0,
  db_space_used: 0,
  db_space_limit: 0,
  domain_limit: 0,
  domain_count: 0,
  domain: '',
  site_path: '',
  database_host: '',
  ftp_host: ''
})
const loadStats = async () => {
  try {
    const data = await api.getUserStats()
    stats.value = data
  } catch (error: any) {
    message.error('获取统计数据失败: ' + error.message)
  }
}
</script>