<template>
  <div class="file-manager">
    <n-card class="file-manager-card">
      <template #header>
        <div class="header-section">
          <div class="title-section">
            <n-icon size="24" color="#18a058">
              <FolderOutline />
            </n-icon>
            <h2>文件管理</h2>
          </div>
        </div>
      </template>
      <!-- 工具栏 -->
      <template #header-extra>
        <n-space>
          <n-button type="primary" @click="showCreateFileModal = true" class="action-btn">
            <template #icon>
              <n-icon><DocumentOutline /></n-icon>
            </template>
            新建文件
          </n-button>
          <n-button type="info" @click="showCreateFolderModal = true" class="action-btn">
            <template #icon>
              <n-icon><FolderOpenOutline /></n-icon>
            </template>
            新建文件夹
          </n-button>
          <n-button @click="refreshFileList" class="action-btn">
            <template #icon>
              <n-icon><Refresh /></n-icon>
            </template>
            刷新
          </n-button>
          <n-upload
            :show-file-list="false"
            multiple
            @before-upload="handleBeforeUpload"
          >
            <n-button type="success" class="action-btn">
              <template #icon>
                <n-icon><CloudUploadOutline /></n-icon>
              </template>
              上传文件
            </n-button>
          </n-upload>
        </n-space>
      </template>

      <!-- 路径导航 -->
      <div class="breadcrumb-section">
        <n-breadcrumb class="path-breadcrumb">
          <n-breadcrumb-item @click="navigateToPath('/')" class="breadcrumb-item">
            <n-icon size="16" style="margin-right: 4px;">
              <HomeOutline />
            </n-icon>
            根目录
          </n-breadcrumb-item>
          <n-breadcrumb-item 
            v-for="(part, index) in pathParts" 
            :key="index"
            @click="navigateToPath(getPathUpTo(index))"
            class="breadcrumb-item"
          >
            {{ part }}
          </n-breadcrumb-item>
        </n-breadcrumb>
      </div>

      <!-- 批量操作工具栏 -->
      <n-card v-if="selectedRowKeys.length > 0" class="batch-toolbar" size="small">
        <n-space align="center">
          <n-tag type="info" size="medium">
            <template #icon>
              <n-icon><CheckboxOutline /></n-icon>
            </template>
            已选择 {{ selectedRowKeys.length }} 项
          </n-tag>
          <n-divider vertical />
          <n-button size="small" @click="handleBatchCopy" class="batch-btn">
            <template #icon>
              <n-icon><CopyOutline /></n-icon>
            </template>
            复制
          </n-button>
          <n-button size="small" @click="handleBatchCut" class="batch-btn">
            <template #icon>
              <n-icon><CutOutline /></n-icon>
            </template>
            剪切
          </n-button>
          <n-button size="small" type="error" @click="handleBatchDelete" class="batch-btn">
            <template #icon>
              <n-icon><TrashOutline /></n-icon>
            </template>
            删除
          </n-button>
          <n-button size="small" @click="selectedRowKeys = []" class="batch-btn">取消选择</n-button>
        </n-space>
      </n-card>

      <!-- 上传进度显示 -->
      <n-card v-if="uploadTasks.length > 0" class="upload-progress-card" size="small">
        <template #header>
          <div class="upload-header">
            <n-icon size="20" color="#18a058">
              <CloudUploadOutline />
            </n-icon>
            <span>文件上传进度</span>
            <n-button size="small" text @click="clearCompletedTasks">
              <template #icon>
                <n-icon><TrashOutline /></n-icon>
              </template>
              清除已完成
            </n-button>
          </div>
        </template>
        
        <div class="upload-tasks">
          <div 
            v-for="task in uploadTasks" 
            :key="task.id" 
            class="upload-task"
            :class="{ 'completed': task.status === 'completed', 'error': task.status === 'error' }"
          >
            <div class="task-info">
              <div class="task-header">
                <n-icon size="16" :color="getTaskIconColor(task.status)">
                  <DocumentOutline v-if="task.status === 'uploading'" />
                  <CheckmarkCircleOutline v-else-if="task.status === 'completed'" />
                  <CloseCircleOutline v-else-if="task.status === 'error'" />
                  <TimeOutline v-else />
                </n-icon>
                <span class="task-name">{{ task.fileName }}</span>
                <span class="task-size">{{ formatFileSize(task.fileSize) }}</span>
              </div>
              
              <div class="task-progress">
                <n-progress 
                  :percentage="task.progress" 
                  :color="getProgressColor(task.status)"
                  :show-indicator="false"
                  :height="6"
                />
                <div class="progress-info">
                  <span class="progress-text">
                    {{ task.progress.toFixed(1) }}% 
                    <span v-if="task.status === 'uploading' && task.speed > 0">
                      ({{ formatFileSize(task.speed) }}/s)
                    </span>
                  </span>
                  <span v-if="task.status === 'uploading' && task.remainingTime > 0" class="remaining-time">
                    剩余 {{ formatTime(task.remainingTime) }}
                  </span>
                  <span v-else-if="task.status === 'completed'" class="status-text success">
                    上传完成
                  </span>
                  <span v-else-if="task.status === 'error'" class="status-text error">
                    {{ task.errorMessage || '上传失败' }}
                  </span>
                </div>
              </div>
            </div>
            
            <div class="task-actions">
              <n-button 
                v-if="task.status === 'error'" 
                size="small" 
                type="primary" 
                @click="retryUpload(task)"
              >
                重试
              </n-button>
              <n-button 
                v-if="task.status === 'uploading'" 
                size="small" 
                type="error" 
                @click="cancelUpload(task)"
              >
                取消
              </n-button>
              <n-button 
                v-if="task.status === 'completed' || task.status === 'error'" 
                size="small" 
                text 
                @click="removeTask(task)"
              >
                <template #icon>
                  <n-icon><CloseOutline /></n-icon>
                </template>
              </n-button>
            </div>
          </div>
        </div>
      </n-card>
      <n-card v-if="clipboard.items.length > 0" class="clipboard-toolbar" size="small">
        <n-space align="center">
          <n-tag :type="clipboard.type === 'copy' ? 'success' : 'warning'" size="medium">
            <template #icon>
              <n-icon><ClipboardOutline /></n-icon>
            </template>
            剪贴板: {{ clipboard.items.length }} 项 ({{ clipboard.type === 'copy' ? '复制' : '剪切' }})
          </n-tag>
          <n-divider vertical />
          <n-button size="small" type="primary" @click="handlePaste" class="clipboard-btn">
            <template #icon>
              <n-icon><ClipboardOutline /></n-icon>
            </template>
            粘贴到当前目录
          </n-button>
          <n-button size="small" @click="clipboard.items = []" class="clipboard-btn">清空剪贴板</n-button>
        </n-space>
      </n-card>

      <!-- 文件列表 -->
      <n-data-table
        :columns="columns"
        :data="fileList"
        :loading="loading"
        :pagination="pagination"
        :row-key="(row: any) => row.key"
        v-model:checked-row-keys="selectedRowKeys"
        @update:page="handlePageChange"
      />
    </n-card>

    <!-- 新建文件模态框 -->
    <n-modal v-model:show="showCreateFileModal" preset="dialog" title="新建文件">
      <template #default>
        <n-form ref="createFileFormRef" :model="createFileForm" :rules="createFileRules">
          <n-form-item label="文件名" path="name">
            <n-input v-model:value="createFileForm.name" placeholder="请输入文件名（如：index.html）" />
          </n-form-item>
        </n-form>
      </template>
      <template #action>
        <n-space>
          <n-button @click="showCreateFileModal = false">取消</n-button>
          <n-button type="primary" @click="handleCreateFile">确定</n-button>
        </n-space>
      </template>
    </n-modal>

    <!-- 新建文件夹模态框 -->
    <n-modal v-model:show="showCreateFolderModal" preset="dialog" title="新建文件夹">
      <template #default>
        <n-form ref="createFolderFormRef" :model="createFolderForm" :rules="createFolderRules">
          <n-form-item label="文件夹名" path="name">
            <n-input v-model:value="createFolderForm.name" placeholder="请输入文件夹名" />
          </n-form-item>
        </n-form>
      </template>
      <template #action>
        <n-space>
          <n-button @click="showCreateFolderModal = false">取消</n-button>
          <n-button type="primary" @click="handleCreateFolder">确定</n-button>
        </n-space>
      </template>
    </n-modal>

    <!-- 编辑文件模态框 -->
    <n-modal v-model:show="showEditFileModal" preset="card" title="编辑文件" style="width: 90%; max-width: 1400px; height: 80vh;">
      <template #header-extra>
        <n-space>
          <n-button type="primary" @click="handleSaveFile" :loading="saving">保存</n-button>
        </n-space>
      </template>
      
      <!-- ACE编辑器 -->
      <div class="editor-container">
        <div ref="aceEditorRef" class="ace-editor"></div>
      </div>
    </n-modal>

    <!-- 重命名文件模态框 -->
    <n-modal v-model:show="showRenameModal" preset="dialog" title="重命名">
      <template #default>
        <n-form ref="renameFormRef" :model="renameForm" :rules="renameRules">
          <n-form-item label="新名称" path="newName">
            <n-input v-model:value="renameForm.newName" placeholder="请输入新名称" />
          </n-form-item>
        </n-form>
      </template>
      <template #action>
        <n-space>
          <n-button @click="showRenameModal = false">取消</n-button>
          <n-button type="primary" @click="handleRename">确定</n-button>
        </n-space>
      </template>
    </n-modal>
  </div>
