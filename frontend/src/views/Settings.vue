<template>
  <div>
    <n-card title="账户设置">
      <n-descriptions :column="2" label-placement="left">
        <n-descriptions-item label="用户名">
          <n-text code>{{ currentUser?.username }}</n-text>
        </n-descriptions-item>
        <n-descriptions-item label="账户状态">
          <n-tag type="success">正常</n-tag>
        </n-descriptions-item>
        <n-descriptions-item label="创建时间">
          <n-text>{{ currentUser?.created_at || '未知' }}</n-text>
        </n-descriptions-item>
        <n-descriptions-item label="最后登录">
          <n-text>{{ formatDate(new Date()) }}</n-text>
        </n-descriptions-item>
      </n-descriptions>
      
      <n-divider />
      
      <n-space>
        <n-button type="primary" @click="showPasswordModal = true">
          修改密码
        </n-button>
        <n-button type="error" @click="handleLogout">
          退出登录
        </n-button>
      </n-space>
    </n-card>
    
    <!-- 修改密码模态框 -->
    <n-modal v-model:show="showPasswordModal" preset="dialog" title="修改密码">
      <n-form ref="passwordFormRef" :model="passwordForm" :rules="passwordRules">
        <n-form-item label="当前密码" path="currentPassword">
          <n-input 
            v-model:value="passwordForm.currentPassword" 
            type="password" 
            placeholder="请输入当前密码"
          />
        </n-form-item>
        
        <n-form-item label="新密码" path="newPassword">
          <n-input 
            v-model:value="passwordForm.newPassword" 
            type="password" 
            placeholder="请输入新密码"
          />
        </n-form-item>
        
        <n-form-item label="确认新密码" path="confirmPassword">
          <n-input 
            v-model:value="passwordForm.confirmPassword" 
            type="password" 
            placeholder="请再次输入新密码"
          />
        </n-form-item>
      </n-form>
      
      <template #action>
        <n-space>
          <n-button @click="showPasswordModal = false">取消</n-button>
          <n-button type="primary" @click="handleChangePassword" :loading="changingPassword">
            确认修改
          </n-button>
        </n-space>
      </template>
    </n-modal>
  </div>
</template>

<script setup lang="ts">
import { ref, onMounted } from 'vue'
import { useRouter } from 'vue-router'
import { useMessage } from 'naive-ui'
import { api } from '../api'
import type { User } from '../api'

const router = useRouter()
const message = useMessage()

const currentUser = ref<User | null>(null)
const showPasswordModal = ref(false)
const changingPassword = ref(false)

const passwordForm = ref({
  currentPassword: '',
  newPassword: '',
  confirmPassword: ''
})

const passwordRules = {
  currentPassword: { required: true, message: '请输入当前密码' },
  newPassword: { 
    required: true, 
    message: '请输入新密码',
    min: 6,
    trigger: 'blur'
  },
  confirmPassword: {
    required: true,
    message: '请确认新密码',
    validator: (_rule: any, value: string) => {
      if (value !== passwordForm.value.newPassword) {
        return new Error('两次输入的密码不一致')
      }
      return true
    },
    trigger: 'blur'
  }
}

const passwordFormRef = ref()

const formatDate = (date: Date) => {
  return date.toLocaleString('zh-CN')
}

const handleChangePassword = async () => {
  try {
    await passwordFormRef.value?.validate()
    changingPassword.value = true
    
    // 调用修改密码API
    await api.changePassword({
      currentPassword: passwordForm.value.currentPassword,
      newPassword: passwordForm.value.newPassword
    })
    
    message.success('密码修改成功，请重新登录')
    showPasswordModal.value = false
    
    // 清除登录信息并跳转到登录页
    localStorage.removeItem('token')
    localStorage.removeItem('username')
    localStorage.removeItem('user')
    router.push('/quick-login')
    
  } catch (error: any) {
    message.error(error.message || '密码修改失败')
  } finally {
    changingPassword.value = false
  }
}

const handleLogout = () => {
  localStorage.removeItem('token')
  localStorage.removeItem('username')
  localStorage.removeItem('user')
  message.success('已退出登录')
  router.push('/login')
}

onMounted(() => {
  const userStr = localStorage.getItem('user')
  if (userStr) {
    currentUser.value = JSON.parse(userStr)
  }
})
</script>