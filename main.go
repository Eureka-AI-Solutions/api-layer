package main

import (
	"context"
	"flag"
	"log"
	"time"

	"github.com/dimmig/api/clients/gcs_client"
	"github.com/dimmig/api/clients/rabbitmq_client"
	"github.com/dimmig/api/config"
	"github.com/dimmig/api/config/migrations"
	"github.com/dimmig/api/handlers"
	"github.com/dimmig/api/middleware"
	"github.com/dimmig/api/models"
	"github.com/dimmig/api/repo"
	"github.com/dimmig/api/routes"
	"github.com/dimmig/api/services"
	"github.com/gin-contrib/cors"
	"github.com/gin-gonic/gin"
	"github.com/spf13/viper"
	"github.com/uptrace/bun/extra/bundebug"
)

func main() {
	ctx := context.Background()
	config.LoadConfig()
	db, err := config.GetDatabaseObject()
	if err != nil {
		panic(err)
	}

	if viper.GetBool("DB_DEBUG") {
		db = db.WithQueryHook(
			bundebug.NewQueryHook(bundebug.WithVerbose(true)),
		)
	}

	runMigrations := flag.Bool("run-migrations", false, "Run database migrations")
	flag.Parse()

	// register m2m rels
	db.RegisterModel((*models.MessageDocumentRel)(nil))

	if *runMigrations {
		migrator := migrations.NewUniversalMigrator(db)
		migrations.ConfigureQuizSchema(migrator)
		migrations.ConfigureChatSchema(migrator)

		err := migrator.MigrateAll(ctx,
			&models.User{},
			&models.Document{},
			&models.ChatSession{},
			&models.Message{},
			&models.SourceCitation{},
			&models.MessageDocumentRel{},
			&models.DocumentContent{},
			&models.Quiz{},
			&models.QuizQuestion{},
			&models.QuizAttempt{},
		)
		if err != nil {
			log.Fatalf("Failed to run migrations: %v", err)
		}

		log.Println("Starting service...")
	}

	bucketName := viper.GetString("GCS_BUCKET_NAME")
	gcsClient := gcs_client.NewGCSClient(ctx, bucketName)

	rabbitClient := rabbitmq_client.NewRabbitMQClient(ctx)

	userRepo := repo.NewUserRepo(db)
	documentsRepo := repo.NewDocumentsRepo(db)
	documentContentRepo := repo.NewDocumentContentRepo(db)
	chatSessionRepo := repo.NewChatSessionRepo(db)
	chatMessageRepo := repo.NewChatMessageRepo(db)
	sourceCitationRepo := repo.NewSourceCitationRepo(db)
	messageDocumentRelRepo := repo.NewMessageDocumentRelRepo(db)
	quizRepo := repo.NewQuizRepo(db)
	quizQuestionRepo := repo.NewQuizQuestionRepo(db)
	quizAttemptRepo := repo.NewQuizAttemptRepo(db)
	adminRepo := repo.NewAdminRepo(db)

	emailService := services.NewEmailService(viper.GetString("RESEND_API"))
	userService := services.NewUserService(userRepo)
	authService := services.NewAuthService(userRepo, emailService)
	documentsService := services.NewDocumentsService(db, documentsRepo, documentContentRepo, messageDocumentRelRepo, gcsClient, rabbitClient)
	chatSessionService := services.NewChatSessionService(db, chatSessionRepo, chatMessageRepo, messageDocumentRelRepo)
	chatMessageService := services.NewChatMessageService(db, chatMessageRepo, chatSessionRepo, sourceCitationRepo, documentsService, messageDocumentRelRepo, rabbitClient)
	sourceCitationService := services.NewSourceCitationService(sourceCitationRepo)
	quizService := services.NewQuizService(quizRepo, quizQuestionRepo, quizAttemptRepo, documentsRepo, rabbitClient)
	quizExportService := services.NewQuizExportService(quizRepo, documentsRepo, userService, emailService, viper.GetBool("QUIZ_EXPORT_EMAIL_RECIPIENTS_ENABLED"))
	adminService := services.NewAdminService(adminRepo)

	authHandler := handlers.NewAuthHandler(authService, userService)
	userHandler := handlers.NewUserHandler(userService)
	documentsHandler := handlers.NewDocumentsHandler(documentsService)
	models.SetGenerationModels(viper.GetString("GENERATION_MODELS"))
	chatSessionHandler := handlers.NewChatSessionHandler(chatSessionService, chatMessageService)
	quizHandler := handlers.NewQuizHandler(quizService)
	quizExportHandler := handlers.NewQuizExportHandler(quizExportService)
	serviceHandler := handlers.NewServiceHandler(chatMessageService, chatSessionService, sourceCitationService, documentsService, quizService)
	adminHandler := handlers.NewAdminHandler(adminService)

	r := gin.Default()
	r.Use(cors.New(cors.Config{
		AllowOrigins:     []string{config.FrontendURL()},
		AllowMethods:     []string{"GET", "POST", "PUT", "PATCH", "DELETE", "OPTIONS"},
		AllowHeaders:     []string{"Authorization", "Content-Type", "Accept-Encoding", "X-CSRF-Token", "Cache-Control", "X-Requested-With"},
		ExposeHeaders:    []string{"Content-Length"},
		AllowCredentials: true,
		MaxAge:           12 * time.Hour,
	}))

	r.GET("/health", func(c *gin.Context) {
		c.JSON(200, gin.H{"status": "ok"})
	})

	apiV1 := r.Group("/api/v1")
	routes.AuthRoutes(apiV1, authHandler)

	usersGroup := apiV1.Group("/users")
	usersGroup.Use(middleware.AuthMiddleware(userService))
	routes.UserRoutes(usersGroup, userHandler)

	documentsGroup := apiV1.Group("/documents")
	documentsGroup.Use(middleware.AuthMiddleware(userService))
	routes.DocumentRoutes(documentsGroup, documentsHandler)

	chatSessionsGroup := apiV1.Group("/chat")
	chatSessionsGroup.Use(middleware.AuthMiddleware(userService))
	routes.ChatSessionRoutes(chatSessionsGroup, chatSessionHandler)

	quizzesGroup := apiV1.Group("/quizzes")
	quizzesGroup.Use(middleware.AuthMiddleware(userService))
	routes.QuizRoutes(quizzesGroup, quizHandler, quizExportHandler)

	// Responses from AI service layer
	serviceGroup := apiV1.Group("/service")
	serviceGroup.Use(middleware.ServiceAuthMiddleware())
	routes.ServiceRoutes(serviceGroup, serviceHandler)

	adminGroup := apiV1.Group("/admin")
	adminGroup.Use(middleware.AuthMiddleware(userService), middleware.AdminMiddleware(userService))
	routes.AdminRoutes(adminGroup, adminHandler)

	r.Run(":8080")

	log.Println("API is running on port 8080")
}