</template>

<script setup lang="ts">
import { ref, onMounted, computed, h, nextTick, onUnmounted } from 'vue'
import { 
  NCard, NDataTable, NButton, NIcon, NSpace, NBreadcrumb, NBreadcrumbItem,
  NModal, NForm, NFormItem, NInput, useMessage, useDialog, NUpload, NProgress
} from 'naive-ui'
import { 
  Refresh, CreateOutline, TrashOutline, FolderOpenOutline, DocumentOutline, 
  CopyOutline, CutOutline, ClipboardOutline, HomeOutline, CheckboxOutline, CloudUploadOutline,
  CheckmarkCircleOutline, CloseCircleOutline, TimeOutline, CloseOutline
} from '@vicons/ionicons5'
import type { DataTableColumns } from 'naive-ui'
// 导入ACE编辑器
import ace from 'ace-builds'
import 'ace-builds/src-noconflict/mode-html'
import 'ace-builds/src-noconflict/mode-css'
import 'ace-builds/src-noconflict/mode-javascript'
import 'ace-builds/src-noconflict/mode-php'
import 'ace-builds/src-noconflict/mode-json'
import 'ace-builds/src-noconflict/mode-xml'
import 'ace-builds/src-noconflict/mode-text'
import 'ace-builds/src-noconflict/theme-monokai'
import 'ace-builds/src-noconflict/theme-github'

const message = useMessage()
let dialog: any = null
let aceEditor: any = null

// 响应式数据
const loading = ref(false)
const saving = ref(false)
const currentPath = ref('/')
const fileList = ref<any[]>([])
const showCreateFileModal = ref(false)
const showCreateFolderModal = ref(false)
const showEditFileModal = ref(false)
const showRenameModal = ref(false)
const editFileContent = ref('')
const editFilePath = ref('')
const aceEditorRef = ref()
const selectedRowKeys = ref<string[]>([])
const clipboard = ref<{type: 'copy' | 'cut', items: any[]}>({type: 'copy', items: []})

// 上传任务管理
const uploadTasks = ref<Array<{
  id: string
  fileName: string
  fileSize: number
  progress: number
  status: 'waiting' | 'uploading' | 'completed' | 'error' | 'cancelled'
  speed: number
  remainingTime: number
  errorMessage?: string
  file?: File
  cancelFn?: () => void
}>>([])

let taskIdCounter = 0
const processedFiles = new Set<string>() // 跟踪已处理的文件

// Initialize dialog after component is mounted
onMounted(() => {
  try {
    dialog = useDialog()
  } catch (error) {
    console.warn('Dialog provider not available:', error)
  }
  loadFileList()
})

// 清理ACE编辑器
onUnmounted(() => {
  if (aceEditor) {
    aceEditor.destroy()
  }
})

// 表单数据
const createFileForm = ref({
  name: ''
})

const createFolderForm = ref({
  name: ''
})

const renameForm = ref({
  oldPath: '',
  newName: ''
})

// 表单验证规则
const createFileRules = {
  name: [
    { required: true, message: '请输入文件名', trigger: 'blur' }
  ]
}

const createFolderRules = {
  name: [
    { required: true, message: '请输入文件夹名', trigger: 'blur' }
  ]
}

