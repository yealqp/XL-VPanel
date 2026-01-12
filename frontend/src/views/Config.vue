<template>
  <div class="config">
    <n-card class="config-card">
      <template #header>
        <div class="header-section">
          <div class="title-section">
            <n-icon size="24" color="#18a058">
              <SettingsOutline />
            </n-icon>
            <h2>站点配置</h2>
          </div>
        </div>
      </template>

      <n-tabs type="line" animated>
        <!-- 运行目录配置 -->
        <n-tab-pane name="runpath" tab="运行目录">
          <n-card class="section-card">
            <template #header>
              <n-icon size="20" color="#2080f0">
                <FolderOutline />
              </n-icon>
              <span style="margin-left: 8px">运行目录设置</span>
            </template>

            <n-form
              ref="runPathFormRef"
              :model="runPathForm"
              :rules="runPathRules"
            >
              <n-form-item label="当前运行目录">
                <n-text code>{{
                  currentRunPath?.runPath?.runPath || "加载中..."
                }}</n-text>
                <n-tag type="success">
                  <n-button
                    size="small"
                    text
                    type="default"
                    @click="loadCurrentRunPath"
                    :loading="runPathLoading"
                    style="margin-left: 8px"
                  >
                    刷新
                  </n-button>
                </n-tag>
              </n-form-item>

              <n-form-item
                label="可用目录"
                v-if="currentRunPath?.runPath?.dirs"
              >
                <n-space>
                  <n-tag
                    v-for="dir in currentRunPath.runPath.dirs"
                    :key="dir"
                    :type="
                      dir === currentRunPath.runPath.runPath
                        ? 'success'
                        : 'default'
                    "
                    style="cursor: pointer"
                    @click="runPathForm.runPath = dir"
                  >
                    {{ dir }}
                  </n-tag>
                </n-space>
              </n-form-item>

              <n-form-item label="运行目录" path="runPath">
                <n-input
                  v-model:value="runPathForm.runPath"
                  placeholder="请输入运行目录路径，如：/public"
                  :loading="runPathLoading"
                />
              </n-form-item>
              <n-form-item>
                <n-button
                  type="primary"
                  @click="handleSetRunPath"
                  :loading="runPathLoading"
                >
                  设置运行目录
                </n-button>
              </n-form-item>
            </n-form>

            <n-alert type="info" style="margin-top: 16px">
              <template #icon>
                <n-icon><InformationCircleOutline /></n-icon>
              </template>
              运行目录是网站的根目录，通常设置为 / 或
              /public。修改后将影响网站的访问路径。
            </n-alert>
          </n-card>
        </n-tab-pane>

        <!-- 默认文档配置 -->
        <n-tab-pane name="index" tab="默认文档">
          <n-card class="section-card">
            <template #header>
              <n-icon size="20" color="#f0a020">
                <DocumentTextOutline />
              </n-icon>
              <span style="margin-left: 8px">默认文档设置</span>
            </template>

            <n-form ref="indexFormRef" :model="indexForm" :rules="indexRules">
              <n-form-item label="当前默认文档">
                <n-text code>{{ currentIndex || "加载中..." }}</n-text>
                <n-tag type="success">
                  <n-button
                    size="small"
                    text
                    type="default"
                    @click="loadCurrentIndex"
                    :loading="indexLoading"
                    style="margin-left: 8px"
                  >
                    刷新
                  </n-button>
                </n-tag>
              </n-form-item>

              <n-form-item label="新的默认文档" path="index">
                <n-input
                  v-model:value="indexForm.index"
                  placeholder="请输入默认文档，多个用逗号分隔，如：index.html,index.php"
                  :loading="indexLoading"
                />
              </n-form-item>

              <n-form-item>
                <n-button
                  type="primary"
                  @click="handleSetIndex"
                  :loading="indexLoading"
                >
                  设置默认文档
                </n-button>
              </n-form-item>
            </n-form>

            <n-alert type="info" style="margin-top: 16px">
              <template #icon>
                <n-icon><InformationCircleOutline /></n-icon>
              </template>
              默认文档是当访问目录时自动加载的文件。常见的默认文档有：index.html,
              index.php, default.html 等。
            </n-alert>
          </n-card>
        </n-tab-pane>

        <!-- SSL证书配置 -->
        <n-tab-pane name="ssl" tab="SSL证书">
          <n-card class="section-card">
            <template #header>
              <n-icon size="20" color="#18a058">
                <ShieldCheckmarkOutline />
              </n-icon>
              <span style="margin-left: 8px">SSL证书管理</span>
            </template>

            <!-- 当前证书信息 -->
            <div v-if="currentSSL" class="ssl-info">
              <h3>当前证书信息</h3>
              <n-descriptions :column="2" label-placement="left">
                <n-descriptions-item label="证书状态">
                  <n-tag :type="currentSSL.status ? 'success' : 'error'">
                    {{ currentSSL.status ? "已配置" : "未配置" }}
                  </n-tag>
                </n-descriptions-item>
                <n-descriptions-item label="证书类型">
                  {{ getSSLTypeName(currentSSL.type) }}
                </n-descriptions-item>
                <n-descriptions-item label="强制HTTPS">
                  <n-tag :type="currentSSL.httpTohttps ? 'success' : 'default'">
                    {{ currentSSL.httpTohttps ? "已开启" : "未开启" }}
                  </n-tag>
                </n-descriptions-item>
                <n-descriptions-item label="颁发者" v-if="currentSSL.cert_data">
                  {{ currentSSL.cert_data.issuer_O }}
                </n-descriptions-item>
                <n-descriptions-item
                  label="到期时间"
                  v-if="currentSSL.cert_data"
                >
                  {{ currentSSL.cert_data.notAfter }}
                </n-descriptions-item>
                <n-descriptions-item
                  label="域名"
                  v-if="
                    currentSSL.cert_data &&
                    currentSSL.cert_data.dns &&
                    currentSSL.cert_data.dns.length > 0
                  "
                >
                  <n-tag
                    v-for="domain in currentSSL.cert_data.dns"
                    :key="domain"
                    style="margin-right: 4px"
                  >
                    {{ domain }}
                  </n-tag>
                </n-descriptions-item>
              </n-descriptions>
              
              <!-- 强制HTTPS控制 -->
              <div class="https-redirect-control" style="margin-top: 16px;">
                <n-space>
                  <n-button
                    size="small"
                    @click="loadCurrentSSL"
                    :loading="sslLoading"
                  >
                    刷新证书信息
                  </n-button>
                  <n-button
                    v-if="!currentSSL.httpTohttps"
                    type="success"
                    size="small"
                    @click="handleEnableHttpsRedirect"
                    :loading="httpsRedirectLoading"
                    :disabled="!currentSSL.status"
                  >
                    开启强制HTTPS
                  </n-button>
                  <n-button
                    v-else
                    type="warning"
                    size="small"
                    @click="handleDisableHttpsRedirect"
                    :loading="httpsRedirectLoading"
                  >
                    关闭强制HTTPS
                  </n-button>
                </n-space>
              </div>
            </div>

            <n-divider />

            <!-- 更新证书 -->
            <div class="ssl-verify">
              <h3>更新证书</h3>
              <n-form ref="verifyFormRef" :model="verifyForm">
                <n-form-item label="私钥 (Private Key)">
                  <n-input
                    v-model:value="verifyForm.key"
                    type="textarea"
                    placeholder="请粘贴私钥内容"
                    :rows="6"
                  />
                </n-form-item>

                <n-form-item label="证书 (Certificate)">
                  <n-input
                    v-model:value="verifyForm.cert"
                    type="textarea"
                    placeholder="请粘贴证书内容"
                    :rows="6"
                  />
                </n-form-item>

                <n-form-item>
                  <n-space>
                    <n-button
                      type="info"
                      @click="handleVerifyCertificate"
                      :loading="verifyLoading"
                    >
                      验证证书
                    </n-button>
                    <n-button
                      type="primary"
                      @click="handleSetSSL"
                      :loading="sslLoading"
                      :disabled="!verifyForm.key || !verifyForm.cert"
                    >
                      安装证书
                    </n-button>
                  </n-space>
                </n-form-item>
              </n-form>
            </div>

            <n-alert type="warning" style="margin-top: 16px">
              <template #icon>
                <n-icon><WarningOutline /></n-icon>
              </template>
              请确保证书和私钥匹配，安装错误的证书可能导致网站无法访问。建议先验证证书再进行安装。
            </n-alert>
          </n-card>
        </n-tab-pane>
      </n-tabs>
    </n-card>
  </div>
