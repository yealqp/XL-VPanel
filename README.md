# 虚拟主机管理面板

一个基于 Vue 3 + Go 的虚拟主机管理系统，支持用户空间配额管理和宝塔面板集成。

注:纯Vibe Coding产物

## WIP:
- 空间限制逻辑
- 文件管理页性能优化
- 后台管理功能

## 项目结构
```
├── frontend/          # 前端项目 (Vue3 + TypeScript + Naive UI)
├── backend/           # 后端项目 (Go + Fiber + MySQL)
├── create-user.html   # 创建用户页面
├── database.sql       # 数据库初始化脚本
└── README.md
```

## 功能特性

### 用户功能
- 用户登录系统
- 个人空间用量监控（网页空间 + 数据库空间，单位：MB）
- 圆环图显示空间使用情况
- 域名管理：添加、删除自定义域名
- 账户设置：修改密码、查看账户信息

### 管理功能
- 创建用户并分配空间配额
- 自动生成用户名和密码
- 宝塔面板 API 集成

## 快速开始

### 1. 数据库配置
```bash
# 创建数据库并导入表结构
mysql -u root -p < database.sql
```

### 2. 后端配置
```bash
cd backend
cp .env.example .env
# 编辑 .env 文件配置数据库连接信息
```

### 3. 安装依赖
```bash
# 后端依赖
cd backend
go mod tidy

# 前端依赖
cd frontend
npm install
```

### 4. 启动服务

#### Windows
```bash
start-dev.bat
```

#### 手动启动
```bash
# 启动后端 (端口 8080)
cd backend
go run main.go

# 启动前端 (端口 3000)
cd frontend
npm run dev
```

## 使用说明

### 创建用户
1. 访问 `http://localhost:8080/create-user.html`
2. 设置网页空间和数据库空间限制
3. 点击创建用户，系统会生成用户名和密码
4. 保存生成的用户名和密码

### 用户登录
1. **快速登录**：访问 `http://localhost:3000/quick-login?username=用户名&password=密码`
2. **表单登录**：访问 `http://localhost:3000/quick-login` 手动输入用户名密码
3. 查看个人空间使用情况

### 快速登录功能
- 支持通过URL参数直接登录：`/quick-login?username=xxx&password=xxx`
- 无参数时显示登录表单
- 自动验证并跳转到仪表盘
- 适用于自动化脚本或快速访问场景
- 访问 `http://localhost:8080/quick-login-demo.html` 生成快速登录链接

## API 接口

### 用户相关
- `POST /api/users` - 创建用户
- `POST /api/users/login` - 用户登录
- `GET /api/users/stats` - 获取用户统计信息
- `GET /api/users/domains` - 获取域名列表
- `POST /api/users/domains` - 添加域名
- `DELETE /api/users/domains/:domain` - 删除域名
- `PUT /api/users/password` - 修改密码

### 前端路由
- `/quick-login` - 登录页面（支持URL参数快速登录）
- `/quick-login?username=xxx&password=xxx` - 快速登录端点
- `/dashboard` - 用户仪表盘
- `/domain` - 域名管理
- `/settings` - 账户设置

### 管理页面
- `http://localhost:8080/create-user.html` - 创建用户
- `http://localhost:8080/quick-login-demo.html` - 快速登录链接生成器

### 配置相关
- `GET /api/config` - 获取系统配置
- `PUT /api/config` - 更新系统配置

## 环境变量

```env
# 服务器配置
PORT=8080

# 数据库配置
DB_HOST=localhost
DB_PORT=3306
DB_USER=root
DB_PASS=your_password
DB_NAME=virtual_host_panel

# 宝塔面板配置
BAOTA_URL=https://your-panel.com:8888  # 系统会自动从此URL提取IP作为数据库和FTP地址
BAOTA_KEY=your_api_key
BAOTA_ROOT_PATH=/www/wwwroot
```

## 技术栈

### 前端
- Vue 3 + TypeScript
- Naive UI 组件库
- Vue Router 路由管理
- ECharts 图表库

### 后端
- Go + Fiber 框架
- GORM ORM
- MySQL 数据库
- bcrypt 密码加密

## 部署说明

1. 编译前端项目：`cd frontend && npm run build`
2. 编译后端项目：`cd backend && go build -o app main.go`
3. 配置 nginx 反向代理
4. 设置环境变量
5. 启动服务

## 注意事项

- 首次使用需要通过 `create-user.html` 创建用户
- 用户名和密码只在创建时显示一次，请妥善保存
- 建议在生产环境中使用 HTTPS
- 定期备份数据库数据
- 宝塔面板使用自签名SSL证书，系统已自动跳过证书验证
- 确保宝塔面板API密钥有足够的权限创建站点
- 系统会自动从BAOTA_URL中提取IP地址作为数据库和FTP的连接地址
- 支持的URL格式：https://ip:port/, http://domain:port/, 等