const renameRules = {
  newName: [
    { required: true, message: '请输入新名称', trigger: 'blur' }
  ]
}

// 分页配置
const pagination = ref({
  page: 1,
  pageSize: 50,
  showSizePicker: true,
  pageSizes: [25, 50, 100],
  onChange: (page: number) => {
    pagination.value.page = page
    loadFileList()
  },
  onUpdatePageSize: (pageSize: number) => {
    pagination.value.pageSize = pageSize
    pagination.value.page = 1
    loadFileList()
  }
})

// 路径部分计算属性
const pathParts = computed(() => {
  return currentPath.value.split('/').filter(part => part !== '')
})

// 初始化ACE编辑器
const initAceEditor = () => {
  if (aceEditorRef.value) {
    // 如果已经存在编辑器，先销毁
    if (aceEditor) {
      aceEditor.destroy()
      aceEditor = null
    }
    
    // 创建新的编辑器实例
    aceEditor = ace.edit(aceEditorRef.value)
    aceEditor.setTheme('ace/theme/github')
    aceEditor.session.setMode('ace/mode/text')
    aceEditor.setOptions({
      fontSize: 14,
      showPrintMargin: false,
      wrap: true,
      enableBasicAutocompletion: true,
      enableLiveAutocompletion: true
    })
    
    console.log('ACE Editor initialized') // 调试日志
  }
}

// 根据文件扩展名设置编辑器模式
const setEditorMode = (filePath: string) => {
  if (!aceEditor) return
  
  const ext = filePath.split('.').pop()?.toLowerCase()
  let mode = 'ace/mode/text'
  
  switch (ext) {
    case 'html':
    case 'htm':
      mode = 'ace/mode/html'
      break
    case 'css':
      mode = 'ace/mode/css'
      break
    case 'js':
    case 'jsx':
      mode = 'ace/mode/javascript'
      break
    case 'php':
      mode = 'ace/mode/php'
      break
    case 'json':
      mode = 'ace/mode/json'
      break
    case 'xml':
      mode = 'ace/mode/xml'
      break
    default:
      mode = 'ace/mode/text'
  }
  
  aceEditor.session.setMode(mode)
}

// 获取编辑器内容
const getEditorContent = () => {
  if (aceEditor) {
    return aceEditor.getValue()
  }
  return editFileContent.value
}

// 表格列定义
const columns: DataTableColumns = [
  {
    type: 'selection'
  },
  {
    title: '文件名',
    key: 'name',
    render(row: any) {
      const isDirectory = row.type === 'dir'
      return h('div', { style: 'display: flex; align-items: center; cursor: pointer;' }, [
        h(NIcon, { 
          size: 18, 
          style: 'margin-right: 8px; color: ' + (isDirectory ? '#18a058' : '#666')
        }, {
          default: () => isDirectory ? h(FolderOpenOutline) : h(DocumentOutline)
        }),
        h('span', {
          style: isDirectory ? 'color: #18a058; font-weight: 500;' : '',
          onClick: () => isDirectory ? handleFolderClick(row.name) : null
        }, row.name)
      ])
    }
  },
  {
    title: '大小',
    key: 'size',
    render(row: any) {
      if (row.type === 'dir') {
        return '-'
      }
      return formatFileSize(row.size)
    }
  },
  {
    title: '修改时间',
    key: 'mtime',
    render(row: any) {
      return new Date(row.mtime * 1000).toLocaleString()
    }
  },
  {
    title: '操作',
    key: 'actions',
    render(row: any) {
      const actions = []
      
      if (row.type !== 'dir') {
        actions.push(
          h(NButton, {
            size: 'small',
            type: 'primary',
            style: 'margin-right: 8px;',
            onClick: () => handleEditFile(row)
          }, {
            default: () => '编辑',
            icon: () => h(NIcon, null, { default: () => h(CreateOutline) })
          })
        )
      }
      
      actions.push(
        h(NButton, {
          size: 'small',
          style: 'margin-right: 8px;',
          onClick: () => handleCopyFile(row)
        }, {
          default: () => '复制',
          icon: () => h(NIcon, null, { default: () => h(CopyOutline) })
        }),
        h(NButton, {
          size: 'small',
          style: 'margin-right: 8px;',
          onClick: () => handleCutFile(row)
        }, {
          default: () => '剪切',
          icon: () => h(NIcon, null, { default: () => h(CutOutline) })
        }),
        h(NButton, {
          size: 'small',
          style: 'margin-right: 8px;',
          onClick: () => handleRenameFile(row)
        }, {
          default: () => '重命名'
        }),
        h(NButton, {
          size: 'small',
          type: 'error',
          onClick: () => handleDeleteFile(row)
        }, {
          default: () => '删除',
          icon: () => h(NIcon, null, { default: () => h(TrashOutline) })
        })
      )
      
      return h('div', actions)
    }
  }
]

// 获取到指定索引的路径
const getPathUpTo = (index: number) => {
  const parts = pathParts.value.slice(0, index + 1)
  return '/' + parts.join('/')
}

// 加载文件列表
const loadFileList = async () => {
  loading.value = true
  try {
    // 确保路径正确传递给后端
    let apiPath = currentPath.value
    if (apiPath === '/') {
      // 根目录情况，让后端使用用户的站点路径
      apiPath = ''
    }
    
    console.log('Loading files for path:', apiPath) // 调试日志
    
    const response = await fetch(`/api/files?path=${encodeURIComponent(apiPath)}&page=${pagination.value.page}&limit=${pagination.value.pageSize}`, {
      headers: {
        'X-Username': localStorage.getItem('username') || ''
      }
    })
    
    if (!response.ok) {
      throw new Error('Failed to load file list')
    }
    
    const data = await response.json()
    console.log('Received data:', data) // 调试日志
    
    // 合并目录和文件，添加类型标识和唯一key
    const directories = (data.dir || []).map((item: any, index: number) => ({
      ...item,
      key: `dir-${item.nm}-${index}`, // 添加唯一key
      name: item.nm,
      size: item.sz,
      mtime: item.mt,
      type: 'dir'
    }))
    
    const files = (data.files || []).map((item: any, index: number) => ({
      ...item,
      key: `file-${item.nm}-${index}`, // 添加唯一key
      name: item.nm,
      size: item.sz,
      mtime: item.mt,
      type: 'file'
    }))
    
    fileList.value = [...directories, ...files]
  } catch (error) {
    message.error('加载文件列表失败')
    console.error('Error loading file list:', error)
  } finally {
    loading.value = false
  }
}

