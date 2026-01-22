package main

import (
	"fmt"
	"os"
	"os/signal"
	"syscall"

	"hris-backend/internal/config"
	"hris-backend/internal/database"
	"hris-backend/internal/handler"
	"hris-backend/internal/middleware"
	"hris-backend/internal/repository/mysql"
	"hris-backend/internal/service"
	"hris-backend/internal/utils"
	"hris-backend/pkg/logger"

	"github.com/gin-gonic/gin"
)

func main() {
	// Load configuration
	cfg, err := config.Load()
	if err != nil {
		fmt.Printf("Failed to load configuration: %v\n", err)
		os.Exit(1)
	}

	// Initialize logger
	if err := logger.Init(cfg.App.Env); err != nil {
		fmt.Printf("Failed to initialize logger: %v\n", err)
		os.Exit(1)
	}
	defer logger.Sync()

	logger.Info("Starting HRIS Backend", "env", cfg.App.Env, "port", cfg.App.Port)

	// Initialize database
	db, err := database.NewMySQLConnection(cfg)
	if err != nil {
		logger.Fatal("Failed to connect to database", "error", err)
	}
	defer database.Close(db)

	// Run migrations
	if err := database.AutoMigrate(db); err != nil {
		logger.Fatal("Failed to run migrations", "error", err)
	}

	// Seed default data
	if err := database.SeedDefaultData(db); err != nil {
		logger.Warn("Failed to seed default data", "error", err)
	}

	// Initialize validator
	utils.InitValidator()

	// Initialize JWT manager
	jwtManager := utils.NewJWTManager(cfg.JWT.Secret, cfg.JWT.AccessExpiry, cfg.JWT.RefreshExpiry)

	// Initialize rate limiter
	rateLimiter := middleware.NewRateLimiter(cfg.RateLimit.Requests, cfg.RateLimit.Duration)

	// Initialize repositories
	userRepo := mysql.NewUserRepository(db)
	departmentRepo := mysql.NewDepartmentRepository(db)
	positionRepo := mysql.NewPositionRepository(db)
	employeeRepo := mysql.NewEmployeeRepository(db)
	attendanceRepo := mysql.NewAttendanceRepository(db)
	leaveRepo := mysql.NewLeaveRepository(db)
	overtimeRepo := mysql.NewOvertimeRepository(db)
	shiftRepo := mysql.NewShiftRepository(db)
	notificationRepo := mysql.NewNotificationRepository(db)

	// Initialize services
	authService := service.NewAuthService(userRepo, jwtManager)
	departmentService := service.NewDepartmentService(departmentRepo)
	positionService := service.NewPositionService(positionRepo, departmentRepo)
	employeeService := service.NewEmployeeService(employeeRepo, userRepo, departmentRepo, positionRepo)
	attendanceService := service.NewAttendanceService(attendanceRepo, employeeRepo, shiftRepo)
	leaveService := service.NewLeaveService(leaveRepo, employeeRepo, notificationRepo)
	overtimeService := service.NewOvertimeService(overtimeRepo, employeeRepo, notificationRepo)
	shiftService := service.NewShiftService(shiftRepo, employeeRepo, notificationRepo)
	notificationService := service.NewNotificationService(notificationRepo)

	// Initialize handlers
	authHandler := handler.NewAuthHandler(authService)
	departmentHandler := handler.NewDepartmentHandler(departmentService)
	positionHandler := handler.NewPositionHandler(positionService)
	employeeHandler := handler.NewEmployeeHandler(employeeService, cfg)
	attendanceHandler := handler.NewAttendanceHandler(attendanceService, employeeService, cfg)
	leaveHandler := handler.NewLeaveHandler(leaveService, employeeService)
	overtimeHandler := handler.NewOvertimeHandler(overtimeService, employeeService)
	shiftHandler := handler.NewShiftHandler(shiftService, employeeService)
	notificationHandler := handler.NewNotificationHandler(notificationService)

	// Setup Gin
	if cfg.IsProduction() {
		gin.SetMode(gin.ReleaseMode)
	}

	router := gin.New()

	// Global middleware
	router.Use(gin.Recovery())
	router.Use(middleware.LoggerMiddleware())
	router.Use(middleware.CORSMiddleware(cfg.CORS.AllowedOrigins))
	router.Use(middleware.RateLimitMiddleware(rateLimiter))

	// Health check
	router.GET("/health", func(c *gin.Context) {
		c.JSON(200, gin.H{"status": "ok", "service": cfg.App.Name})
	})

	// API v1 routes
	v1 := router.Group("/api/v1")
	{
		// Auth routes (public)
		auth := v1.Group("/auth")
		{
			auth.POST("/register", middleware.AuthMiddleware(jwtManager), middleware.AdminOnly(), authHandler.Register)
			auth.POST("/login", authHandler.Login)
			auth.POST("/refresh", authHandler.RefreshToken)
			auth.POST("/logout", middleware.AuthMiddleware(jwtManager), authHandler.Logout)
			auth.GET("/me", middleware.AuthMiddleware(jwtManager), authHandler.GetMe)
		}

		// Protected routes
		protected := v1.Group("")
		protected.Use(middleware.AuthMiddleware(jwtManager))
		{
			// Departments
			departments := protected.Group("/departments")
			{
				departments.GET("", departmentHandler.GetAll)
				departments.GET("/:id", departmentHandler.GetByID)
				departments.POST("", middleware.HROrAdmin(), departmentHandler.Create)
				departments.PUT("/:id", middleware.HROrAdmin(), departmentHandler.Update)
				departments.DELETE("/:id", middleware.AdminOnly(), departmentHandler.Delete)
			}

			// Positions
			positions := protected.Group("/positions")
			{
				positions.GET("", positionHandler.GetAll)
				positions.GET("/:id", positionHandler.GetByID)
				positions.POST("", middleware.HROrAdmin(), positionHandler.Create)
				positions.PUT("/:id", middleware.HROrAdmin(), positionHandler.Update)
				positions.DELETE("/:id", middleware.AdminOnly(), positionHandler.Delete)
			}

			// Employees
			employees := protected.Group("/employees")
			{
				employees.GET("", employeeHandler.GetAll)
				employees.GET("/export", middleware.HROrAdmin(), employeeHandler.Export)
				employees.GET("/:id", employeeHandler.GetByID)
				employees.POST("", middleware.HROrAdmin(), employeeHandler.Create)
				employees.PUT("/:id", middleware.HROrAdmin(), employeeHandler.Update)
				employees.DELETE("/:id", middleware.AdminOnly(), employeeHandler.Delete)
				employees.POST("/:id/documents", employeeHandler.UploadDocument)
				employees.GET("/:id/documents", employeeHandler.GetDocuments)
				employees.GET("/:id/history", employeeHandler.GetHistory)
			}

			// Attendance
			attendances := protected.Group("/attendances")
			{
				attendances.POST("/clock-in", attendanceHandler.ClockIn)
				attendances.POST("/clock-out", attendanceHandler.ClockOut)
				attendances.GET("", attendanceHandler.GetAll)
				attendances.GET("/summary", attendanceHandler.GetSummary)
				attendances.GET("/export", middleware.HROrAdmin(), attendanceHandler.Export)
				attendances.GET("/:id", attendanceHandler.GetByID)
				attendances.POST("/manual", middleware.HROrAdmin(), attendanceHandler.ManualEntry)
			}

			// Shifts
			shifts := protected.Group("/shifts")
			{
				// Shift types
				shifts.GET("/types", shiftHandler.GetAllTypes)
				shifts.POST("/types", middleware.HROrAdmin(), shiftHandler.CreateType)
				shifts.PUT("/types/:id", middleware.HROrAdmin(), shiftHandler.UpdateType)
				shifts.DELETE("/types/:id", middleware.AdminOnly(), shiftHandler.DeleteType)

				// Shift schedules
				shifts.GET("/schedules", shiftHandler.GetSchedules)
				shifts.POST("/schedules", middleware.ManagerOrAbove(), shiftHandler.CreateSchedule)
				shifts.PUT("/schedules/:id", middleware.ManagerOrAbove(), shiftHandler.UpdateSchedule)
				shifts.POST("/schedules/publish", middleware.ManagerOrAbove(), shiftHandler.PublishSchedules)
				shifts.GET("/calendar", shiftHandler.GetCalendar)

				// Shift swap
				shifts.POST("/swap-requests", shiftHandler.CreateSwapRequest)
				shifts.GET("/swap-requests", shiftHandler.GetSwapRequests)
				shifts.PUT("/swap-requests/:id/approve", middleware.ManagerOrAbove(), shiftHandler.ApproveSwapRequest)
				shifts.PUT("/swap-requests/:id/reject", middleware.ManagerOrAbove(), shiftHandler.RejectSwapRequest)
			}

			// Leave
			leaves := protected.Group("/leaves")
			{
				// Leave types
				leaves.GET("/types", leaveHandler.GetAllTypes)
				leaves.POST("/types", middleware.AdminOnly(), leaveHandler.CreateType)
				leaves.PUT("/types/:id", middleware.AdminOnly(), leaveHandler.UpdateType)

				// Leave quotas
				leaves.GET("/quotas", leaveHandler.GetQuotas)
				leaves.GET("/balance", leaveHandler.GetBalance)

				// Leave requests
				leaves.POST("/requests", leaveHandler.CreateRequest)
				leaves.GET("/requests", leaveHandler.GetRequests)
				leaves.GET("/requests/:id", leaveHandler.GetRequestByID)
				leaves.PUT("/requests/:id/approve", middleware.ManagerOrAbove(), leaveHandler.ApproveRequest)
				leaves.PUT("/requests/:id/reject", middleware.ManagerOrAbove(), leaveHandler.RejectRequest)
				leaves.DELETE("/requests/:id", leaveHandler.CancelRequest)

				// Leave calendar
				leaves.GET("/calendar", leaveHandler.GetCalendar)
			}

			// Overtime
			overtimes := protected.Group("/overtimes")
			{
				// Overtime policies
				overtimes.GET("/policies", overtimeHandler.GetAllPolicies)
				overtimes.POST("/policies", middleware.AdminOnly(), overtimeHandler.CreatePolicy)

				// Overtime requests
				overtimes.POST("/requests", overtimeHandler.CreateRequest)
				overtimes.GET("/requests", overtimeHandler.GetRequests)
				overtimes.GET("/requests/:id", overtimeHandler.GetRequestByID)
				overtimes.PUT("/requests/:id/approve", middleware.ManagerOrAbove(), overtimeHandler.ApproveRequest)
				overtimes.PUT("/requests/:id/reject", middleware.ManagerOrAbove(), overtimeHandler.RejectRequest)
				overtimes.POST("/requests/bulk-approve", middleware.ManagerOrAbove(), overtimeHandler.BulkApprove)

				// Overtime reports
				overtimes.GET("/reports", middleware.ManagerOrAbove(), overtimeHandler.GetReports)
			}

			// Notifications
			notifications := protected.Group("/notifications")
			{
				notifications.GET("", notificationHandler.GetAll)
				notifications.PUT("/:id/read", notificationHandler.MarkAsRead)
				notifications.PUT("/read-all", notificationHandler.MarkAllAsRead)
				notifications.DELETE("/:id", notificationHandler.Delete)
			}

			// Dashboard
			dashboard := protected.Group("/dashboard")
			{
				dashboard.GET("/hr", middleware.HROrAdmin(), handler.GetHRDashboard(employeeRepo, attendanceRepo, leaveRepo, overtimeRepo))
				dashboard.GET("/manager", middleware.ManagerOrAbove(), handler.GetManagerDashboard(employeeRepo, attendanceRepo, leaveRepo, overtimeRepo))
				dashboard.GET("/employee", handler.GetEmployeeDashboard(employeeRepo, attendanceRepo, leaveRepo))
			}
		}
	}

	// Serve uploaded files
	router.Static("/uploads", cfg.Upload.Dir)

	// Create upload directory if not exists
	if err := os.MkdirAll(cfg.Upload.Dir, 0755); err != nil {
		logger.Warn("Failed to create upload directory", "error", err)
	}

	// Start server
	addr := fmt.Sprintf(":%s", cfg.App.Port)
	logger.Info("Server starting", "address", addr)

	// Graceful shutdown
	go func() {
		if err := router.Run(addr); err != nil {
			logger.Fatal("Failed to start server", "error", err)
		}
	}()

	// Wait for interrupt signal
	quit := make(chan os.Signal, 1)
	signal.Notify(quit, syscall.SIGINT, syscall.SIGTERM)
	<-quit

	logger.Info("Shutting down server...")
}
