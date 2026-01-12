import { query } from '../utils/db'

interface CreateHostRequest {
  orderNo: string
  invoiceId?: string
  web_space_limit: number
  db_space_limit: number
  domain_limit: number
}

interface CreateHostResponse {
  username: string
  password: string
}

export default defineEventHandler(async (event) => {
  const config = useRuntimeConfig()
  
  try {
    const body = await readBody<CreateHostRequest>(event)
    console.log('收到创建虚拟主机请求:', body)

    // 验证必需字段
    if (!body.orderNo) {
      throw createError({
        statusCode: 400,
        message: '订单号不能为空'
      })
    }

    // 调用虚拟主机API创建用户
    console.log('调用虚拟主机API:', `${config.apiUrl}/api/users`)
    const response = await $fetch<CreateHostResponse>(`${config.apiUrl}/api/users`, {
      method: 'POST',
      headers: {
        'Authorization': `Bearer ${config.apiToken}`,
        'Content-Type': 'application/json'
      },
      body: {
        web_space_limit: body.web_space_limit,
        db_space_limit: body.db_space_limit,
        domain_limit: body.domain_limit
      }
    })

    console.log('虚拟主机API响应:', response)

    // 创建成功后，更新订单状态，将vh设置为1
    console.log('更新订单状态:', body.orderNo)
    await query(
      'UPDATE payOrder SET vh = 1 WHERE payOrderNo = ?',
      [body.orderNo]
    )

    console.log('虚拟主机创建成功')
    return {
      success: true,
      username: response.username,
      password: response.password
    }
  } catch (error: any) {
    // 详细的错误日志
    console.error('创建虚拟主机详细错误:', {
      message: error.message,
      status: error.status || error.statusCode,
      data: error.data,
      stack: error.stack
    })
    
    // 根据错误类型返回不同的错误信息
    if (error.status === 401 || error.statusCode === 401) {
      throw createError({
        statusCode: 500,
        message: 'API认证失败，请联系管理员'
      })
    } else if (error.status === 404 || error.statusCode === 404) {
      throw createError({
        statusCode: 500,
        message: 'API服务不可用，请联系管理员'
      })
    } else {
      throw createError({
        statusCode: 500,
        message: error.message || '创建虚拟主机失败，请重试'
      })
    }
  }
})