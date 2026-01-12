package handlers

import (
	"strconv"
	"virtual-host-panel/internal/config"
	"virtual-host-panel/internal/models"
	"virtual-host-panel/internal/services"

	"github.com/gofiber/fiber/v2"
	"gorm.io/gorm"
)

type VirtualHostHandler struct {
	db      *gorm.DB
	config  *config.Config
	service *services.VirtualHostService
}

func NewVirtualHostHandler(db *gorm.DB, cfg *config.Config) *VirtualHostHandler {
	return &VirtualHostHandler{
		db:      db,
		config:  cfg,
		service: services.NewVirtualHostService(db, cfg),
	}
}

func (h *VirtualHostHandler) GetHosts(c *fiber.Ctx) error {
	var hosts []models.VirtualHost

	if err := h.db.Find(&hosts).Error; err != nil {
		return c.Status(500).JSON(fiber.Map{"error": "Failed to fetch hosts"})
	}

	return c.JSON(hosts)
}

func (h *VirtualHostHandler) CreateHost(c *fiber.Ctx) error {
	var req struct {
		Domain         string  `json:"domain"`
		Path           string  `json:"path"`
		PHPVersion     string  `json:"php_version"`
		WebSpaceLimit  float64 `json:"web_space_limit"`
		DBSpaceLimit   float64 `json:"db_space_limit"`
		CreateDatabase bool    `json:"create_database"`
		CreateFTP      bool    `json:"create_ftp"`
	}

	if err := c.BodyParser(&req); err != nil {
		return c.Status(400).JSON(fiber.Map{"error": "Invalid request body"})
	}

	host, err := h.service.CreateVirtualHost(req.Domain, req.Path, req.PHPVersion,
		req.WebSpaceLimit, req.DBSpaceLimit, req.CreateDatabase, req.CreateFTP)
	if err != nil {
		return c.Status(500).JSON(fiber.Map{"error": err.Error()})
	}

	return c.Status(201).JSON(host)
}

func (h *VirtualHostHandler) GetHost(c *fiber.Ctx) error {
	id, err := strconv.Atoi(c.Params("id"))
	if err != nil {
		return c.Status(400).JSON(fiber.Map{"error": "Invalid host ID"})
	}

	var host models.VirtualHost
	if err := h.db.First(&host, id).Error; err != nil {
		if err == gorm.ErrRecordNotFound {
			return c.Status(404).JSON(fiber.Map{"error": "Host not found"})
		}
		return c.Status(500).JSON(fiber.Map{"error": "Failed to fetch host"})
	}

	return c.JSON(host)
}

func (h *VirtualHostHandler) UpdateHost(c *fiber.Ctx) error {
	id, err := strconv.Atoi(c.Params("id"))
	if err != nil {
		return c.Status(400).JSON(fiber.Map{"error": "Invalid host ID"})
	}

	var host models.VirtualHost
	if err := h.db.First(&host, id).Error; err != nil {
		if err == gorm.ErrRecordNotFound {
			return c.Status(404).JSON(fiber.Map{"error": "Host not found"})
		}
		return c.Status(500).JSON(fiber.Map{"error": "Failed to fetch host"})
	}

	var req models.VirtualHost
	if err := c.BodyParser(&req); err != nil {
		return c.Status(400).JSON(fiber.Map{"error": "Invalid request body"})
	}

	// 更新字段
	host.WebSpaceLimit = req.WebSpaceLimit
	host.DBSpaceLimit = req.DBSpaceLimit
	host.Status = req.Status

	if err := h.db.Save(&host).Error; err != nil {
		return c.Status(500).JSON(fiber.Map{"error": "Failed to update host"})
	}

	return c.JSON(host)
}

func (h *VirtualHostHandler) DeleteHost(c *fiber.Ctx) error {
	id, err := strconv.Atoi(c.Params("id"))
	if err != nil {
		return c.Status(400).JSON(fiber.Map{"error": "Invalid host ID"})
	}

	if err := h.service.DeleteVirtualHost(uint(id)); err != nil {
		return c.Status(500).JSON(fiber.Map{"error": err.Error()})
	}

	return c.JSON(fiber.Map{"message": "Host deleted successfully"})
}

func (h *VirtualHostHandler) GetStats(c *fiber.Ctx) error {
	stats, err := h.service.GetStats()
	if err != nil {
		return c.Status(500).JSON(fiber.Map{"error": "Failed to get stats"})
	}

	return c.JSON(stats)
}
