<template>
  <n-config-provider :theme="theme">
    <n-message-provider>
      <n-dialog-provider>
        <div v-if="$route.name === 'login'">
          <router-view />
        </div>
        <n-layout v-else style="height: 100vh" class="main-layout">
          <!-- 顶部导航栏 -->
          <n-layout-header class="header" bordered>
            <div class="header-content">
              <div class="logo-section">
                <img
                  src="https://image.mefrp-tpca.yealqp.cn/image/new_logo.webp"
                  alt="logo"
                  class="brand-logo"
                />
              </div>
              <div class="user-section">
                <n-space align="center" :size="16">
                  <n-tag type="success" size="medium" round>
                    <template #icon>
                      <n-icon><PersonOutline /></n-icon>
                    </template>
                    {{ currentUser?.username }}
                  </n-tag>
                  <n-button
                    quaternary
                    @click="handleLogout"
                    size="medium"
                    class="logout-btn"
                  >
                    <template #icon>
                      <n-icon><LogOutOutline /></n-icon>
                    </template>
                    退出登录
                  </n-button>
                </n-space>
              </div>
            </div>
          </n-layout-header>

          <n-layout has-sider style="height: calc(100vh - 80px)">
            <!-- 侧边栏 -->
            <n-layout-sider
              bordered
              collapse-mode="width"
              :collapsed-width="64"
              :width="260"
              show-trigger
              class="sidebar"
            >
              <div class="sidebar-content">
                <n-menu
                  :collapsed-width="64"
                  :collapsed-icon-size="20"
                  :options="menuOptions"
                  :value="activeKey"
                  @update:value="handleMenuSelect"
                  class="sidebar-menu"
                />
              </div>
            </n-layout-sider>

            <!-- 内容区域 -->
            <n-layout-content class="content-area">
              <div class="content-wrapper">
                <router-view />
              </div>
            </n-layout-content>
          </n-layout>
        </n-layout>
      </n-dialog-provider>
    </n-message-provider>
  </n-config-provider>
</template>

<script setup lang="ts">
import { ref, computed, h, onMounted } from "vue";
import { useRouter, useRoute } from "vue-router";
import { NIcon } from "naive-ui";
import {
  HomeOutline,
  SettingsOutline,
  GlobeOutline,
  FolderOutline,
  PersonOutline,
  LogOutOutline,
  ConstructOutline,
} from "@vicons/ionicons5";
import type { User } from "./api";

const router = useRouter();
const route = useRoute();

const theme = ref(null);
const currentUser = ref<User | null>(null);

const activeKey = computed(() => route.name as string);

const menuOptions = [
  {
    label: "仪表盘",
    key: "dashboard",
    icon: () => h(NIcon, null, { default: () => h(HomeOutline) }),
  },
  {
    label: "域名管理",
    key: "domain",
    icon: () => h(NIcon, null, { default: () => h(GlobeOutline) }),
  },
  {
    label: "文件管理",
    key: "files",
    icon: () => h(NIcon, null, { default: () => h(FolderOutline) }),
  },
  {
    label: "站点配置",
    key: "config",
    icon: () => h(NIcon, null, { default: () => h(ConstructOutline) }),
  },
  {
    label: "设置",
    key: "settings",
    icon: () => h(NIcon, null, { default: () => h(SettingsOutline) }),
  },
];

const handleMenuSelect = (key: string) => {
  router.push({ name: key });
};

const handleLogout = () => {
  localStorage.removeItem("token");
  localStorage.removeItem("username");
  localStorage.removeItem("user");
  router.push("/login");
};

onMounted(() => {
  const userStr = localStorage.getItem("user");
  if (userStr) {
    currentUser.value = JSON.parse(userStr);
  }
});
</script>
<style scoped>
.main-layout {
  background: linear-gradient(135deg, #f5f7fa 0%, #c3cfe2 100%);
}

.header {
  height: 80px;
  background: rgba(255, 255, 255, 0.95);
  backdrop-filter: blur(10px);
  box-shadow: 0 2px 12px rgba(0, 0, 0, 0.1);
}

.header-content {
  display: flex;
  align-items: center;
  justify-content: space-between;
  height: 100%;
  padding: 0 32px;
}

.logo-section {
  display: flex;
  align-items: center;
  gap: 16px;
}

.logo-icon {
  background: linear-gradient(135deg, #18a058, #36ad6a);
  border-radius: 12px;
  padding: 8px;
  color: white;
}

.logo-text h2 {
  margin: 0;
  font-size: 24px;
  font-weight: 700;
  background: linear-gradient(135deg, #18a058, #36ad6a);
  -webkit-background-clip: text;
  -webkit-text-fill-color: transparent;
  background-clip: text;
}

.subtitle {
  font-size: 12px;
  color: #666;
  font-weight: 400;
}

.user-section {
  display: flex;
  align-items: center;
}

.logout-btn {
  color: #666;
  transition: all 0.3s ease;
}

.logout-btn:hover {
  color: #18a058;
  background: rgba(24, 160, 88, 0.1);
}

.sidebar {
  background: rgba(255, 255, 255, 0.95);
  backdrop-filter: blur(10px);
  box-shadow: 2px 0 12px rgba(0, 0, 0, 0.1);
}

.sidebar-content {
  padding: 24px 0;
  height: 100%;
}

.brand-section {
  text-align: center;
  margin-bottom: 32px;
  padding: 0 16px;
}

.brand-logo {
  width: 200px;
  height: 60px;
  object-fit: contain;
  border-radius: 8px;
  box-shadow: 0 4px 12px rgba(0, 0, 0, 0.1);
}

.sidebar-menu {
  padding: 0 16px;
}

.content-area {
  background: transparent;
}

.content-wrapper {
  padding: 32px;
  min-height: 100%;
  background: rgba(255, 255, 255, 0.7);
  backdrop-filter: blur(10px);
  border-radius: 16px 0 0 0;
  box-shadow: 0 4px 20px rgba(0, 0, 0, 0.1);
}

/* 全局样式覆盖 */
:deep(.n-menu-item) {
  border-radius: 8px;
  margin: 4px 0;
}

:deep(.n-menu-item--selected) {
  background: linear-gradient(135deg, #18a058, #36ad6a);
  color: white;
}

:deep(.n-menu-item--selected .n-menu-item-content-header) {
  color: white;
}

:deep(.n-menu-item:hover) {
  background: rgba(24, 160, 88, 0.1);
}

:deep(.n-card) {
  border-radius: 12px;
  box-shadow: 0 4px 20px rgba(0, 0, 0, 0.1);
  backdrop-filter: blur(10px);
  background: rgba(255, 255, 255, 0.9);
}

:deep(.n-card-header) {
  font-weight: 600;
  color: #333;
}

:deep(.n-button--primary-type) {
  background: linear-gradient(135deg, #18a058, #36ad6a);
  border: none;
}

:deep(.n-button--primary-type:hover) {
  background: linear-gradient(135deg, #36ad6a, #18a058);
}
</style>