</template>

<script setup lang="ts">
import { ref, onMounted } from "vue";
import {
  NCard,
  NTabs,
  NTabPane,
  NForm,
  NFormItem,
  NInput,
  NButton,
  NIcon,
  NAlert,
  NDescriptions,
  NDescriptionsItem,
  NTag,
  NText,
  NSpace,
  NDivider,
  useMessage,
} from "naive-ui";
import {
  SettingsOutline,
  FolderOutline,
  DocumentTextOutline,
  ShieldCheckmarkOutline,
  InformationCircleOutline,
  WarningOutline,
} from "@vicons/ionicons5";
import { api } from "../api";
import type { GetSSLResponse, GetRunPathResponse } from "../api";

const message = useMessage();

// 运行目录相关
const runPathLoading = ref(false);
const currentRunPath = ref<GetRunPathResponse | null>(null);
const runPathForm = ref({
  runPath: "/",
});
const runPathRules = {
  runPath: [{ required: true, message: "请输入运行目录", trigger: "blur" }],
};

// 默认文档相关
const indexLoading = ref(false);
const currentIndex = ref("");
const indexForm = ref({
  index: "",
});
const indexRules = {
  index: [{ required: true, message: "请输入默认文档", trigger: "blur" }],
};

// SSL证书相关
const sslLoading = ref(false);
const verifyLoading = ref(false);
const httpsRedirectLoading = ref(false);
const currentSSL = ref<GetSSLResponse | null>(null);
const verifyForm = ref({
  key: "",
  cert: "",
});

