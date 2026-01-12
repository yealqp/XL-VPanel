<template>
  <div class="quick-login-container">
    <div class="login-background">
      <div class="floating-shapes">
        <div class="shape shape-1"></div>
        <div class="shape shape-2"></div>
        <div class="shape shape-3"></div>
        <div class="shape shape-4"></div>
      </div>
    </div>
    
    <n-message-provider>
      <div class="login-card-wrapper">
        <n-card class="login-card">
          <template #header>
            <div class="login-header">
              <div class="logo-section">
                <div class="logo-text">
                  <h2>仙林云</h2>
                  <p>虚拟主机管理面板</p>
                </div>
              </div>
            </div>
          </template>
          
          <div v-if="showForm" class="form-section">
            <n-form ref="formRef" :model="form" :rules="rules" size="large">
              <n-form-item path="username">
                <n-input 
                  v-model:value="form.username" 
                  placeholder="请输入用户名"
                  class="login-input"
                >
                  <template #prefix>
                    <n-icon color="#666">
                      <PersonOutline />
                    </n-icon>
                  </template>
                </n-input>
              </n-form-item>
              
              <n-form-item path="password">
                <n-input 
                  v-model:value="form.password" 
                  type="password" 
                  placeholder="请输入密码"
                  class="login-input"
                  @keyup.enter="handleFormLogin"
                >
                  <template #prefix>
                    <n-icon color="#666">
                      <LockClosedOutline />
                    </n-icon>
                  </template>
                </n-input>
              </n-form-item>
              
              <n-form-item>
                <n-button 
                  type="primary" 
                  block 
                  size="large"
                  :loading="loading"
                  @click="handleFormLogin"
                  class="login-button"
                >
                  <template #icon>
                    <n-icon><LogInOutline /></n-icon>
                  </template>
                  登录
                </n-button>
              </n-form-item>
            </n-form>
          </div>
          
          <div v-else-if="loading" class="status-section">
            <div class="loading-content">
              <n-spin size="large" />
              <h3>正在登录...</h3>
              <p>请稍候，正在验证您的身份</p>
            </div>
          </div>
          
          <div v-else-if="error" class="status-section">
            <n-result status="error" title="登录失败" :description="error" class="login-result">
              <template #footer>
                <n-space justify="center" size="large">
                  <n-button @click="retryLogin" size="large">
                    <template #icon>
                      <n-icon><RefreshOutline /></n-icon>
                    </template>
                    重试
                  </n-button>
                  <n-button type="primary" @click="clearAndRetry" size="large">
                    <template #icon>
                      <n-icon><TrashOutline /></n-icon>
                    </template>
                    清除重试
                  </n-button>
                </n-space>
              </template>
            </n-result>
          </div>
          
          <div v-else-if="success" class="status-section">
            <n-result status="success" title="登录成功" description="正在跳转到仪表盘..." class="login-result">
              <template #footer>
                <n-button type="primary" @click="goToDashboard" size="large">
                  <template #icon>
                    <n-icon><ArrowForwardOutline /></n-icon>
                  </template>
                  立即跳转
                </n-button>
              </template>
            </n-result>
          </div>
        </n-card>
      </div>
    </n-message-provider>
  </div>
</template>

<script setup lang="ts">
import { ref, onMounted } from 'vue'
import { useRouter, useRoute } from 'vue-router'
import { useMessage } from 'naive-ui'
import { LogInOutline, PersonOutline, LockClosedOutline, RefreshOutline, TrashOutline, ArrowForwardOutline } from '@vicons/ionicons5'
import { api } from '../api'

const router = useRouter()
const route = useRoute()
const message = useMessage()

const loading = ref(false)
const error = ref('')
const success = ref(false)
const showForm = ref(false)

const form = ref({
  username: '',
  password: ''
})

const rules = {
  username: { required: true, message: '请输入用户名' },
  password: { required: true, message: '请输入密码' }
}

const formRef = ref()

const quickLogin = async (username?: string, password?: string) => {
  const user = username || route.query.username as string
  const pass = password || route.query.password as string
  
  if (!user || !pass) {
    showForm.value = true
    return
  }
  
  loading.value = true
  error.value = ''
  showForm.value = false
  
  try {
    const response = await api.login({ username: user, password: pass })
    
    // 保存用户信息到本地存储
    localStorage.setItem('token', response.token)
    localStorage.setItem('username', response.user.username)
    localStorage.setItem('user', JSON.stringify(response.user))
    
    success.value = true
    message.success('登录成功')
    
    // 0.5=1秒后自动跳转
    setTimeout(() => {
      router.push('/dashboard')
    }, 100)
    
  } catch (err: any) {
    error.value = err.message || '登录失败，请检查用户名和密码'
  } finally {
    loading.value = false
  }
}

const handleFormLogin = async () => {
  try {
    await formRef.value?.validate()
    await quickLogin(form.value.username, form.value.password)
  } catch (err) {
    // 表单验证失败
  }
}

const retryLogin = () => {
  error.value = ''
  success.value = false
  quickLogin()
}

const clearAndRetry = () => {
  // 清除URL参数并重新加载页面
  const url = new URL(window.location.href)
  url.searchParams.delete('username')
  url.searchParams.delete('password')
  window.location.href = url.toString()
}

