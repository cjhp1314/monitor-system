package main

import (
	"log"

	"github.com/gin-contrib/cors"
	"github.com/gin-gonic/gin"
	"monitor-system/config"
	"monitor-system/database"
	"monitor-system/handlers"
	"monitor-system/middleware"
	"monitor-system/services"
)

func main() {
	// 加载配置
	cfg := config.Load()

	// 初始化数据库
	if err := database.InitDatabase(cfg); err != nil {
		log.Fatalf("Failed to initialize database: %v", err)
	}

	// 自动迁移数据库表
	if err := database.AutoMigrate(); err != nil {
		log.Fatalf("Failed to auto migrate: %v", err)
	}

	// 初始化VictoriaMetrics服务
	vmService := services.NewVictoriaMetricsService(cfg.VictoriaMetrics.URL)

	// 初始化处理器
	authHandler := handlers.NewAuthHandler(cfg)
	metricsHandler := handlers.NewMetricsHandler(vmService)
	alertHandler := handlers.NewAlertHandler()
	hostHandler := handlers.NewHostHandler()

	// 创建Gin路由
	r := gin.Default()

	// 配置CORS
	r.Use(cors.New(cors.Config{
		AllowOrigins:     []string{"http://localhost:5173", "http://localhost:3000"},
		AllowMethods:     []string{"GET", "POST", "PUT", "DELETE", "OPTIONS"},
		AllowHeaders:     []string{"Origin", "Content-Type", "Authorization"},
		ExposeHeaders:    []string{"Content-Length"},
		AllowCredentials: true,
	}))

	// 公开路由
	public := r.Group("/api")
	{
		public.POST("/register", authHandler.Register)
		public.POST("/login", authHandler.Login)
		public.POST("/metrics/telegraf", metricsHandler.ReceiveTelegrafData)
	}

	// 需要认证的路由
	protected := r.Group("/api")
	protected.Use(middleware.AuthMiddleware(cfg))
	{
		// 用户相关
		protected.GET("/profile", authHandler.GetProfile)

		// 监控数据相关
		protected.GET("/metrics/query", metricsHandler.QueryMetrics)
		protected.GET("/metrics/list", metricsHandler.ListMetrics)

		// 告警规则相关
		alerts := protected.Group("/alerts")
		{
			alerts.POST("", alertHandler.CreateAlertRule)
			alerts.GET("", alertHandler.ListAlertRules)
			alerts.GET("/:id", alertHandler.GetAlertRule)
			alerts.PUT("/:id", alertHandler.UpdateAlertRule)
			alerts.DELETE("/:id", alertHandler.DeleteAlertRule)
		}

		// 主机管理相关
		hosts := protected.Group("/hosts")
		{
			hosts.POST("", hostHandler.CreateHost)
			hosts.GET("", hostHandler.ListHosts)
			hosts.GET("/:id", hostHandler.GetHost)
			hosts.PUT("/:id", hostHandler.UpdateHost)
			hosts.DELETE("/:id", hostHandler.DeleteHost)
		}
	}

	// 启动服务器
	log.Printf("Server starting on port %s", cfg.Server.Port)
	if err := r.Run(":" + cfg.Server.Port); err != nil {
		log.Fatalf("Failed to start server: %v", err)
	}
}

