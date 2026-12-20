package main

import (
	"context"
	"log"
	"os"
	"os/signal"
	"path/filepath"
	"syscall"

	"edumatch/backend/internal/config"
	"edumatch/backend/internal/handlers"
	"edumatch/backend/internal/repositories"
	"edumatch/backend/internal/routes"
	"edumatch/backend/internal/services"
	"edumatch/backend/internal/telegrambot"
	"edumatch/backend/internal/ws"
)

func main() {
	ctx, stop := signal.NotifyContext(context.Background(), os.Interrupt, syscall.SIGTERM)
	defer stop()
	cfg := config.Load()

	if err := os.MkdirAll(filepath.Join(cfg.UploadDir, "avatars"), 0o755); err != nil {
		log.Fatalf("create upload directory: %v", err)
	}

	db, err := config.ConnectDatabase(cfg)
	if err != nil {
		log.Fatalf("connect database: %v", err)
	}

	if err := config.AutoMigrate(db); err != nil {
		log.Fatalf("run migrations: %v", err)
	}

	redisClient, err := config.ConnectRedis(ctx, cfg)
	if err != nil {
		log.Fatalf("connect redis: %v", err)
	}

	if redisClient != nil {
		log.Println("Redis connected.")
	}

	store := repositories.NewStore(db)

	if err := store.EnsureSkills(defaultSkills()); err != nil {
		log.Fatalf("initialize skill catalog: %v", err)
	}

	authService := services.NewAuthService(cfg, store, redisClient)
	userService := services.NewUserService(store)
	projectService := services.NewProjectService(store)
	applicationService := services.NewApplicationService(store)
	messageService := services.NewMessageService(store)
	dashboardService := services.NewDashboardService(store, projectService)
	teamBuilderService := services.NewTeamBuilderService(store)
	invitationService := services.NewInvitationService(store)
	peerReviewService := services.NewPeerReviewService(store)
	telegramService := services.NewTelegramService(store, cfg)
	if cfg.RunMode == "bot" {
		worker := telegrambot.New(cfg.TelegramBotToken, store, telegramService, invitationService)
		log.Println("EduMatch Telegram worker started")
		if err := worker.Run(ctx); err != nil {
			log.Fatal(err)
		}
		return
	}

	hub := ws.NewHub(authService, messageService, cfg.CorsOrigins)

	router := routes.NewRouter(cfg, routes.Handlers{
		Auth:          handlers.NewAuthHandler(authService),
		Users:         handlers.NewUserHandler(cfg, userService, store),
		Projects:      handlers.NewProjectHandler(projectService, messageService),
		Applications:  handlers.NewApplicationHandler(applicationService),
		Dashboard:     handlers.NewDashboardHandler(dashboardService),
		Notifications: handlers.NewNotificationHandler(store),
		Smart:         handlers.NewSmartHandler(store, teamBuilderService, invitationService, peerReviewService, telegramService),
		Hub:           hub,
		AuthService:   authService,
		Store:         store,
	})

	log.Printf("EduMatch API listening on :%s", cfg.Port)

	if err := router.Run(":" + cfg.Port); err != nil {
		log.Fatal(err)
	}
}

func defaultSkills() []string {
	return []string{
		"React",
		"Next.js",
		"TypeScript",
		"Node.js",
		"Go",
		"Gin",
		"Python",
		"Django",
		"Java",
		"Spring Boot",
		"C++",
		"C#",
		"PostgreSQL",
		"Redis",
		"Docker",
		"Kubernetes",
		"Figma",
		"UI/UX",
		"Machine Learning",
		"Data Science",
		"Mobile",
		"Flutter",
		"Firebase",
		"GraphQL",
	}
}
