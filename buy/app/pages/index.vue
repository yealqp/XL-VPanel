<template>
  <div class="container">
    <h1 class="title">虚拟主机套餐</h1>
    <p class="subtitle">选择适合您的套餐，快速开通虚拟主机</p>

    <div class="products">
      <div
        v-for="product in products"
        :key="product.id"
        class="product-card"
        :class="{ featured: product.featured }"
      >
        <h2 class="product-name">{{ product.name }}</h2>
        <div class="price">
          <span class="currency">¥</span>
          <span class="amount">{{ product.price }}</span>
          <span class="period">/一次性</span>
        </div>
        <ul class="features">
          <li>
            <Icon name="mdi:check-circle" class="icon" />
            香港鸡,无SLA保证,自研XLBT面板
          </li>
          <li>
            <Icon name="mdi:check-circle" class="icon" />
            线路:联通4837移动CMI电信CN2GIA+CTG
          </li>
          <li>
            <Icon name="mdi:check-circle" class="icon" />
            带宽峰值20Mbps 不限流量
          </li>
          <li>
            <Icon name="mdi:check-circle" class="icon" />
            网站空间: {{ formatSpace(product.web_space_limit) }}
          </li>
          <li>
            <Icon name="mdi:check-circle" class="icon" />
            数据库空间: {{ formatSpace(product.db_space_limit) }}
          </li>
          <li>
            <Icon name="mdi:check-circle" class="icon" />
            可绑定域名:
            {{
              product.domain_limit === 0 ? "不限" : product.domain_limit + "个"
            }}
          </li>
        </ul>
        <button class="buy-btn" @click="confirmPurchase(product)">
          立即购买
        </button>
      </div>
    </div>

    <!-- 购买弹窗 -->
    <div v-if="showModal" class="modal-overlay" @click.self="closeModal">
      <div class="modal">
        <button class="close-btn" @click="closeModal">×</button>

        <!-- 确认购买页面 -->
        <div v-if="step === 'confirm'" class="modal-content">
          <h3>确认购买 {{ selectedProduct?.name }}</h3>
          <p class="modal-price">价格: ¥{{ selectedProduct?.price }}</p>
          <div class="product-details">
            <p>
              网站空间: {{ formatSpace(selectedProduct?.web_space_limit || 0) }}
            </p>
            <p>
              数据库空间:
              {{ formatSpace(selectedProduct?.db_space_limit || 0) }}
            </p>
            <p>
              可绑定域名:
              {{
                selectedProduct?.domain_limit === 0
                  ? "不限"
                  : selectedProduct?.domain_limit + "个"
              }}
            </p>
          </div>
          <div class="confirm-actions">
            <button class="cancel-btn" @click="closeModal">取消</button>
            <button
              class="confirm-btn"
              @click="createPayment"
              :disabled="createPaymentLoading"
            >
              <span v-if="createPaymentLoading" class="loading-spinner"></span>
              {{ createPaymentLoading ? "创建中..." : "确认购买" }}
            </button>
          </div>
        </div>

        <!-- 支付页面 -->
        <div v-else-if="step === 'payment'" class="modal-content">
          <h3>支付 {{ selectedProduct?.name }}</h3>
          <p class="modal-price">价格: ¥{{ selectedProduct?.price }}</p>
          <div class="payment-info">
            <div class="info-item">
              <label>订单号:</label>
              <div class="value">{{ currentOrderNo }}</div>
            </div>
            <div class="qr-code" v-if="qrCodeData">
              <img :src="qrCodeData" alt="支付二维码" />
              <p>请使用支付宝扫码支付</p>
            </div>
          </div>
          <div class="payment-actions">
            <button
              class="verify-btn"
              @click="verifyPayment"
              :disabled="verifyLoading || createHostLoading"
            >
              <span
                v-if="verifyLoading || createHostLoading"
                class="loading-spinner"
              ></span>
              {{
                verifyLoading
                  ? "验证中..."
                  : createHostLoading
                    ? "开通中..."
                    : "我已支付"
              }}
            </button>
          </div>
          <p v-if="paymentError" class="error">{{ paymentError }}</p>
        </div>

        <!-- 显示结果 -->
        <div v-else-if="step === 'result'" class="modal-content result">
          <div class="success-icon">
            <Icon name="mdi:check-circle" />
          </div>
          <h3>开通成功！</h3>
          <div class="credentials">
            <div class="credential-item">
              <label>用户名</label>
              <div class="value">{{ credentials.username }}</div>
            </div>
            <div class="credential-item">
              <label>密码</label>
              <div class="value">{{ credentials.password }}</div>
            </div>
          </div>
          <div class="warning">
            <Icon name="mdi:alert" class="warning-icon" />
            <span>请妥善保存以上信息，密码只显示一次！</span>
          </div>
          <div class="login-info">
            <p>登录地址:</p>
            <a :href="loginUrl" target="_blank">{{ loginUrl }}</a>
          </div>
          <button class="submit-btn" @click="closeModal">我已保存，关闭</button>
        </div>
      </div>
    </div>
  </div>