// 处理文件夹点击导航
const handleFolderClick = (folderName: string) => {
  let newPath
  if (currentPath.value === '/' || currentPath.value === '') {
    newPath = folderName
  } else {
    newPath = currentPath.value + '/' + folderName
  }
  console.log('Navigating from', currentPath.value, 'to', newPath) // 调试日志
  navigateToPath(newPath)
}

// 导航到指定路径
const navigateToPath = (path: string) => {
  console.log('Setting current path to:', path) // 调试日志
  currentPath.value = path
  pagination.value.page = 1
  loadFileList()
}

// 刷新文件列表
const refreshFileList = () => {
  loadFileList()
}

// 处理页面变化
const handlePageChange = (page: number) => {
  pagination.value.page = page
  loadFileList()
}

// 格式化文件大小
const formatFileSize = (bytes: number) => {
  if (bytes === 0) return '0 B'
  const k = 1024
  const sizes = ['B', 'KB', 'MB', 'GB']
  const i = Math.floor(Math.log(bytes) / Math.log(k))
  return parseFloat((bytes / Math.pow(k, i)).toFixed(2)) + ' ' + sizes[i]
}

// 处理编辑文件
const handleEditFile = async (file: any) => {
  try {
    const filePath = getFullPath(file.name)
    const response = await fetch(`/api/files/content?path=${encodeURIComponent(filePath)}`, {
      headers: {
        'X-Username': localStorage.getItem('username') || ''
      }
    })
    
    if (!response.ok) {
      throw new Error('Failed to load file content')
    }
    
    const data = await response.json()
    editFileContent.value = data.data || ''
    editFilePath.value = filePath
    
    console.log('File content loaded:', editFileContent.value.length, 'characters') // 调试日志
    
    showEditFileModal.value = true
    
    // 等待模态框显示后再初始化编辑器
    await nextTick()
    await new Promise(resolve => setTimeout(resolve, 100)) // 额外等待确保DOM完全渲染
    
    initAceEditor()
    setEditorMode(filePath)
    
    if (aceEditor) {
      console.log('Setting editor content:', editFileContent.value.length, 'characters') // 调试日志
      aceEditor.setValue(editFileContent.value, -1) // -1表示光标移到开始位置
      aceEditor.clearSelection() // 清除选择
      console.log('Editor content set, current value length:', aceEditor.getValue().length) // 调试日志
    } else {
      console.error('ACE Editor not initialized') // 调试日志
    }
  } catch (error) {
    message.error('加载文件内容失败')
    console.error('Error loading file content:', error)
  }
}

// 处理保存文件
const handleSaveFile = async () => {
  saving.value = true
  try {
    const content = getEditorContent()
    const response = await fetch('/api/files/content', {
      method: 'POST',
      headers: {
        'Content-Type': 'application/json',
        'X-Username': localStorage.getItem('username') || ''
      },
      body: JSON.stringify({
        path: editFilePath.value,
        content: content
      })
    })
    
    if (!response.ok) {
      throw new Error('Failed to save file')
    }
    
    message.success('文件保存成功')
  } catch (error) {
    message.error('保存文件失败')
    console.error('Error saving file:', error)
  } finally {
    saving.value = false
  }
}

// 获取完整文件路径
const getFullPath = (fileName: string) => {
  // 构建相对于用户站点根目录的完整路径
  let fullPath
  if (currentPath.value === '/' || currentPath.value === '') {
    fullPath = fileName
  } else {
    fullPath = currentPath.value + '/' + fileName
  }
  console.log('Full path for', fileName, ':', fullPath) // 调试日志
  return fullPath
}

// 处理创建文件
const handleCreateFile = async () => {
  try {
    const fullPath = getFullPath(createFileForm.value.name)
    const response = await fetch('/api/files', {
      method: 'POST',
      headers: {
        'Content-Type': 'application/json',
        'X-Username': localStorage.getItem('username') || ''
      },
      body: JSON.stringify({
        path: fullPath
      })
    })
    
    if (!response.ok) {
      throw new Error('Failed to create file')
    }
    
    message.success('文件创建成功')
    showCreateFileModal.value = false
    createFileForm.value.name = ''
    refreshFileList()
  } catch (error) {
    message.error('创建文件失败')
    console.error('Error creating file:', error)
  }
}

// 处理创建文件夹
const handleCreateFolder = async () => {
  try {
    const fullPath = getFullPath(createFolderForm.value.name)
    const response = await fetch('/api/files/folder', {
      method: 'POST',
      headers: {
        'Content-Type': 'application/json',
        'X-Username': localStorage.getItem('username') || ''
      },
      body: JSON.stringify({
        path: fullPath
      })
    })
    
    if (!response.ok) {
      throw new Error('Failed to create folder')
    }
    
    message.success('文件夹创建成功')
    showCreateFolderModal.value = false
    createFolderForm.value.name = ''
    refreshFileList()
  } catch (error) {
    message.error('创建文件夹失败')
    console.error('Error creating folder:', error)
  }
}

// 处理重命名文件
const handleRenameFile = (file: any) => {
  renameForm.value.oldPath = getFullPath(file.name)
  renameForm.value.newName = file.name
  showRenameModal.value = true
}

// 处理重命名
const handleRename = async () => {
  try {
    const newPath = getFullPath(renameForm.value.newName)
    const response = await fetch('/api/files/rename', {
      method: 'PUT',
      headers: {
        'Content-Type': 'application/json',
        'X-Username': localStorage.getItem('username') || ''
      },
      body: JSON.stringify({
        old_path: renameForm.value.oldPath,
        new_path: newPath
      })
    })
    
    if (!response.ok) {
      throw new Error('Failed to rename file')
    }
    
    message.success('重命名成功')
    showRenameModal.value = false
    refreshFileList()
  } catch (error) {
    message.error('重命名失败')
    console.error('Error renaming file:', error)
  }
}

// 处理删除文件
const handleDeleteFile = (file: any) => {
  if (!dialog) {
    // Fallback to confirm dialog if useDialog is not available
    if (confirm(`确定要删除 "${file.name}" 吗？此操作不可恢复。`)) {
      performDeleteFile(file)
    }
    return
  }

  dialog.warning({
    title: '确认删除',
    content: `确定要删除 "${file.name}" 吗？此操作不可恢复。`,
    positiveText: '删除',
    negativeText: '取消',
    onPositiveClick: () => performDeleteFile(file)
  })
}

