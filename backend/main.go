package main

import (
	"log"
	"strings"
	"virtual-host-panel/internal/config"
	"virtual-host-panel/internal/handlers"
	"virtual-host-panel/internal/models"
	"virtual-host-panel/internal/static"

	"github.com/gofiber/fiber/v2"
	"github.com/gofiber/fiber/v2/middleware/cors"
	"github.com/gofiber/fiber/v2/middleware/filesystem"
	"github.com/joho/godotenv"
)

// AdminAuthMiddleware 管理员API鉴权中间件
func AdminAuthMiddleware(cfg *config.Config) fiber.Handler {
	return func(c *fiber.Ctx) error {
		// 如果没有配置 ADMIN_TOKEN，跳过鉴权
		if cfg.AdminToken == "" {
			return c.Next()
		}

		// 获取 Authorization 头
		authHeader := c.Get("Authorization")
		if authHeader == "" {
			return c.Status(401).JSON(fiber.Map{
				"error": "Missing Authorization header",
			})
		}

		// 检查 Bearer Token 格式
		if !strings.HasPrefix(authHeader, "Bearer ") {
			return c.Status(401).JSON(fiber.Map{
				"error": "Invalid Authorization format, expected: Bearer <token>",
			})
		}

		// 提取并验证 Token
		token := strings.TrimPrefix(authHeader, "Bearer ")
		if token != cfg.AdminToken {
			return c.Status(401).JSON(fiber.Map{
				"error": "Invalid token",
			})
		}

		return c.Next()
	}
}

func main() {
	// 加载环境变量
	if err := godotenv.Load(); err != nil {
		log.Println("No .env file found")
	}

	// 初始化配置
	cfg := config.Load()

	// 初始化数据库
	db := config.InitDB(cfg)

	// 自动迁移数据库表
	if err := db.AutoMigrate(&models.VirtualHost{}, &models.Config{}, &models.User{}); err != nil {
		log.Fatal("Failed to migrate database:", err)
	}

	// 创建Fiber应用
	app := fiber.New(fiber.Config{
		ErrorHandler: func(c *fiber.Ctx, err error) error {
			code := fiber.StatusInternalServerError
			if e, ok := err.(*fiber.Error); ok {
				code = e.Code
			}
			return c.Status(code).JSON(fiber.Map{
				"error": err.Error(),
			})
		},
	})

	// 中间件
	app.Use(cors.New(cors.Config{
		AllowOrigins: "*",
		AllowMethods: "GET,POST,PUT,DELETE,OPTIONS",
		AllowHeaders: "Origin,Content-Type,Accept,Authorization",
	}))

	// 初始化处理器
	hostHandler := handlers.NewVirtualHostHandler(db, cfg)
	configHandler := handlers.NewConfigHandler(db)
	userHandler := handlers.NewUserHandler(db, cfg)

	// API路由组
	api := app.Group("/api")

	// 虚拟主机路由
	hosts := api.Group("/hosts")
	hosts.Get("/", hostHandler.GetHosts)
	hosts.Post("/", hostHandler.CreateHost)
	hosts.Get("/:id", hostHandler.GetHost)
	hosts.Put("/:id", hostHandler.UpdateHost)
	hosts.Delete("/:id", hostHandler.DeleteHost)
	hosts.Get("/stats", hostHandler.GetStats)

	// 配置路由
	configs := api.Group("/config")
	configs.Get("/", configHandler.GetConfig)
	configs.Put("/", configHandler.UpdateConfig)

	// 用户路由
	users := api.Group("/users")
	users.Post("/", AdminAuthMiddleware(cfg), userHandler.CreateUser) // 创建用户需要管理员Token
	users.Post("/login", userHandler.Login)
	users.Get("/stats", userHandler.GetUserStats)
	users.Get("/domains", userHandler.GetDomains)
	users.Post("/domains", userHandler.AddDomain)
	users.Delete("/domains/:domain", userHandler.DeleteDomain)
	users.Put("/password", userHandler.ChangePassword)

	// 配置管理路由
	config := api.Group("/config")
	config.Get("/run-path", userHandler.GetRunPath)
	config.Post("/run-path", userHandler.SetRunPath)
	config.Get("/index", userHandler.GetIndex)
	config.Post("/index", userHandler.SetIndex)
	config.Post("/ssl/verify", userHandler.VerifyCertificate)
	config.Post("/ssl", userHandler.SetSSL)
	config.Get("/ssl", userHandler.GetSSL)
	config.Post("/ssl/enable-redirect", userHandler.EnableHttpsRedirect)
	config.Post("/ssl/disable-redirect", userHandler.DisableHttpsRedirect)

	// 文件管理路由
	files := api.Group("/files")
	files.Get("/", userHandler.GetFileList)
	files.Get("/content", userHandler.GetFileContent)
	files.Post("/content", userHandler.SaveFileContent)
	files.Post("/", userHandler.CreateFile)
	files.Post("/folder", userHandler.CreateFolder)
	files.Post("/copy", userHandler.CopyFile)
	files.Post("/move", userHandler.MoveFile)
	files.Post("/upload", userHandler.UploadFile)
	files.Post("/upload/check", userHandler.CheckUploadFile)
	files.Post("/upload/chunk", userHandler.ChunkUploadFile)
	files.Delete("/", userHandler.DeleteFile)
	files.Put("/rename", userHandler.RenameFile)

	// 静态文件服务 - 嵌入的前端文件（放在最后，作为fallback）
	app.Use("/", filesystem.New(filesystem.Config{
		Root:         static.GetStaticFS(),
		Browse:       false,
		Index:        "index.html",
		NotFoundFile: "index.html", // SPA路由支持
	}))

	// 启动服务器
	log.Printf("Server starting on port %s", cfg.Port)
	log.Fatal(app.Listen(":" + cfg.Port))
}