</template>

<script setup lang="ts">
interface Product {
  id: number;
  name: string;
  price: number;
  web_space_limit: number;
  db_space_limit: number;
  domain_limit: number;
  featured?: boolean;
}

const config = useRuntimeConfig();
const loginUrl = config.public.loginUrl;

// 产品配置
const products = ref<Product[]>([
  {
    id: 1,
    name: "小鸡鸡",
    price: 1,
    web_space_limit: 512,
    db_space_limit: 256,
    domain_limit: 1,
  },
  {
    id: 2,
    name: "小鸡",
    price: 3,
    web_space_limit: 1024,
    db_space_limit: 512,
    domain_limit: 2,
  },
  {
    id: 3,
    name: "中鸡",
    price: 7.5,
    web_space_limit: 2048,
    db_space_limit: 1024,
    domain_limit: 3,
  },
  {
    id: 4,
    name: "大鸡",
    price: 10,
    web_space_limit: 4096,
    db_space_limit: 2048,
    domain_limit: 5,
  },
  {
    id: 5,
    name: "大鸡鸡",
    price: 14,
    web_space_limit: 8192,
    db_space_limit: 4096,
    domain_limit: 10,
  },
]);

const showModal = ref(false);
const step = ref<"confirm" | "payment" | "input" | "result">("confirm");
const selectedProduct = ref<Product | null>(null);
const orderNo = ref("");
const currentOrderNo = ref("");
const loading = ref(false);
const verifyLoading = ref(false);
const createPaymentLoading = ref(false);
const createHostLoading = ref(false);
const errorMsg = ref("");
const paymentError = ref("");
const credentials = ref({ username: "", password: "" });
const paymentUrl = ref("");
const invoiceId = ref("");
const qrCodeData = ref("");

function formatSpace(mb: number): string {
  if (mb >= 1024) {
    return (mb / 1024).toFixed(0) + "GB";
  }
  return mb + "MB";
}

function confirmPurchase(product: Product) {
  selectedProduct.value = product;
  showModal.value = true;
  step.value = "confirm";
  resetForm();
}

function openPurchase(product: Product) {
  selectedProduct.value = product;
  showModal.value = true;
  step.value = "input";
  resetForm();
}

function resetForm() {
  orderNo.value = "";
  currentOrderNo.value = "";
  errorMsg.value = "";
  paymentError.value = "";
  createPaymentLoading.value = false;
  createHostLoading.value = false;
  verifyLoading.value = false;
  credentials.value = { username: "", password: "" };
  paymentUrl.value = "";
  invoiceId.value = "";
  qrCodeData.value = "";
}

function closeModal() {
  showModal.value = false;
  selectedProduct.value = null;
  step.value = "confirm";
  resetForm();
}