// 执行删除文件操作
const performDeleteFile = async (file: any) => {
  try {
    const filePath = getFullPath(file.name)
    const response = await fetch('/api/files', {
      method: 'DELETE',
      headers: {
        'Content-Type': 'application/json',
        'X-Username': localStorage.getItem('username') || ''
      },
      body: JSON.stringify({
        path: filePath
      })
    })
    
    if (!response.ok) {
      throw new Error('Failed to delete file')
    }
    
    message.success('删除成功')
    refreshFileList()
  } catch (error) {
    message.error('删除失败')
    console.error('Error deleting file:', error)
  }
}

// 处理单个文件复制
const handleCopyFile = (file: any) => {
  // 保存文件的完整路径信息
  const fileWithPath = {
    ...file,
    fullPath: getFullPath(file.name), // 保存完整路径
    originalPath: currentPath.value    // 保存原始目录路径
  }
  
  clipboard.value = {
    type: 'copy',
    items: [fileWithPath]
  }
  message.success(`已复制 "${file.name}"`)
}

// 处理单个文件剪切
const handleCutFile = (file: any) => {
  // 保存文件的完整路径信息
  const fileWithPath = {
    ...file,
    fullPath: getFullPath(file.name), // 保存完整路径
    originalPath: currentPath.value    // 保存原始目录路径
  }
  
  clipboard.value = {
    type: 'cut',
    items: [fileWithPath]
  }
  message.success(`已剪切 "${file.name}"`)
}

// 处理批量复制
const handleBatchCopy = () => {
  const selectedFiles = fileList.value.filter(file => selectedRowKeys.value.includes(file.key))
  const filesWithPath = selectedFiles.map(file => ({
    ...file,
    fullPath: getFullPath(file.name), // 保存完整路径
    originalPath: currentPath.value    // 保存原始目录路径
  }))
  
  clipboard.value = {
    type: 'copy',
    items: filesWithPath
  }
  message.success(`已复制 ${selectedFiles.length} 项`)
}

// 处理批量剪切
const handleBatchCut = () => {
  const selectedFiles = fileList.value.filter(file => selectedRowKeys.value.includes(file.key))
  const filesWithPath = selectedFiles.map(file => ({
    ...file,
    fullPath: getFullPath(file.name), // 保存完整路径
    originalPath: currentPath.value    // 保存原始目录路径
  }))
  
  clipboard.value = {
    type: 'cut',
    items: filesWithPath
  }
  message.success(`已剪切 ${selectedFiles.length} 项`)
}

// 处理批量删除
const handleBatchDelete = () => {
  const selectedFiles = fileList.value.filter(file => selectedRowKeys.value.includes(file.key))
  
  if (!dialog) {
    if (confirm(`确定要删除选中的 ${selectedFiles.length} 项吗？此操作不可恢复。`)) {
      performBatchDelete(selectedFiles)
    }
    return
  }

  dialog.warning({
    title: '确认删除',
    content: `确定要删除选中的 ${selectedFiles.length} 项吗？此操作不可恢复。`,
    positiveText: '删除',
    negativeText: '取消',
    onPositiveClick: () => performBatchDelete(selectedFiles)
  })
}

// 执行批量删除
const performBatchDelete = async (files: any[]) => {
  try {
    for (const file of files) {
      const filePath = getFullPath(file.name)
      const response = await fetch('/api/files', {
        method: 'DELETE',
        headers: {
          'Content-Type': 'application/json',
          'X-Username': localStorage.getItem('username') || ''
        },
        body: JSON.stringify({
          path: filePath
        })
      })
      
      if (!response.ok) {
        throw new Error(`Failed to delete ${file.name}`)
      }
    }
    
    message.success(`成功删除 ${files.length} 项`)
    selectedRowKeys.value = []
    refreshFileList()
  } catch (error) {
    message.error('批量删除失败')
    console.error('Error batch deleting files:', error)
  }
}

// 处理粘贴
const handlePaste = async () => {
  if (clipboard.value.items.length === 0) {
    message.warning('剪贴板为空')
    return
  }

  try {
    for (const item of clipboard.value.items) {
      // 源路径：使用保存的完整路径（相对于用户站点根目录）
      const sourcePath = item.fullPath || item.name
      
      // 目标路径：当前目录 + 文件名
      let targetPath
      if (currentPath.value === '/' || currentPath.value === '') {
        targetPath = item.name
      } else {
        targetPath = currentPath.value + '/' + item.name
      }
      
      // 如果是复制到同一目录，需要重命名
      if (clipboard.value.type === 'copy' && sourcePath === targetPath) {
        const ext = item.name.includes('.') ? '.' + item.name.split('.').pop() : ''
        const nameWithoutExt = ext ? item.name.replace(ext, '') : item.name
        targetPath = currentPath.value === '/' || currentPath.value === '' 
          ? `${nameWithoutExt}_copy${ext}`
          : `${currentPath.value}/${nameWithoutExt}_copy${ext}`
      }
      
      console.log('Paste operation:', {
        type: clipboard.value.type,
        source: sourcePath,
        target: targetPath,
        currentPath: currentPath.value,
        originalPath: item.originalPath
      })
      
      if (clipboard.value.type === 'copy') {
        // 复制文件
        const response = await fetch('/api/files/copy', {
          method: 'POST',
          headers: {
            'Content-Type': 'application/json',
            'X-Username': localStorage.getItem('username') || ''
          },
          body: JSON.stringify({
            source_path: sourcePath,
            target_path: targetPath
          })
        })
        
        if (!response.ok) {
          const errorData = await response.json()
          throw new Error(`Failed to copy ${item.name}: ${errorData.error}`)
        }
      } else {
        // 移动文件（剪切）
        const response = await fetch('/api/files/move', {
          method: 'POST',
          headers: {
            'Content-Type': 'application/json',
            'X-Username': localStorage.getItem('username') || ''
          },
          body: JSON.stringify({
            source_path: sourcePath,
            target_path: targetPath
          })
        })
        
        if (!response.ok) {
          const errorData = await response.json()
          throw new Error(`Failed to move ${item.name}: ${errorData.error}`)
        }
      }
    }
    
    message.success(`成功${clipboard.value.type === 'copy' ? '复制' : '移动'} ${clipboard.value.items.length} 项`)
    
    // 如果是剪切操作，清空剪贴板
    if (clipboard.value.type === 'cut') {
      clipboard.value.items = []
    }
    
    refreshFileList()
  } catch (error) {
    message.error('粘贴操作失败: ' + (error as Error).message)
    console.error('Error pasting files:', error)
  }
}

