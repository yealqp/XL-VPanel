<template>
  <div class="dashboard">

    <!-- 空间使用情况 -->
    <div class="usage-section">
      <n-grid :cols="2" :x-gap="24" :y-gap="24">
        <n-grid-item>
          <n-card class="usage-card">
            <template #header>
              <div class="card-header">
                <n-icon size="20" color="#18a058">
                  <FolderOutline />
                </n-icon>
                网页空间用量
              </div>
            </template>
            <SimpleSpaceChart
              :used="stats.web_space_used"
              :total="stats.web_space_limit"
              title="网页空间"
              unit="MB"
            />
          </n-card>
        </n-grid-item>

        <n-grid-item>
          <n-card class="usage-card">
            <template #header>
              <div class="card-header">
                <n-icon size="20" color="#f0a020">
                  <SaveOutline />
                </n-icon>
                数据库空间用量
              </div>
            </template>
            <SimpleSpaceChart
              :used="stats.db_space_used"
              :total="stats.db_space_limit"
              title="数据库空间"
              unit="MB"
            />
          </n-card>
        </n-grid-item>
      </n-grid>
    </div>

    <!-- 站点信息 -->
    <n-card title="站点信息" class="info-card">
      <template #header-extra>
        <n-icon size="20" color="#666">
          <InformationCircleOutline />
        </n-icon>
      </template>
      
      <n-grid :cols="3" :x-gap="24" :y-gap="24">
        <!-- 基本信息 -->
        <n-grid-item>
          <div class="info-section">
            <h3 class="section-title">基本信息</h3>
            <n-descriptions :column="1" label-placement="left" class="info-descriptions">
              <n-descriptions-item label="域名">
                <CopyableText :text="stats.domain || '未配置'" />
              </n-descriptions-item>
              <n-descriptions-item label="站点路径">
                <CopyableText :text="stats.site_path || '未配置'" />
              </n-descriptions-item>
              <n-descriptions-item label="网页空间">
                <n-progress 
                  type="line" 
                  :percentage="webSpacePercentage" 
                  :color="getProgressColor(webSpacePercentage)"
                  :show-indicator="false"
                  style="margin-bottom: 4px;"
                />
                <n-text depth="3" style="font-size: 12px;">
                  {{ stats.web_space_used }}MB / {{ stats.web_space_limit }}MB
                </n-text>
              </n-descriptions-item>
              <n-descriptions-item label="数据库空间">
                <n-progress 
                  type="line" 
                  :percentage="dbSpacePercentage" 
                  :color="getProgressColor(dbSpacePercentage)"
                  :show-indicator="false"
                  style="margin-bottom: 4px;"
                />
                <n-text depth="3" style="font-size: 12px;">
                  {{ stats.db_space_used }}MB / {{ stats.db_space_limit }}MB
                </n-text>
              </n-descriptions-item>
            </n-descriptions>
          </div>
        </n-grid-item>

        <!-- 数据库信息 -->
        <n-grid-item>
          <div class="info-section">
            <h3 class="section-title">
              <n-icon size="16" color="#f0a020" style="margin-right: 8px;">
                <ServerOutline />
              </n-icon>
              数据库信息
            </h3>
            <n-descriptions :column="1" label-placement="left" class="info-descriptions">
              <n-descriptions-item label="数据库地址">
                <CopyableText :text="stats.database_host || '未配置'" />
              </n-descriptions-item>
              <n-descriptions-item label="端口">
                <CopyableText text="3306" />
              </n-descriptions-item>
              <n-descriptions-item label="数据库名">
                <CopyableText :text="stats.database_name || '未配置'" />
              </n-descriptions-item>
              <n-descriptions-item label="用户名">
                <CopyableText :text="stats.database_user || '未配置'" />
              </n-descriptions-item>
              <n-descriptions-item label="密码">
                <CopyableText :text="stats.database_pass || '未配置'" :is-password="true" />
              </n-descriptions-item>
            </n-descriptions>
          </div>
        </n-grid-item>

        <!-- FTP信息 -->
        <n-grid-item>
          <div class="info-section">
            <h3 class="section-title">
              <n-icon size="16" color="#2080f0" style="margin-right: 8px;">
                <CloudUploadOutline />
              </n-icon>
              FTP信息
            </h3>
            <n-descriptions :column="1" label-placement="left" class="info-descriptions">
              <n-descriptions-item label="FTP地址">
                <CopyableText :text="stats.ftp_host || '未配置'" />
              </n-descriptions-item>
              <n-descriptions-item label="端口">
                <CopyableText text="21" />
              </n-descriptions-item>
              <n-descriptions-item label="用户名">
                <CopyableText :text="stats.ftp_user || '未配置'" />
              </n-descriptions-item>
              <n-descriptions-item label="密码">
                <CopyableText :text="stats.ftp_pass || '未配置'" :is-password="true" />
              </n-descriptions-item>
            </n-descriptions>
          </div>
        </n-grid-item>
      </n-grid>
    </n-card>
  </div>