async function createPayment() {
  if (!selectedProduct.value) return;

  createPaymentLoading.value = true;
  paymentError.value = "";

  try {
    // 生成唯一的invoiceId
    const timestamp = Date.now();
    const randomStr = Math.random().toString(36).substring(2, 8);
    invoiceId.value = `VH${timestamp}${randomStr}`;

    // 调用支付API - 注意字段名和格式
    const response = await $fetch<{
      QrCode: string;
      payOrderNo: string;
      from: string;
    }>("https://payb.yealqp.cn/api/pay?from=VHS", {
      method: "POST",
      headers: {
        Authorization: `Bearer ${config.public.paymentToken}`,
        "Content-Type": "application/json",
      },
      body: {
        amount: selectedProduct.value.price.toFixed(2), // 确保是字符串格式，保留两位小数
        invoice_id: invoiceId.value,
      },
    });

    currentOrderNo.value = response.payOrderNo;
    qrCodeData.value = response.QrCode;
    step.value = "payment";
    paymentError.value = "";
  } catch (error: any) {
    paymentError.value = error.data?.message || "创建支付订单失败，请重试";
  } finally {
    createPaymentLoading.value = false;
  }
}

async function verifyPayment() {
  if (!currentOrderNo.value) return;

  verifyLoading.value = true;
  paymentError.value = "";

  try {
    // 验证支付状态 - 注意字段名
    const response = await $fetch<{
      payOrderNo: string;
      ispayed: boolean; // 注意是全小写的 ispayed
      actualPayAmount: number;
      from: string;
    }>("https://payb.yealqp.cn/api/verify?from=VHS", {
      method: "POST",
      headers: {
        Authorization: `Bearer ${config.public.paymentToken}`,
        "Content-Type": "application/json",
      },
      body: {
        payOrderNo: currentOrderNo.value, // 注意字段名
      },
    });

    if (response.ispayed) {
      // 注意是全小写的 ispayed
      // 支付成功，创建虚拟主机
      await createVirtualHost();
    } else {
      paymentError.value = "支付未完成，请完成支付后再试";
    }
  } catch (error: any) {
    paymentError.value = error.data?.message || "验证支付状态失败，请重试";
  } finally {
    verifyLoading.value = false;
  }
}

async function createVirtualHost() {
  if (!selectedProduct.value) return;

  createHostLoading.value = true;

  try {
    // 创建虚拟主机
    const result = await $fetch<{ username: string; password: string }>(
      "/api/create-host",
      {
        method: "POST",
        body: {
          orderNo: currentOrderNo.value,
          invoiceId: invoiceId.value,
          web_space_limit: selectedProduct.value.web_space_limit,
          db_space_limit: selectedProduct.value.db_space_limit,
          domain_limit: selectedProduct.value.domain_limit,
        },
      }
    );

    credentials.value = {
      username: result.username,
      password: result.password,
    };

    // 自动复制账号密码到剪贴板
    const credentialsText = `用户名: ${result.username}\n密码: ${result.password}`;
    try {
      await navigator.clipboard.writeText(credentialsText);
      // 显示复制成功提示
      showCopySuccess();
    } catch (clipboardError) {
      console.warn("复制到剪贴板失败:", clipboardError);
    }

    step.value = "result";
  } catch (error: any) {
    paymentError.value = error.data?.message || "创建虚拟主机失败，请联系客服";
  } finally {
    createHostLoading.value = false;
  }
}

// 显示复制成功提示
function showCopySuccess() {
  // 创建临时提示元素
  const toast = document.createElement("div");
  toast.textContent = "账号密码已复制到剪贴板！";
  toast.style.cssText = `
    position: fixed;
    top: 20px;
    right: 20px;
    background: #52c41a;
    color: white;
    padding: 12px 20px;
    border-radius: 8px;
    box-shadow: 0 4px 12px rgba(0,0,0,0.15);
    z-index: 10000;
    font-size: 14px;
    animation: slideIn 0.3s ease-out;
  `;

  // 添加动画样式
  const style = document.createElement("style");
  style.textContent = `
    @keyframes slideIn {
      from { transform: translateX(100%); opacity: 0; }
      to { transform: translateX(0); opacity: 1; }
    }
    @keyframes slideOut {
      from { transform: translateX(0); opacity: 1; }
      to { transform: translateX(100%); opacity: 0; }
    }
  `;
  document.head.appendChild(style);
  document.body.appendChild(toast);

  // 3秒后移除提示
  setTimeout(() => {
    toast.style.animation = "slideOut 0.3s ease-in";
    setTimeout(() => {
      document.body.removeChild(toast);
      document.head.removeChild(style);
    }, 300);
  }, 3000);
}