// 文件上传相关变量

// 创建上传任务
const createUploadTask = (file: File) => {
  const task = {
    id: `upload_${++taskIdCounter}`,
    fileName: file.name,
    fileSize: file.size,
    progress: 0,
    status: 'waiting' as const,
    speed: 0,
    remainingTime: 0,
    file: file,
    cancelFn: undefined as (() => void) | undefined
  }
  uploadTasks.value.push(task)
  return task
}

// 更新上传任务
const updateUploadTask = (taskId: string, updates: Partial<typeof uploadTasks.value[0]>) => {
  const task = uploadTasks.value.find(t => t.id === taskId)
  if (task) {
    Object.assign(task, updates)
  }
}

// 移除上传任务
const removeTask = (task: any) => {
  const index = uploadTasks.value.findIndex(t => t.id === task.id)
  if (index > -1) {
    uploadTasks.value.splice(index, 1)
  }
  
  // 同时从已处理文件集合中移除
  if (task.file && task.file instanceof File) {
    const fileId = `${task.file.name}_${task.file.size}_${task.file.lastModified}`
    processedFiles.delete(fileId)
  }
}

// 清除已完成的任务
const clearCompletedTasks = () => {
  const completedTasks = uploadTasks.value.filter(task => 
    task.status === 'completed' || task.status === 'error'
  )
  
  // 从已处理文件集合中移除已完成的任务
  completedTasks.forEach(task => {
    if (task.file && task.file instanceof File) {
      const fileId = `${task.file.name}_${task.file.size}_${task.file.lastModified}`
      processedFiles.delete(fileId)
    }
  })
  
  uploadTasks.value = uploadTasks.value.filter(task => 
    task.status !== 'completed' && task.status !== 'error'
  )
}

// 取消上传
const cancelUpload = (task: any) => {
  if (task.cancelFn) {
    task.cancelFn()
  }
  updateUploadTask(task.id, { status: 'cancelled' })
}

// 重试上传
const retryUpload = async (task: any) => {
  if (task.file && task.file instanceof File) {
    // 从已处理文件集合中移除，允许重新上传
    const fileId = `${task.file.name}_${task.file.size}_${task.file.lastModified}`
    processedFiles.delete(fileId)
    
    updateUploadTask(task.id, { 
      status: 'waiting', 
      progress: 0, 
      speed: 0, 
      remainingTime: 0,
      errorMessage: undefined 
    })
    
    try {
      await handleFileUpload(task.file, task.id)
    } catch (error) {
      console.error('Retry upload failed:', error)
      updateUploadTask(task.id, { 
        status: 'error', 
        errorMessage: (error as Error).message || '重试失败' 
      })
    }
  } else {
    message.error('无法重试：文件对象无效')
  }
}

// 获取任务图标颜色
const getTaskIconColor = (status: string) => {
  switch (status) {
    case 'completed': return '#18a058'
    case 'error': return '#d03050'
    case 'uploading': return '#2080f0'
    default: return '#666'
  }
}

// 获取进度条颜色
const getProgressColor = (status: string) => {
  switch (status) {
    case 'completed': return '#18a058'
    case 'error': return '#d03050'
    case 'uploading': return '#2080f0'
    default: return '#f0a020'
  }
}

// 格式化时间
const formatTime = (seconds: number) => {
  if (seconds < 60) {
    return `${Math.round(seconds)}秒`
  } else if (seconds < 3600) {
    return `${Math.round(seconds / 60)}分钟`
  } else {
    return `${Math.round(seconds / 3600)}小时`
  }
}

// 上传前处理
const handleBeforeUpload = async (data: { file: any, fileList: any[] }) => {
  // Naive UI传递的是包装对象，需要提取真正的File对象
  let actualFile: File
  
  if (data.file && data.file.file && data.file.file instanceof File) {
    // Naive UI包装对象，提取真正的File
    actualFile = data.file.file
  } else if (data.file instanceof File) {
    // 直接的File对象
    actualFile = data.file
  } else {
    console.error('Invalid file object:', data.file)
    message.error('无效的文件对象')
    return false
  }
  
  console.log('Processing file:', {
    name: actualFile.name,
    size: actualFile.size,
    type: actualFile.type,
    constructor: actualFile.constructor.name
  })
  
  // 生成文件唯一标识
  const fileId = `${actualFile.name}_${actualFile.size}_${actualFile.lastModified}`
  
  // 检查是否已经处理过这个文件
  if (processedFiles.has(fileId)) {
    console.log('File already processed:', actualFile.name)
    return false // 阻止上传
  }
  
  // 标记文件为已处理
  processedFiles.add(fileId)
  
  // 创建上传任务并开始上传
  const task = createUploadTask(actualFile)
  
  // 异步处理上传，不阻塞UI
  setTimeout(async () => {
    try {
      await handleFileUpload(actualFile, task.id)
    } catch (error) {
      console.error('Upload error:', error)
      updateUploadTask(task.id, { 
        status: 'error', 
        errorMessage: (error as Error).message || '上传失败' 
      })
    }
  }, 0)
  
  return false // 阻止默认上传行为
}

// 处理文件上传
const handleFileUpload = async (file: File, taskId: string) => {
  let cancelled = false
  
  // 设置取消函数
  updateUploadTask(taskId, { 
    status: 'uploading',
    cancelFn: () => { cancelled = true }
  })
  
  try {
    // 检查文件大小，大于10MB使用分片上传
    const fileSize = file.size
    
    if (fileSize > 10 * 1024 * 1024) {
      // 大文件分片上传
      await handleChunkUpload(file, taskId, () => cancelled)
    } else {
      // 小文件直接上传
      await handleSimpleUpload(file, taskId, () => cancelled)
    }
    
    if (!cancelled) {
      updateUploadTask(taskId, { 
        status: 'completed', 
        progress: 100 
      })
      message.success(`文件 "${file.name}" 上传成功`)
      refreshFileList()
    }
  } catch (error) {
    if (!cancelled) {
      updateUploadTask(taskId, { 
        status: 'error', 
        errorMessage: (error as Error).message || '上传失败' 
      })
      message.error('上传失败: ' + (error as Error).message)
    }
    throw error
  }
}

