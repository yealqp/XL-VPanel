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
  baota_site_id?: number
  database_name?: string
  database_user?: string
  database_pass?: string
  ftp_user?: string
  ftp_pass?: string
  created_at: string
  updated_at: string
}

export interface CreateHostForm {
  domain: string
  path: string
  phpVersion: string
  webSpaceLimit: number
  dbSpaceLimit: number
  createDatabase: boolean
  createFTP: boolean
}

export interface Stats {
  total_hosts: number
  active_hosts: number
  total_web_space: number
  total_db_space: number
  used_web_space: number
  used_db_space: number
}

export interface SystemConfig {
  id?: number
  baota_url: string
  baota_key: string
  default_web_space_limit: number
  default_db_space_limit: number
  default_php_version: string
}