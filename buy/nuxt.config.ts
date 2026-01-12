// https://nuxt.com/docs/api/configuration/nuxt-config
export default defineNuxtConfig({
  modules: ["@nuxt/icon", "@nuxt/fonts"],
  devtools: { enabled: true },
  compatibilityDate: "2024-04-03",
  app: {
    head: {
      title: "虚拟主机购买",
    },
  },
  // 运行时配置
  runtimeConfig: {
    // 服务端私有配置
    dbHost: process.env.DB_HOST || "localhost",
    dbPort: process.env.DB_PORT || "3306",
    dbUser: process.env.DB_USER || "root",
    dbPass: process.env.DB_PASS || "",
    dbName: process.env.DB_NAME || "shop",
    apiUrl: process.env.API_URL || "https://",
    apiToken: process.env.API_TOKEN || "",
    // 公开配置
    public: {
      loginUrl: process.env.LOGIN_URL || "https:///login",
      paymentToken: process.env.PAYMENT_TOKEN || "",
    },
  },
});
