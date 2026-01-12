// 根据环境变量决定 API 基础地址
const API_BASE = '/api'

export interface VirtualHost {
  id: number
  domain: string
  path: string
  php_version: string
  web_space_used: number
  web_space_limit: number
  db_space_used: number
  db_space_limit: number
  status: 'active' | 'inactive'
  created_at: string
}

export interface CreateHostRequest {
  domain: string
  path: string
  php_version: string
  web_space_limit: number
  db_space_limit: number
  create_database: boolean
  create_ftp: boolean
}

export interface Stats {
  total_hosts: number
  active_hosts: number
  total_web_space: number
  total_db_space: number
  used_web_space: number
  used_db_space: number
}

export interface Config {
  id: number
  baota_url: string
  baota_key: string
  default_web_space_limit: number
  default_db_space_limit: number
  default_php_version: string
}

export interface User {
  id: number
  username: string
  web_space_limit: number
  db_space_limit: number
  web_space_used: number
  db_space_used: number
  status: string
  created_at: string
}

export interface LoginRequest {
  username: string
  password: string
}

export interface LoginResponse {
  token: string
  user: User
}

export interface CreateUserRequest {
  web_space_limit: number
  db_space_limit: number
  domain_limit: number
}

export interface CreateUserResponse {
  username: string
  password: string
}

export interface UserStats {
  web_space_used: number
  web_space_limit: number
  db_space_used: number
  db_space_limit: number
  domain_limit: number
  domain_count: number
  domain?: string
  site_path?: string
  database_name?: string
  database_user?: string
  database_pass?: string
  database_host?: string
  ftp_user?: string
  ftp_pass?: string
  ftp_host?: string
  baota_site_id?: number
}

export interface AddDomainRequest {
  domain: string
  deleteDefault: boolean
}

export interface Domain {
  name: string
  status: boolean
  isDefault: boolean
  addedAt: string
}

export interface ChangePasswordRequest {
  currentPassword: string
  newPassword: string
}

export interface GetRunPathResponse {
  sync_git: boolean
  logs: boolean
  userini: boolean
  runPath: {
    runPath: string
    dirs: string[]
  }
  pass: boolean
}

export interface SetRunPathRequest {
  run_path: string
}

export interface SetIndexRequest {
  index: string
}

export interface VerifyCertificateRequest {
  key: string
  cert: string
}

export interface VerifyCertificateResponse {
  status: boolean
  msg: string
}

export interface SetSSLRequest {
  type: number
  key: string
  csr: string
}

export interface SSLCertData {
  issuer: string
  issuer_O: string
  notAfter: string
  notBefore: string
  dns: string[]
  subject: string
  endtime: number
  id: number
  ps: string
}

export interface TLSVersions {
  "TLSv1": boolean
  "TLSv1.1": boolean
  "TLSv1.2": boolean
  "TLSv1.3": boolean
}

export interface PushConfig {
  status: boolean
}

export interface DomainInfo {
  name: string
}

export interface GetSSLResponse {
  status: boolean
  oid: number
  domain: DomainInfo[]
  key: string
  csr: string
  type: number
  httpTohttps: boolean
  cert_data: SSLCertData
  email: string
  index: string
  auth_type: string
  tls_versions: TLSVersions
  push: PushConfig
  https_mode: boolean
}

class ApiClient {
  private async request<T>(endpoint: string, options?: RequestInit): Promise<T> {
    const token = localStorage.getItem('token')
    const username = localStorage.getItem('username')
    
    const response = await fetch(`${API_BASE}${endpoint}`, {
      headers: {
        'Content-Type': 'application/json',
        ...(token && { 'Authorization': `Bearer ${token}` }),
        ...(username && { 'X-Username': username }),
        ...options?.headers,
      },
      ...options,
    })

    if (!response.ok) {
      const error = await response.json().catch(() => ({ error: 'Request failed' }))
      throw new Error(error.error || 'Request failed')
    }

    const data = await response.json()
    return data
  }

