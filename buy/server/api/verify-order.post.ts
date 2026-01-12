import { query } from '../utils/db'

interface PayOrder {
  payOrderNo: string
  amount: string
  isPaid: number
  invoiceId: string
  vh: number | null
}

interface VerifyOrderRequest {
  orderNo: string
  productPrice: number
  invoiceId?: string
}

export default defineEventHandler(async (event) => {
  const body = await readBody<VerifyOrderRequest>(event)
  
  if (!body.orderNo) {
    throw createError({
      statusCode: 400,
      message: '请输入订单号'
    })
  }

  // 查询订单
  const orders = await query<PayOrder[]>(
    'SELECT payOrderNo, amount, isPaid, invoiceId, vh FROM payOrder WHERE payOrderNo = ?',
    [body.orderNo]
  )

  if (orders.length === 0) {
    throw createError({
      statusCode: 404,
      message: '订单不存在'
    })
  }

  const order = orders[0]
  
  // 验证金额
  const orderAmount = parseFloat(order.amount)
  if (Math.abs(orderAmount - body.productPrice) > 0.01) {
    throw createError({
      statusCode: 400,
      message: `订单金额不匹配，订单金额: ${orderAmount}，产品价格: ${body.productPrice}`
    })
  }

  // 验证支付状态
  if (order.isPaid !== 1) {
    throw createError({
      statusCode: 400,
      message: '订单未支付'
    })
  }

  // 检查是否已经开通过虚拟主机
  if (order.vh === 1) {
    throw createError({
      statusCode: 400,
      message: '该订单已经开通过虚拟主机，不能重复开通'
    })
  }

  // 如果提供了invoiceId，验证是否匹配
  if (body.invoiceId && order.invoiceId && order.invoiceId !== body.invoiceId) {
    throw createError({
      statusCode: 400,
      message: '订单ID不匹配'
    })
  }

  return {
    success: true,
    message: '订单验证成功',
    invoiceId: order.invoiceId
  }
})
