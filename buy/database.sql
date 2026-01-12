-- 创建支付订单表
CREATE TABLE IF NOT EXISTS `payOrder` (
  `id` int(11) NOT NULL AUTO_INCREMENT,
  `payOrder` varchar(64) NOT NULL COMMENT '订单号',
  `amount` decimal(10,2) NOT NULL COMMENT '金额',
  `isPaid` tinyint(1) NOT NULL DEFAULT 0 COMMENT '是否已支付 0-未支付 1-已支付',
  `invoiceId` varchar(64) DEFAULT NULL COMMENT '发票ID',
  `vh` int(11) DEFAULT NULL COMMENT '虚拟主机状态 1-已开通',
  `createdAt` datetime DEFAULT CURRENT_TIMESTAMP,
  `updatedAt` datetime DEFAULT CURRENT_TIMESTAMP ON UPDATE CURRENT_TIMESTAMP,
  PRIMARY KEY (`id`),
  UNIQUE KEY `uk_payOrder` (`payOrder`),
  KEY `idx_invoiceId` (`invoiceId`)
) ENGINE=InnoDB DEFAULT CHARSET=utf8mb4 COMMENT='支付订单表';

-- 插入测试数据
INSERT INTO `payOrder` (`payOrder`, `amount`, `isPaid`, `invoiceId`) VALUES
('TEST001', 99.00, 1, 'VH001'),
('TEST002', 199.00, 1, 'VH002'),
('TEST003', 399.00, 1, 'VH003'),
('TEST004', 99.00, 0, 'VH004');