const goToDashboard = () => {
  router.push('/dashboard')
}

onMounted(() => {
  // 检查是否已经登录
  const token = localStorage.getItem('token')
  if (token) {
    router.push('/dashboard')
    return
  }
  
  // 开始快速登录
  quickLogin()
})
</script>

<style scoped>
.quick-login-container {
  position: relative;
  display: flex;
  justify-content: center;
  align-items: center;
  height: 100vh;
  overflow: hidden;
}

.login-background {
  position: absolute;
  top: 0;
  left: 0;
  right: 0;
  bottom: 0;
  background: linear-gradient(135deg, #27a7da 0%, #044093 100%);
  z-index: 1;
}

.floating-shapes {
  position: absolute;
  width: 100%;
  height: 100%;
  overflow: hidden;
}

.shape {
  position: absolute;
  background: rgba(255, 255, 255, 0.1);
  border-radius: 50%;
  animation: float 6s ease-in-out infinite;
}

.shape-1 {
  width: 80px;
  height: 80px;
  top: 20%;
  left: 10%;
  animation-delay: 0s;
}

.shape-2 {
  width: 120px;
  height: 120px;
  top: 60%;
  right: 10%;
  animation-delay: 2s;
}

.shape-3 {
  width: 60px;
  height: 60px;
  bottom: 20%;
  left: 20%;
  animation-delay: 4s;
}

.shape-4 {
  width: 100px;
  height: 100px;
  top: 10%;
  right: 30%;
  animation-delay: 1s;
}

@keyframes float {
  0%, 100% {
    transform: translateY(0px) rotate(0deg);
  }
  50% {
    transform: translateY(-20px) rotate(180deg);
  }
}

.login-card-wrapper {
  position: relative;
  z-index: 2;
  width: 100%;
  max-width: 450px;
  padding: 20px;
}

.login-card {
  background: rgba(255, 255, 255, 0.95);
  backdrop-filter: blur(20px);
  border-radius: 24px;
  box-shadow: 0 20px 60px rgba(0, 0, 0, 0.2);
  border: 1px solid rgba(255, 255, 255, 0.2);
  overflow: hidden;
}

.login-header {
  text-align: center;
  padding: 20px 0 10px 0;
}

.logo-section {
  display: flex;
  flex-direction: column;
  align-items: center;
  gap: 16px;
}

.logo-icon {
  width: 80px;
  height: 80px;
  background: linear-gradient(135deg, #18a058, #36ad6a);
  border-radius: 20px;
  display: flex;
  align-items: center;
  justify-content: center;
  box-shadow: 0 8px 32px rgba(24, 160, 88, 0.3);
}

.logo-text h2 {
  margin: 0;
  font-size: 28px;
  font-weight: 700;
  background: linear-gradient(135deg, #18a058, #36ad6a);
  -webkit-background-clip: text;
  -webkit-text-fill-color: transparent;
  background-clip: text;
}

.logo-text p {
  margin: 4px 0 0 0;
  font-size: 14px;
  color: #666;
  font-weight: 400;
}

.form-section {
  padding: 32px 40px 40px 40px;
}

.login-input {
  border-radius: 12px;
  height: 48px;
}

.login-button {
  height: 48px;
  border-radius: 12px;
  font-size: 16px;
  font-weight: 600;
  background: linear-gradient(135deg, #18a058, #36ad6a);
  border: none;
  box-shadow: 0 4px 20px rgba(24, 160, 88, 0.3);
  transition: all 0.3s ease;
}

.login-button:hover {
  transform: translateY(-2px);
  box-shadow: 0 8px 30px rgba(24, 160, 88, 0.4);
}

.status-section {
  padding: 40px;
  text-align: center;
}

.loading-content h3 {
  margin: 20px 0 8px 0;
  font-size: 20px;
  font-weight: 600;
  color: #333;
}

.loading-content p {
  margin: 0;
  color: #666;
  font-size: 14px;
}

.login-result {
  background: transparent;
}

/* 全局样式覆盖 */
:deep(.n-form-item-label) {
  font-weight: 500;
  color: #334155;
}

:deep(.n-input) {
  border-radius: 12px;
}

:deep(.n-input__input-el) {
  font-size: 15px;
}

:deep(.n-input--focus) {
  box-shadow: 0 0 0 2px rgba(24, 160, 88, 0.2);
}

:deep(.n-button--primary-type) {
  background: linear-gradient(135deg, #18a058, #36ad6a);
  border: none;
}

:deep(.n-button--primary-type:hover) {
  background: linear-gradient(135deg, #36ad6a, #18a058);
}

:deep(.n-result-icon .n-icon) {
  font-size: 48px;
}

/* 响应式设计 */
@media (max-width: 768px) {
  .login-card-wrapper {
    max-width: 90%;
    padding: 10px;
  }
  
  .form-section {
    padding: 24px 24px 32px 24px;
  }
  
  .status-section {
    padding: 32px 24px;
  }
  
  .logo-text h2 {
    font-size: 24px;
  }
  
  .shape {
    display: none;
  }
}

@media (max-width: 480px) {
  .form-section {
    padding: 20px;
  }
  
  .status-section {
    padding: 24px 20px;
  }
}
</style>