</template>

<script setup lang="ts">
import { ref, onMounted, computed } from "vue";
import SimpleSpaceChart from "../components/SimpleSpaceChart.vue";
import CopyableText from "../components/CopyableText.vue";
import { api } from "../api";
import type { UserStats, User } from "../api";
import { useMessage } from "naive-ui";
import { 
  ServerOutline, 
  FolderOutline, 
  SaveOutline,
  InformationCircleOutline,
  CloudUploadOutline
} from '@vicons/ionicons5';

const message = useMessage();
const currentUser = ref<User | null>(null);

const stats = ref<UserStats>({
  web_space_used: 0,
  web_space_limit: 0,
  db_space_used: 0,
  db_space_limit: 0,
  domain_limit: 0,
  domain_count: 0,
  domain: "",
  site_path: "",
  database_host: "",
  ftp_host: "",
});

const webSpacePercentage = computed(() => {
  if (stats.value.web_space_limit === 0) return 0;
  return Math.round((stats.value.web_space_used / stats.value.web_space_limit) * 100);
});

const dbSpacePercentage = computed(() => {
  if (stats.value.db_space_limit === 0) return 0;
  return Math.round((stats.value.db_space_used / stats.value.db_space_limit) * 100);
});

const getProgressColor = (percentage: number) => {
  if (percentage < 50) return '#18a058';
  if (percentage < 80) return '#f0a020';
  return '#d03050';
};

const loadStats = async () => {
  try {
    const data = await api.getUserStats();
    stats.value = data;
  } catch (error: any) {
    message.error("获取统计数据失败: " + error.message);
  }
};

onMounted(() => {
  // 加载用户信息
  const userStr = localStorage.getItem('user');
  if (userStr) {
    currentUser.value = JSON.parse(userStr);
  }
  
  // 加载统计数据
  loadStats();
});
</script>

<style scoped>
.dashboard {
  max-width: 1400px;
  margin: 0 auto;
}

.welcome-section {
  background: linear-gradient(135deg, #667eea 0%, #764ba2 100%);
  border-radius: 16px;
  padding: 32px;
  margin-bottom: 32px;
  color: white;
  display: flex;
  justify-content: space-between;
  align-items: center;
  box-shadow: 0 8px 32px rgba(102, 126, 234, 0.3);
}

.welcome-content h1 {
  margin: 0 0 8px 0;
  font-size: 32px;
  font-weight: 700;
}

.welcome-subtitle {
  margin: 0;
  font-size: 16px;
  opacity: 0.9;
}

.welcome-stats {
  display: flex;
  gap: 32px;
}

.stat-item {
  display: flex;
  align-items: center;
  gap: 12px;
  background: rgba(255, 255, 255, 0.1);
  padding: 16px 24px;
  border-radius: 12px;
  backdrop-filter: blur(10px);
}

.stat-number {
  font-size: 24px;
  font-weight: 700;
  line-height: 1;
}

.stat-label {
  font-size: 14px;
  opacity: 0.8;
}

.usage-section {
  margin-bottom: 32px;
}

.usage-card {
  height: 100%;
}

.card-header {
  display: flex;
  align-items: center;
  gap: 8px;
  font-weight: 600;
}

.info-card {
  background: rgba(255, 255, 255, 0.95);
}

.info-section {
  background: rgba(248, 250, 252, 0.8);
  border-radius: 12px;
  padding: 24px;
  height: 100%;
  border: 1px solid rgba(226, 232, 240, 0.8);
}

.section-title {
  margin: 0 0 20px 0;
  font-size: 16px;
  font-weight: 600;
  color: #334155;
  display: flex;
  align-items: center;
  padding-bottom: 12px;
  border-bottom: 2px solid rgba(24, 160, 88, 0.1);
}

.info-descriptions {
  margin-top: 16px;
}

:deep(.n-descriptions-item-label) {
  font-weight: 500;
  color: #64748b;
}

:deep(.n-descriptions-item-content) {
  color: #334155;
}

:deep(.n-progress-graph-line-fill) {
  transition: all 0.3s ease;
}

/* 响应式设计 */
@media (max-width: 1200px) {
  .welcome-section {
    flex-direction: column;
    text-align: center;
    gap: 24px;
  }
  
  .welcome-stats {
    justify-content: center;
  }
}

@media (max-width: 768px) {
  .dashboard {
    padding: 0 16px;
  }
  
  .welcome-section {
    padding: 24px;
  }
  
  .welcome-content h1 {
    font-size: 24px;
  }
  
  .welcome-stats {
    flex-direction: column;
    gap: 16px;
    width: 100%;
  }
  
  .stat-item {
    justify-content: center;
  }
  
  .info-section {
    padding: 16px;
  }
}
</style>