// 加载当前运行目录
const loadCurrentRunPath = async () => {
  runPathLoading.value = true;
  try {
    const response = await api.getRunPath();
    currentRunPath.value = response;
    runPathForm.value.runPath = response.runPath.runPath;
  } catch (error: any) {
    message.error("获取运行目录失败: " + error.message);
  } finally {
    runPathLoading.value = false;
  }
};

// 设置运行目录
const handleSetRunPath = async () => {
  runPathLoading.value = true;
  try {
    await api.setRunPath({ run_path: runPathForm.value.runPath });
    message.success("运行目录设置成功");
    await loadCurrentRunPath();
  } catch (error: any) {
    message.error("设置运行目录失败: " + error.message);
  } finally {
    runPathLoading.value = false;
  }
};

// 加载当前默认文档
const loadCurrentIndex = async () => {
  indexLoading.value = true;
  try {
    const response = await api.getIndex();
    currentIndex.value = response.index;
    indexForm.value.index = response.index;
  } catch (error: any) {
    message.error("获取默认文档失败: " + error.message);
  } finally {
    indexLoading.value = false;
  }
};

// 设置默认文档
const handleSetIndex = async () => {
  indexLoading.value = true;
  try {
    await api.setIndex({ index: indexForm.value.index });
    message.success("默认文档设置成功");
    await loadCurrentIndex();
  } catch (error: any) {
    message.error("设置默认文档失败: " + error.message);
  } finally {
    indexLoading.value = false;
  }
};