function copyUrl() {
  navigator.clipboard.writeText(paymentUrl.value).then(() => {
    alert("支付链接已复制到剪贴板");
  });
}

function openPayment() {
  window.open(paymentUrl.value, "_blank");
}
</script>

<style scoped>
.container {
  max-width: 1200px;
  margin: 0 auto;
  padding: 40px 20px;
}

.title {
  text-align: center;
  color: #fff;
  font-size: 2.5rem;
  margin-bottom: 10px;
}

.subtitle {
  text-align: center;
  color: rgba(255, 255, 255, 0.8);
  margin-bottom: 40px;
}

.products {
  display: grid;
  grid-template-columns: repeat(auto-fit, minmax(280px, 1fr));
  gap: 24px;
}

.product-card {
  background: #fff;
  border-radius: 16px;
  padding: 32px 24px;
  position: relative;
  transition:
    transform 0.3s,
    box-shadow 0.3s;
}

.product-card:hover {
  transform: translateY(-8px);
  box-shadow: 0 20px 40px rgba(0, 0, 0, 0.2);
}

.product-card.featured {
  border: 2px solid #667eea;
  transform: scale(1.05);
}

.product-card.featured:hover {
  transform: scale(1.05) translateY(-8px);
}

.badge {
  position: absolute;
  top: -12px;
  right: 20px;
  background: linear-gradient(135deg, #5ed5f9 0%, #32a1dc 100%);
  color: #fff;
  padding: 4px 16px;
  border-radius: 20px;
  font-size: 0.85rem;
}

.product-name {
  font-size: 1.5rem;
  color: #333;
  margin-bottom: 16px;
}

.price {
  margin-bottom: 24px;
}

.currency {
  font-size: 1.2rem;
  color: #667eea;
  vertical-align: top;
}

.amount {
  font-size: 3rem;
  font-weight: bold;
  color: #667eea;
}

.period {
  color: #999;
  font-size: 0.9rem;
}

.features {
  list-style: none;
  margin-bottom: 24px;
}

.features li {
  display: flex;
  align-items: center;
  gap: 8px;
  padding: 8px 0;
  color: #666;
  border-bottom: 1px solid #f0f0f0;
}

.features li:last-child {
  border-bottom: none;
}

.icon {
  color: #52c41a;
  font-size: 1.2rem;
}

.buy-btn,
.pay-btn {
  width: 100%;
  padding: 14px;
  border: none;
  border-radius: 8px;
  font-size: 1rem;
  cursor: pointer;
  transition: opacity 0.3s;
  margin-bottom: 8px;
}

.buy-btn {
  background: linear-gradient(135deg, #5ed5f9 0%, #209ddf 100%);
  color: #fff;
}

.pay-btn {
  background: linear-gradient(135deg, #52c41a 0%, #389e0d 100%);
  color: #fff;
}

.buy-btn:hover,
.pay-btn:hover {
  opacity: 0.9;
}

/* Modal */
.modal-overlay {
  position: fixed;
  top: 0;
  left: 0;
  right: 0;
  bottom: 0;
  background: rgba(0, 0, 0, 0.5);
  display: flex;
  align-items: center;
  justify-content: center;
  z-index: 1000;
}

.modal {
  background: #fff;
  border-radius: 16px;
  padding: 32px;
  width: 90%;
  max-width: 420px;
  position: relative;
}

.close-btn {
  position: absolute;
  top: 16px;
  right: 16px;
  background: none;
  border: none;
  font-size: 1.5rem;
  color: #999;
  cursor: pointer;
}

.modal-content h3 {
  font-size: 1.5rem;
  color: #333;
  margin-bottom: 8px;
}

.modal-price {
  color: #667eea;
  font-size: 1.1rem;
  margin-bottom: 24px;
}

.form-group {
  margin-bottom: 16px;
}

.form-group label {
  display: block;
  color: #666;
  margin-bottom: 8px;
}

.form-group input {
  width: 100%;
  padding: 12px;
  border: 1px solid #ddd;
  border-radius: 8px;
  font-size: 1rem;
}

.form-group input:focus {
  outline: none;
  border-color: #667eea;
}

.error {
  color: #ff4d4f;
  font-size: 0.9rem;
  margin-bottom: 16px;
}

.submit-btn {
  width: 100%;
  padding: 14px;
  background: linear-gradient(135deg, #5ed5f9 0%, #1d7caf 100%);
  color: #fff;
  border: none;
  border-radius: 8px;
  font-size: 1rem;
  cursor: pointer;
}

.submit-btn:disabled {
  opacity: 0.6;
  cursor: not-allowed;
}

/* Result */
.result {
  text-align: center;
}

.success-icon {
  font-size: 4rem;
  color: #52c41a;
  margin-bottom: 16px;
}

.credentials {
  background: #f5f5f5;
  border-radius: 8px;
  padding: 16px;
  margin: 24px 0;
}

.credential-item {
  display: flex;
  justify-content: space-between;
  padding: 8px 0;
}

.credential-item label {
  color: #666;
}

.credential-item .value {
  font-family: monospace;
  font-weight: bold;
  color: #333;
}

.warning {
  display: flex;
  align-items: center;
  justify-content: center;
  gap: 8px;
  background: #fff7e6;
  border: 1px solid #ffd591;
  border-radius: 8px;
  padding: 12px;
  margin-bottom: 16px;
  color: #d46b08;
}

.warning-icon {
  font-size: 1.2rem;
}

.login-info {
  margin-bottom: 24px;
}

.login-info p {
  color: #666;
  margin-bottom: 4px;
}

.login-info a {
  color: #667eea;
  text-decoration: none;
}

.login-info a:hover {
  text-decoration: underline;
}
/* Loading Spinner */
.loading-spinner {
  display: inline-block;
  width: 16px;
  height: 16px;
  border: 2px solid rgba(255, 255, 255, 0.3);
  border-radius: 50%;
  border-top-color: #fff;
  animation: spin 1s ease-in-out infinite;
  margin-right: 8px;
}

@keyframes spin {
  to { transform: rotate(360deg); }
}

/* Button Enhancements */
.buy-btn, .pay-btn, .cancel-btn, .confirm-btn, .verify-btn, .submit-btn {
  position: relative;
  overflow: hidden;
  transition: all 0.3s ease;
  font-weight: 500;
  letter-spacing: 0.5px;
  box-shadow: 0 2px 8px rgba(0, 0, 0, 0.1);
}

.buy-btn:hover, .pay-btn:hover, .confirm-btn:hover, .verify-btn:hover, .submit-btn:hover {
  transform: translateY(-2px);
  box-shadow: 0 4px 16px rgba(0, 0, 0, 0.2);
}

.buy-btn:active, .pay-btn:active, .confirm-btn:active, .verify-btn:active, .submit-btn:active {
  transform: translateY(0);
  box-shadow: 0 2px 8px rgba(0, 0, 0, 0.1);
}

.buy-btn:disabled, .pay-btn:disabled, .confirm-btn:disabled, .verify-btn:disabled, .submit-btn:disabled {
  opacity: 0.7;
  cursor: not-allowed;
  transform: none;
  box-shadow: 0 2px 8px rgba(0, 0, 0, 0.1);
}

/* Button Ripple Effect */
.buy-btn::before, .pay-btn::before, .confirm-btn::before, .verify-btn::before, .submit-btn::before {
  content: '';
  position: absolute;
  top: 50%;
  left: 50%;
  width: 0;
  height: 0;
  border-radius: 50%;
  background: rgba(255, 255, 255, 0.3);
  transform: translate(-50%, -50%);
  transition: width 0.6s, height 0.6s;
}

.buy-btn:active::before, .pay-btn:active::before, .confirm-btn:active::before, .verify-btn:active::before, .submit-btn:active::before {
  width: 300px;
  height: 300px;
}

/* Enhanced Gradients */
.buy-btn {
  background: linear-gradient(135deg, #667eea 0%, #764ba2 50%, #667eea 100%);
  background-size: 200% 200%;
  animation: gradientShift 3s ease infinite;
}

.confirm-btn {
  background: linear-gradient(135deg, #667eea 0%, #764ba2 50%, #667eea 100%);
  background-size: 200% 200%;
  animation: gradientShift 3s ease infinite;
}

.verify-btn {
  background: linear-gradient(135deg, #52c41a 0%, #389e0d 50%, #52c41a 100%);
  background-size: 200% 200%;
  animation: gradientShift 3s ease infinite;
}

.submit-btn {
  background: linear-gradient(135deg, #667eea 0%, #764ba2 50%, #667eea 100%);
  background-size: 200% 200%;
  animation: gradientShift 3s ease infinite;
}

@keyframes gradientShift {
  0% { background-position: 0% 50%; }
  50% { background-position: 100% 50%; }
  100% { background-position: 0% 50%; }
}

/* Cancel Button */
.cancel-btn {
  background: linear-gradient(135deg, #f5f5f5 0%, #e8e8e8 100%);
  color: #666;
  border: 1px solid #ddd;
}

.cancel-btn:hover {
  background: linear-gradient(135deg, #e8e8e8 0%, #ddd 100%);
  color: #333;
}
.product-details {
  background: #f5f5f5;
  border-radius: 8px;
  padding: 16px;
  margin: 24px 0;
}

.product-details p {
  margin: 8px 0;
  color: #666;
}

.confirm-actions {
  display: flex;
  gap: 12px;
}

.cancel-btn, .confirm-btn {
  flex: 1;
  padding: 14px;
  border: none;
  border-radius: 8px;
  font-size: 1rem;
  cursor: pointer;
}

.cancel-btn {
  background: #f5f5f5;
  color: #666;
  border: 1px solid #ddd;
}

.confirm-btn {
  background: linear-gradient(135deg, #667eea 0%, #764ba2 100%);
  color: #fff;
}

.cancel-btn:hover, .confirm-btn:hover {
  opacity: 0.9;
}

/* QR Code */
.qr-code {
  text-align: center;
  margin: 20px 0;
}

.qr-code img {
  max-width: 200px;
  height: auto;
  border: 1px solid #ddd;
  border-radius: 8px;
}

.qr-code p {
  margin-top: 12px;
  color: #666;
  font-size: 0.9rem;
}

.verify-btn {
  width: 100%;
  padding: 14px;
  background: linear-gradient(135deg, #52c41a 0%, #389e0d 100%);
  color: #fff;
  border: none;
  border-radius: 8px;
  font-size: 1rem;
  cursor: pointer;
  margin-top: 16px;
}

.verify-btn:disabled {
  opacity: 0.6;
  cursor: not-allowed;
}

.verify-btn:hover:not(:disabled) {
  opacity: 0.9;
}
.payment-info {
  background: #f5f5f5;
  border-radius: 8px;
  padding: 16px;
  margin: 24px 0;
}

.info-item {
  margin-bottom: 16px;
}

.info-item:last-child {
  margin-bottom: 0;
}

.info-item label {
  display: block;
  color: #666;
  margin-bottom: 8px;
  font-weight: 500;
}

.info-item .value {
  font-family: monospace;
  font-weight: bold;
  color: #333;
  background: #fff;
  padding: 8px 12px;
  border-radius: 4px;
  border: 1px solid #ddd;
}

.payment-url {
  display: flex;
  gap: 8px;
}

.payment-url input {
  flex: 1;
  padding: 8px 12px;
  border: 1px solid #ddd;
  border-radius: 4px;
  font-family: monospace;
  font-size: 0.9rem;
}

.copy-btn {
  padding: 8px 16px;
  background: #667eea;
  color: #fff;
  border: none;
  border-radius: 4px;
  cursor: pointer;
  font-size: 0.9rem;
}

.copy-btn:hover {
  background: #5a6fd8;
}

.payment-actions {
  display: flex;
  gap: 12px;
}

.pay-now-btn, .verify-btn {
  flex: 1;
  padding: 14px;
  border: none;
  border-radius: 8px;
  font-size: 1rem;
  cursor: pointer;
}

.pay-now-btn {
  background: linear-gradient(135deg, #52c41a 0%, #389e0d 100%);
  color: #fff;
}

.verify-btn {
  background: linear-gradient(135deg, #667eea 0%, #764ba2 100%);
  color: #fff;
}

.pay-now-btn:hover, .verify-btn:hover {
  opacity: 0.9;
}
</style>