// 简单文件上传
const handleSimpleUpload = async (file: File, taskId: string, isCancelled: () => boolean) => {
  // 验证文件对象
  if (!file || !(file instanceof File)) {
    throw new Error('Invalid file object')
  }
  
  console.log('Uploading file:', {
    name: file.name,
    size: file.size,
    type: file.type,
    lastModified: file.lastModified
  })
  
  const formData = new FormData()
  formData.append('file', file, file.name) // 明确指定文件名
  formData.append('file_path', currentPath.value === '/' ? '' : currentPath.value)
  
  // 调试：打印FormData内容
  console.log('FormData entries:')
  for (let [key, value] of formData.entries()) {
    console.log(key, value)
  }
  
  return new Promise((resolve, reject) => {
    const xhr = new XMLHttpRequest()
    
    xhr.upload.addEventListener('progress', (event) => {
      if (event.lengthComputable && !isCancelled()) {
        const progress = (event.loaded / event.total) * 100
        updateUploadTask(taskId, { progress })
      }
    })
    
    xhr.addEventListener('load', () => {
      console.log('Upload response status:', xhr.status)
      console.log('Upload response text:', xhr.responseText)
      
      if (xhr.status >= 200 && xhr.status < 300) {
        try {
          const response = JSON.parse(xhr.responseText)
          resolve(response)
        } catch (e) {
          resolve(xhr.responseText)
        }
      } else {
        try {
          const errorResponse = JSON.parse(xhr.responseText)
          reject(new Error(errorResponse.error || 'Upload failed'))
        } catch (e) {
          reject(new Error(`HTTP ${xhr.status}: ${xhr.statusText}`))
        }
      }
    })
    
    xhr.addEventListener('error', () => {
      reject(new Error('Network error'))
    })
    
    xhr.addEventListener('abort', () => {
      reject(new Error('Upload cancelled'))
    })
    
    // 设置取消函数
    updateUploadTask(taskId, { 
      cancelFn: () => xhr.abort()
    })
    
    xhr.open('POST', '/api/files/upload')
    xhr.setRequestHeader('X-Username', localStorage.getItem('username') || '')
    // 不要手动设置Content-Type，让浏览器自动设置multipart/form-data边界
    xhr.send(formData)
  })
}

// 分片文件上传
const handleChunkUpload = async (file: File, taskId: string, isCancelled: () => boolean) => {
  const fileName = file.name
  const fileSize = file.size
  const chunkSize = 1024 * 1024 // 1MB per chunk
  
  // 检查断点续传
  let uploadedSize = 0
  try {
    const checkResponse = await fetch('/api/files/upload/check', {
      method: 'POST',
      headers: {
        'Content-Type': 'application/json',
        'X-Username': localStorage.getItem('username') || ''
      },
      body: JSON.stringify({
        file_path: currentPath.value === '/' ? '' : currentPath.value,
        file_name: fileName,
        file_size: fileSize
      })
    })
    
    if (checkResponse.ok) {
      const checkData = await checkResponse.json()
      uploadedSize = checkData.size || 0
    }
  } catch (error) {
    console.warn('Failed to check upload status:', error)
  }
  
  // 开始分片上传
  let currentStart = uploadedSize
  const startTime = Date.now()
  let lastUpdateTime = startTime
  let lastUploadedSize = uploadedSize
  
  // 更新初始进度
  const initialProgress = (uploadedSize / fileSize) * 100
  updateUploadTask(taskId, { progress: initialProgress })
  
  while (currentStart < fileSize && !isCancelled()) {
    const end = Math.min(currentStart + chunkSize, fileSize)
    const chunk = file.slice(currentStart, end)
    
    const formData = new FormData()
    formData.append('chunk', chunk)
    formData.append('file_path', currentPath.value === '/' ? '' : currentPath.value)
    formData.append('file_name', fileName)
    formData.append('file_size', fileSize.toString())
    formData.append('start', currentStart.toString())
    
    try {
      const response = await fetch('/api/files/upload/chunk', {
        method: 'POST',
        headers: {
          'X-Username': localStorage.getItem('username') || ''
        },
        body: formData
      })
      
      if (!response.ok) {
        throw new Error('Chunk upload failed')
      }
      
      const data = await response.json()
      
      if (data.error === 1) {
        // 上传完成
        updateUploadTask(taskId, { 
          progress: 100,
          speed: 0,
          remainingTime: 0
        })
        break
      } else if (data.error === 0) {
        // 继续上传下一片
        currentStart = data.size
        const progress = (currentStart / fileSize) * 100
        
        // 计算上传速度和剩余时间
        const now = Date.now()
        const timeDiff = (now - lastUpdateTime) / 1000
        const sizeDiff = currentStart - lastUploadedSize
        
        if (timeDiff > 0) {
          const speed = sizeDiff / timeDiff
          const remainingBytes = fileSize - currentStart
          const remainingTime = remainingBytes / speed
          
          updateUploadTask(taskId, { 
            progress,
            speed,
            remainingTime
          })
          
          lastUpdateTime = now
          lastUploadedSize = currentStart
        } else {
          updateUploadTask(taskId, { progress })
        }
      } else {
        throw new Error(data.msg || 'Upload failed')
      }
    } catch (error) {
      if (!isCancelled()) {
        throw error
      }
      break
    }
  }
  
  if (isCancelled()) {
    throw new Error('Upload cancelled')
  }
}

// 组件挂载时加载文件列表
// onMounted(() => {
//   loadFileList()
// })
</script>

<style scoped>
.file-manager {
  max-width: 1400px;
  margin: 0 auto;
}

.file-manager-card {
  background: rgba(255, 255, 255, 0.95);
  backdrop-filter: blur(10px);
  border-radius: 16px;
  box-shadow: 0 8px 32px rgba(0, 0, 0, 0.1);
}

.header-section {
  display: flex;
  align-items: center;
  justify-content: space-between;
}

.title-section {
  display: flex;
  align-items: center;
  gap: 12px;
}

.title-section h2 {
  margin: 0;
  font-size: 20px;
  font-weight: 600;
  color: #334155;
}

.action-btn {
  border-radius: 8px;
  font-weight: 500;
  transition: all 0.3s ease;
}

.action-btn:hover {
  transform: translateY(-1px);
  box-shadow: 0 4px 12px rgba(0, 0, 0, 0.15);
}

.breadcrumb-section {
  background: rgba(248, 250, 252, 0.8);
  border-radius: 12px;
  padding: 16px 20px;
  margin-bottom: 20px;
  border: 1px solid rgba(226, 232, 240, 0.8);
}