// 加载当前SSL证书信息
const loadCurrentSSL = async () => {
  sslLoading.value = true;
  try {
    const response = await api.getSSL();
    currentSSL.value = response;
  } catch (error: any) {
    message.error("获取SSL证书信息失败: " + error.message);
  } finally {
    sslLoading.value = false;
  }
};

// 验证SSL证书
const handleVerifyCertificate = async () => {
  if (!verifyForm.value.key || !verifyForm.value.cert) {
    message.warning("请输入私钥和证书内容");
    return;
  }

  verifyLoading.value = true;
  try {
    const response = await api.verifyCertificate({
      key: verifyForm.value.key,
      cert: verifyForm.value.cert,
    });

    if (response.status) {
      message.success("证书验证成功: " + response.msg);
    } else {
      message.error("证书验证失败: " + response.msg);
    }
  } catch (error: any) {
    message.error("证书验证失败: " + error.message);
  } finally {
    verifyLoading.value = false;
  }
};

// 安装SSL证书
const handleSetSSL = async () => {
  if (!verifyForm.value.key || !verifyForm.value.cert) {
    message.warning("请输入私钥和证书内容");
    return;
  }

  sslLoading.value = true;
  try {
    await api.setSSL({
      type: -1, // 自定义证书
      key: verifyForm.value.key,
      csr: verifyForm.value.cert,
    });
    message.success("SSL证书安装成功");
    await loadCurrentSSL();
  } catch (error: any) {
    message.error("SSL证书安装失败: " + error.message);
  } finally {
    sslLoading.value = false;
  }
};

// 获取SSL证书类型名称
const getSSLTypeName = (type: number) => {
  switch (type) {
    case -1:
      return "自定义证书";
    case 0:
      return "Let's Encrypt";
    case 1:
      return "其他证书";
    default:
      return "未知类型";
  }
};

// 开启强制HTTPS
const handleEnableHttpsRedirect = async () => {
  httpsRedirectLoading.value = true;
  try {
    await api.enableHttpsRedirect();
    message.success("强制HTTPS已开启");
    await loadCurrentSSL();
  } catch (error: any) {
    message.error("开启强制HTTPS失败: " + error.message);
  } finally {
    httpsRedirectLoading.value = false;
  }
};

// 关闭强制HTTPS
const handleDisableHttpsRedirect = async () => {
  httpsRedirectLoading.value = true;
  try {
    await api.disableHttpsRedirect();
    message.success("强制HTTPS已关闭");
    await loadCurrentSSL();
  } catch (error: any) {
    message.error("关闭强制HTTPS失败: " + error.message);
  } finally {
    httpsRedirectLoading.value = false;
  }
};

onMounted(() => {
  loadCurrentRunPath();
  loadCurrentIndex();
  loadCurrentSSL();
});
</script>

<style scoped>
.config {
  max-width: 1200px;
  margin: 0 auto;
}

.config-card {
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

.section-card {
  background: rgba(248, 250, 252, 0.8);
  border-radius: 12px;
  margin-bottom: 16px;
  border: 1px solid rgba(226, 232, 240, 0.8);
}

.ssl-info {
  margin-bottom: 24px;
}

.ssl-info h3 {
  margin: 0 0 16px 0;
  font-size: 16px;
  font-weight: 600;
  color: #334155;
}

.ssl-verify h3 {
  margin: 0 0 16px 0;
  font-size: 16px;
  font-weight: 600;
  color: #334155;
}

/* 响应式设计 */
@media (max-width: 768px) {
  .config {
    padding: 0 16px;
  }

  .header-section {
    flex-direction: column;
    gap: 16px;
    align-items: flex-start;
  }
}

/* 覆盖全局按钮样式 */
:deep(.n-button--default-type.n-button--text-type) {
  background: transparent !important;
  border: none !important;
  color: #64748b !important;
}

:deep(.n-button--default-type.n-button--text-type:hover) {
  background: rgba(24, 160, 88, 0.1) !important;
  color: #18a058 !important;
}

:deep(.n-button--default-type.n-button--text-type .n-icon) {
  color: inherit !important;
}
</style>
