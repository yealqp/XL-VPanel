<template>
  <div class="copyable-text">
    <n-text code>{{ displayText }}</n-text>
    <n-button 
      v-if="isPassword && text !== '未配置'"
      size="tiny" 
      text 
      type="default" 
      class="toggle-btn"
      @click="togglePasswordVisibility"
      :title="showPassword ? '隐藏密码' : '显示密码'"
    >
      <template #icon>
        <n-icon>
          <EyeOffOutline v-if="showPassword" />
          <EyeOutline v-else />
        </n-icon>
      </template>
    </n-button>
    <n-button 
      size="tiny" 
      text 
      type="default" 
      class="copy-btn"
      @click="copyToClipboard"
      :title="'点击复制'"
    >
      <template #icon>
        <n-icon>
          <CopyOutline v-if="!copied" />
          <CheckmarkOutline v-else />
        </n-icon>
      </template>
    </n-button>
  </div>
</template>

<script setup lang="ts">
import { ref, computed } from 'vue'
import { NText, NButton, NIcon, useMessage } from 'naive-ui'
import { CopyOutline, CheckmarkOutline, EyeOutline, EyeOffOutline } from '@vicons/ionicons5'

interface Props {
  text: string
  isPassword?: boolean
}

const props = withDefaults(defineProps<Props>(), {
  isPassword: false
})

const message = useMessage()
const copied = ref(false)
const showPassword = ref(false)

const displayText = computed(() => {
  if (props.isPassword && !showPassword.value && props.text !== '未配置') {
    return '••••••••'
  }
  return props.text
})

const copyToClipboard = async () => {
  try {
    await navigator.clipboard.writeText(props.text)
    copied.value = true
    message.success('已复制到剪贴板')
    
    // 2秒后重置复制状态
    setTimeout(() => {
      copied.value = false
    }, 2000)
  } catch (error) {
    // 降级方案：使用传统方法复制
    const textArea = document.createElement('textarea')
    textArea.value = props.text
    document.body.appendChild(textArea)
    textArea.select()
    
    try {
      document.execCommand('copy')
      copied.value = true
      message.success('已复制到剪贴板')
      
      setTimeout(() => {
        copied.value = false
      }, 2000)
    } catch (fallbackError) {
      message.error('复制失败')
    }
    
    document.body.removeChild(textArea)
  }
}

const togglePasswordVisibility = () => {
  showPassword.value = !showPassword.value
}
</script>

<style scoped>
.copyable-text {
  display: inline-flex;
  align-items: center;
  gap: 4px;
}

.copy-btn, .toggle-btn {
  opacity: 0.6;
  transition: opacity 0.2s;
  background: transparent !important;
}

.copy-btn:hover,
.toggle-btn:hover {
  opacity: 1 !important;
  background: rgba(24, 160, 88, 0.1) !important;
}

.copyable-text:hover .copy-btn,
.copyable-text:hover .toggle-btn {
  opacity: 1;
}

/* 确保图标颜色正确 */
:deep(.n-button .n-icon) {
  color: #64748b;
}

:deep(.copy-btn:hover .n-icon) {
  color: #18a058;
}

:deep(.toggle-btn:hover .n-icon) {
  color: #2080f0;
}

/* 覆盖全局按钮样式 */
:deep(.copy-btn.n-button--default-type) {
  background: transparent !important;
  border: none !important;
}

:deep(.toggle-btn.n-button--default-type) {
  background: transparent !important;
  border: none !important;
}
</style>