.path-breadcrumb {
  margin: 0;
}

.breadcrumb-item {
  cursor: pointer;
  transition: all 0.2s ease;
}

.breadcrumb-item:hover {
  color: #18a058;
}

.batch-toolbar {
  background: linear-gradient(135deg, #e0f2fe 0%, #f3e5f5 100%);
  border: 1px solid rgba(24, 160, 88, 0.2);
  margin-bottom: 16px;
  border-radius: 12px;
}

.clipboard-toolbar {
  background: linear-gradient(135deg, #fff3e0 0%, #fce4ec 100%);
  border: 1px solid rgba(255, 152, 0, 0.2);
  margin-bottom: 16px;
  border-radius: 12px;
}

.upload-progress-card {
  background: linear-gradient(135deg, #f0f9ff 0%, #f0fdf4 100%);
  border: 1px solid rgba(24, 160, 88, 0.2);
  margin-bottom: 16px;
  border-radius: 12px;
}

.upload-header {
  display: flex;
  align-items: center;
  gap: 8px;
  font-weight: 600;
}

.upload-tasks {
  max-height: 300px;
  overflow-y: auto;
}

.upload-task {
  display: flex;
  align-items: center;
  justify-content: space-between;
  padding: 12px 16px;
  margin-bottom: 8px;
  background: rgba(255, 255, 255, 0.8);
  border-radius: 8px;
  border: 1px solid rgba(226, 232, 240, 0.8);
  transition: all 0.2s ease;
}

.upload-task:last-child {
  margin-bottom: 0;
}

.upload-task.completed {
  background: rgba(24, 160, 88, 0.05);
  border-color: rgba(24, 160, 88, 0.2);
}

.upload-task.error {
  background: rgba(208, 48, 80, 0.05);
  border-color: rgba(208, 48, 80, 0.2);
}

.task-info {
  flex: 1;
  margin-right: 16px;
}

.task-header {
  display: flex;
  align-items: center;
  gap: 8px;
  margin-bottom: 8px;
}

.task-name {
  font-weight: 500;
  color: #334155;
  flex: 1;
  overflow: hidden;
  text-overflow: ellipsis;
  white-space: nowrap;
}

.task-size {
  font-size: 12px;
  color: #64748b;
  background: rgba(248, 250, 252, 0.8);
  padding: 2px 8px;
  border-radius: 4px;
}

.task-progress {
  margin-top: 4px;
}

.progress-info {
  display: flex;
  justify-content: space-between;
  align-items: center;
  margin-top: 4px;
  font-size: 12px;
}

.progress-text {
  color: #334155;
  font-weight: 500;
}

.remaining-time {
  color: #64748b;
}

.status-text {
  font-weight: 500;
}

.status-text.success {
  color: #18a058;
}

.status-text.error {
  color: #d03050;
}

.task-actions {
  display: flex;
  gap: 8px;
  align-items: center;
}

.batch-btn, .clipboard-btn {
  border-radius: 6px;
  font-weight: 500;
  transition: all 0.2s ease;
}

.batch-btn:hover, .clipboard-btn:hover {
  transform: translateY(-1px);
}

.editor-container {
  height: 500px;
  border: 2px solid #e2e8f0;
  border-radius: 12px;
  overflow: hidden;
  background: #ffffff;
  box-shadow: inset 0 2px 4px rgba(0, 0, 0, 0.06);
}

.ace-editor {
  width: 100%;
  height: 100%;
  font-family: 'JetBrains Mono', 'Fira Code', 'Monaco', 'Menlo', 'Ubuntu Mono', monospace;
}

/* ACE编辑器样式覆盖 */
:deep(.ace_editor) {
  font-family: 'JetBrains Mono', 'Fira Code', 'Monaco', 'Menlo', 'Ubuntu Mono', monospace;
  font-size: 14px;
  line-height: 1.5;
}

:deep(.ace_gutter) {
  background: #f8fafc;
  border-right: 1px solid #e2e8f0;
  color: #64748b;
}

:deep(.ace_gutter-active-line) {
  background: #f1f5f9;
}

:deep(.ace_active-line) {
  background: rgba(24, 160, 88, 0.05);
}

/* 数据表格样式 */
:deep(.n-data-table) {
  border-radius: 12px;
  overflow: hidden;
  box-shadow: 0 4px 20px rgba(0, 0, 0, 0.08);
}

:deep(.n-data-table-th) {
  background: linear-gradient(135deg, #f8fafc 0%, #f1f5f9 100%);
  font-weight: 600;
  color: #334155;
  border-bottom: 2px solid #e2e8f0;
}

:deep(.n-data-table-td) {
  border-bottom: 1px solid #f1f5f9;
  transition: all 0.2s ease;
}

:deep(.n-data-table-tr:hover .n-data-table-td) {
  background: rgba(24, 160, 88, 0.02);
}

/* 模态框样式 */
:deep(.n-modal) {
  border-radius: 16px;
  overflow: hidden;
}

:deep(.n-card.n-modal) {
  box-shadow: 0 20px 60px rgba(0, 0, 0, 0.2);
}

/* 按钮样式 */
:deep(.n-button--primary-type) {
  background: linear-gradient(135deg, #18a058, #36ad6a);
  border: none;
  border-radius: 8px;
  font-weight: 500;
}

:deep(.n-button--primary-type:hover) {
  background: linear-gradient(135deg, #36ad6a, #18a058);
  transform: translateY(-1px);
  box-shadow: 0 4px 12px rgba(24, 160, 88, 0.3);
}

:deep(.n-button--info-type) {
  background: linear-gradient(135deg, #2080f0, #4098fc);
  border: none;
  border-radius: 8px;
  font-weight: 500;
}

:deep(.n-button--info-type:hover) {
  background: linear-gradient(135deg, #4098fc, #2080f0);
  transform: translateY(-1px);
  box-shadow: 0 4px 12px rgba(32, 128, 240, 0.3);
}

/* 响应式设计 */
@media (max-width: 768px) {
  .file-manager {
    padding: 0 8px;
  }
  
  .header-section {
    flex-direction: column;
    gap: 16px;
    align-items: flex-start;
  }
  
  .breadcrumb-section {
    padding: 12px 16px;
  }
  
  .batch-toolbar, .clipboard-toolbar {
    padding: 12px;
  }
  
  .editor-container {
    height: 400px;
  }
}
</style>