  // 虚拟主机相关API
  async getHosts(): Promise<VirtualHost[]> {
    return this.request('/hosts')
  }

  async createHost(data: CreateHostRequest): Promise<VirtualHost> {
    return this.request('/hosts', {
      method: 'POST',
      body: JSON.stringify(data),
    })
  }

  async getHost(id: number): Promise<VirtualHost> {
    return this.request(`/hosts/${id}`)
  }

  async updateHost(id: number, data: Partial<VirtualHost>): Promise<VirtualHost> {
    return this.request(`/hosts/${id}`, {
      method: 'PUT',
      body: JSON.stringify(data),
    })
  }

  async deleteHost(id: number): Promise<{ message: string }> {
    return this.request(`/hosts/${id}`, {
      method: 'DELETE',
    })
  }

  async getStats(): Promise<Stats> {
    return this.request('/hosts/stats')
  }

  // 配置相关API
  async getConfig(): Promise<Config> {
    return this.request('/config')
  }

  async updateConfig(data: Partial<Config>): Promise<Config> {
    return this.request('/config', {
      method: 'PUT',
      body: JSON.stringify(data),
    })
  }

  // 用户相关API
  async login(data: LoginRequest): Promise<LoginResponse> {
    return this.request('/users/login', {
      method: 'POST',
      body: JSON.stringify(data),
    })
  }

  async createUser(data: CreateUserRequest): Promise<CreateUserResponse> {
    return this.request('/users', {
      method: 'POST',
      body: JSON.stringify(data),
    })
  }

  async getUserStats(): Promise<UserStats> {
    return this.request('/users/stats')
  }

  // 域名管理API
  async getDomains(): Promise<Domain[]> {
    const result = await this.request<Domain[]>('/users/domains')
    // 确保返回的是数组，如果为null或undefined则返回空数组
    return Array.isArray(result) ? result : []
  }

  async addDomain(data: AddDomainRequest): Promise<{ message: string }> {
    return this.request('/users/domains', {
      method: 'POST',
      body: JSON.stringify(data),
    })
  }

  async deleteDomain(domain: string): Promise<{ message: string }> {
    return this.request(`/users/domains/${encodeURIComponent(domain)}`, {
      method: 'DELETE',
    })
  }

  // 修改密码API
  async changePassword(data: ChangePasswordRequest): Promise<{ message: string }> {
    return this.request('/users/password', {
      method: 'PUT',
      body: JSON.stringify(data),
    })
  }

  // 配置管理API
  async getRunPath(): Promise<GetRunPathResponse> {
    return this.request('/config/run-path')
  }

  async setRunPath(data: SetRunPathRequest): Promise<{ message: string }> {
    return this.request('/config/run-path', {
      method: 'POST',
      body: JSON.stringify(data),
    })
  }

  async getIndex(): Promise<{ index: string }> {
    return this.request('/config/index')
  }

  async setIndex(data: SetIndexRequest): Promise<{ message: string }> {
    return this.request('/config/index', {
      method: 'POST',
      body: JSON.stringify(data),
    })
  }

  async verifyCertificate(data: VerifyCertificateRequest): Promise<VerifyCertificateResponse> {
    return this.request('/config/ssl/verify', {
      method: 'POST',
      body: JSON.stringify(data),
    })
  }

  async setSSL(data: SetSSLRequest): Promise<{ message: string }> {
    return this.request('/config/ssl', {
      method: 'POST',
      body: JSON.stringify(data),
    })
  }

  async getSSL(): Promise<GetSSLResponse> {
    return this.request('/config/ssl')
  }

  async enableHttpsRedirect(): Promise<{ message: string }> {
    return this.request('/config/ssl/enable-redirect', {
      method: 'POST',
    })
  }

  async disableHttpsRedirect(): Promise<{ message: string }> {
    return this.request('/config/ssl/disable-redirect', {
      method: 'POST',
    })
  }
}

export const api = new ApiClient()