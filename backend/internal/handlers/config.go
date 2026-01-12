package handlers

import (
	"virtual-host-panel/internal/models"

	"github.com/gofiber/fiber/v2"
	"gorm.io/gorm"
)

type ConfigHandler struct {
	db *gorm.DB
}

func NewConfigHandler(db *gorm.DB) *ConfigHandler {
	return &ConfigHandler{db: db}
}

func (h *ConfigHandler) GetConfig(c *fiber.Ctx) error {
	var config models.Config

	// 获取第一个配置记录，如果不存在则创建默认配置
	if err := h.db.First(&config).Error; err != nil {
		if err == gorm.ErrRecordNotFound {
			config = models.Config{
				DefaultWebSpaceLimit: 10,
				DefaultDBSpaceLimit:  5,
				DefaultPHPVersion:    "8.1",
			}
			if err := h.db.Create(&config).Error; err != nil {
				return c.Status(500).JSON(fiber.Map{"error": "Failed to create default config"})
			}
		} else {
			return c.Status(500).JSON(fiber.Map{"error": "Failed to fetch config"})
		}
	}

	return c.JSON(config)
}

func (h *ConfigHandler) UpdateConfig(c *fiber.Ctx) error {
	var req models.Config
	if err := c.BodyParser(&req); err != nil {
		return c.Status(400).JSON(fiber.Map{"error": "Invalid request body"})
	}

	var config models.Config
	if err := h.db.First(&config).Error; err != nil {
		if err == gorm.ErrRecordNotFound {
			// 创建新配置
			config = req
			if err := h.db.Create(&config).Error; err != nil {
				return c.Status(500).JSON(fiber.Map{"error": "Failed to create config"})
			}
		} else {
			return c.Status(500).JSON(fiber.Map{"error": "Failed to fetch config"})
		}
	} else {
		// 更新现有配置
		config.BaotaURL = req.BaotaURL
		config.BaotaKey = req.BaotaKey
		config.DefaultWebSpaceLimit = req.DefaultWebSpaceLimit
		config.DefaultDBSpaceLimit = req.DefaultDBSpaceLimit
		config.DefaultPHPVersion = req.DefaultPHPVersion

		if err := h.db.Save(&config).Error; err != nil {
			return c.Status(500).JSON(fiber.Map{"error": "Failed to update config"})
		}
	}

	return c.JSON(config)
}
