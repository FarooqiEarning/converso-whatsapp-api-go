package main

import (
	"context"
	"database/sql"
	"flag"
	"fmt"
	"log"
	"net/http"
	"os"
	"os/signal"
	"path/filepath"
	"strings"
	"syscall"
	"time"

	"github.com/gin-gonic/gin"
	"github.com/gomessguii/logger"
	"github.com/joho/godotenv"
	"go.mau.fi/whatsmeow"
	"gorm.io/gorm"
	_ "modernc.org/sqlite"

	call_handler "github.com/FarooqiEarning/converso-whatsapp-api-go/pkg/call/handler"
	call_service "github.com/FarooqiEarning/converso-whatsapp-api-go/pkg/call/service"
	chat_handler "github.com/FarooqiEarning/converso-whatsapp-api-go/pkg/chat/handler"
	chat_service "github.com/FarooqiEarning/converso-whatsapp-api-go/pkg/chat/service"
	community_handler "github.com/FarooqiEarning/converso-whatsapp-api-go/pkg/community/handler"
	community_service "github.com/FarooqiEarning/converso-whatsapp-api-go/pkg/community/service"
	config "github.com/FarooqiEarning/converso-whatsapp-api-go/pkg/config"
	producer_interfaces "github.com/FarooqiEarning/converso-whatsapp-api-go/pkg/events/interfaces"
	nats_producer "github.com/FarooqiEarning/converso-whatsapp-api-go/pkg/events/nats"
	rabbitmq_producer "github.com/FarooqiEarning/converso-whatsapp-api-go/pkg/events/rabbitmq"
	webhook_producer "github.com/FarooqiEarning/converso-whatsapp-api-go/pkg/events/webhook"
	websocket_producer "github.com/FarooqiEarning/converso-whatsapp-api-go/pkg/events/websocket"
	group_handler "github.com/FarooqiEarning/converso-whatsapp-api-go/pkg/group/handler"
	group_service "github.com/FarooqiEarning/converso-whatsapp-api-go/pkg/group/service"
	instance_handler "github.com/FarooqiEarning/converso-whatsapp-api-go/pkg/instance/handler"
	instance_model "github.com/FarooqiEarning/converso-whatsapp-api-go/pkg/instance/model"
	instance_repository "github.com/FarooqiEarning/converso-whatsapp-api-go/pkg/instance/repository"
	instance_service "github.com/FarooqiEarning/converso-whatsapp-api-go/pkg/instance/service"
	label_handler "github.com/FarooqiEarning/converso-whatsapp-api-go/pkg/label/handler"
	label_model "github.com/FarooqiEarning/converso-whatsapp-api-go/pkg/label/model"
	label_repository "github.com/FarooqiEarning/converso-whatsapp-api-go/pkg/label/repository"
	label_service "github.com/FarooqiEarning/converso-whatsapp-api-go/pkg/label/service"
	logger_wrapper "github.com/FarooqiEarning/converso-whatsapp-api-go/pkg/logger"
	message_handler "github.com/FarooqiEarning/converso-whatsapp-api-go/pkg/message/handler"
	message_model "github.com/FarooqiEarning/converso-whatsapp-api-go/pkg/message/model"
	message_repository "github.com/FarooqiEarning/converso-whatsapp-api-go/pkg/message/repository"
	message_service "github.com/FarooqiEarning/converso-whatsapp-api-go/pkg/message/service"
	auth_middleware "github.com/FarooqiEarning/converso-whatsapp-api-go/pkg/middleware"
	newsletter_handler "github.com/FarooqiEarning/converso-whatsapp-api-go/pkg/newsletter/handler"
	newsletter_service "github.com/FarooqiEarning/converso-whatsapp-api-go/pkg/newsletter/service"
	passkey_handler "github.com/FarooqiEarning/converso-whatsapp-api-go/pkg/passkey/handler"
	poll_handler "github.com/FarooqiEarning/converso-whatsapp-api-go/pkg/poll/handler"
	routes "github.com/FarooqiEarning/converso-whatsapp-api-go/pkg/routes"
	send_handler "github.com/FarooqiEarning/converso-whatsapp-api-go/pkg/sendMessage/handler"
	send_service "github.com/FarooqiEarning/converso-whatsapp-api-go/pkg/sendMessage/service"
	server_handler "github.com/FarooqiEarning/converso-whatsapp-api-go/pkg/server/handler"
	storage_interfaces "github.com/FarooqiEarning/converso-whatsapp-api-go/pkg/storage/interfaces"
	minio_storage "github.com/FarooqiEarning/converso-whatsapp-api-go/pkg/storage/minio"
	user_handler "github.com/FarooqiEarning/converso-whatsapp-api-go/pkg/user/handler"
	user_service "github.com/FarooqiEarning/converso-whatsapp-api-go/pkg/user/service"
	whatsmeow_service "github.com/FarooqiEarning/converso-whatsapp-api-go/pkg/whatsmeow/service"
	amqp "github.com/rabbitmq/amqp091-go"
)

var devMode = flag.Bool("dev", false, "Enable development mode")

var version = "0.0.0"

func init() {
	// ldflags -X main.version= sets this at compile time.
	// If not set (or still default), try reading from VERSION file.
	if version == "0.0.0" {
		if v, err := os.ReadFile("VERSION"); err == nil {
			if trimmed := strings.TrimSpace(string(v)); trimmed != "" {
				version = trimmed
			}
		}
	}
}

func setupRouter(db *gorm.DB, authDB *sql.DB, sqliteDB *sql.DB, config *config.Config, conn *amqp.Connection, exPath string) *gin.Engine {
	killChannel := make(map[string](chan bool))
	clientPointer := make(map[string]*whatsmeow.Client)

	loggerWrapper := logger_wrapper.NewLoggerManager(config)

	var rabbitmqProducer producer_interfaces.Producer
	if conn != nil {
		logger.LogInfo("RabbitMQ enabled")
		rabbitmqProducer = rabbitmq_producer.NewRabbitMQProducer(
			conn,
			config.AmqpGlobalEnabled,
			config.AmqpGlobalEvents,
			config.AmqpSpecificEvents,
			config.AmqpUrl,
			loggerWrapper,
		)
	} else {
		// Even if initial connection failed, pass the URL so reconnection can work
		rabbitmqProducer = rabbitmq_producer.NewRabbitMQProducer(
			nil,
			config.AmqpGlobalEnabled,
			config.AmqpGlobalEvents,
			config.AmqpSpecificEvents,
			config.AmqpUrl, // Keep the URL for reconnection attempts
			loggerWrapper,
		)
	}

	var natsProducer producer_interfaces.Producer
	if config.NatsUrl != "" {
		logger.LogInfo("NATS enabled")
		natsProducer = nats_producer.NewNatsProducer(
			config.NatsUrl,
			config.NatsGlobalEnabled,
			config.NatsGlobalEvents,
			loggerWrapper,
		)
	} else {
		natsProducer = nats_producer.NewNatsProducer(
			"",
			false,
			nil,
			loggerWrapper,
		)
	}

	webhookProducer := webhook_producer.NewWebhookProducer(config.WebhookUrl, loggerWrapper)
	websocketProducer := websocket_producer.NewWebsocketProducer(loggerWrapper)

	// Cria filas globais se o RabbitMQ global estiver habilitado
	if config.AmqpGlobalEnabled && conn != nil {
		logger.LogInfo("Creating global RabbitMQ queues...")
		if err := rabbitmqProducer.CreateGlobalQueues(); err != nil {
			logger.LogError("Failed to create global RabbitMQ queues: %v", err)
		} else {
			logger.LogInfo("Global RabbitMQ queues created successfully")
		}
	}

	var mediaStorage storage_interfaces.MediaStorage
	var err error
	if config.MinioEnabled {
		mediaStorage, err = minio_storage.NewMinioMediaStorage(
			config.MinioEndpoint,
			config.MinioAccessKey,
			config.MinioSecretKey,
			config.MinioBucket,
			config.MinioRegion,
			config.MinioUseSSL,
		)
		if err != nil {
			log.Fatal(err)
		}
	}

	instanceRepository := instance_repository.NewInstanceRepository(db)
	messageRepository := message_repository.NewMessageRepository(db)
	labelRepository := label_repository.NewLabelRepository(db)

	whatsmeowService := whatsmeow_service.NewWhatsmeowService(
		instanceRepository,
		authDB,
		message_repository.NewMessageRepository(db),
		labelRepository,
		config,
		killChannel,
		clientPointer,
		rabbitmqProducer,
		webhookProducer,
		websocketProducer,
		sqliteDB,
		exPath,
		mediaStorage,
		natsProducer,
		loggerWrapper,
	)
	instanceService := instance_service.NewInstanceService(
		instanceRepository,
		killChannel,
		clientPointer,
		whatsmeowService,
		config,
		loggerWrapper,
	)
	sendMessageService := send_service.NewSendService(clientPointer, whatsmeowService, config, loggerWrapper)
	userService := user_service.NewUserService(clientPointer, whatsmeowService, loggerWrapper)
	messageService := message_service.NewMessageService(clientPointer, messageRepository, whatsmeowService, loggerWrapper)
	chatService := chat_service.NewChatService(clientPointer, whatsmeowService, loggerWrapper)
	groupService := group_service.NewGroupService(clientPointer, whatsmeowService, loggerWrapper)
	callService := call_service.NewCallService(clientPointer, whatsmeowService, loggerWrapper)
	communityService := community_service.NewCommunityService(clientPointer, whatsmeowService, loggerWrapper)
	labelService := label_service.NewLabelService(clientPointer, whatsmeowService, labelRepository, loggerWrapper)
	newsletterService := newsletter_service.NewNewsletterService(clientPointer, whatsmeowService, loggerWrapper)

	// PollHandler uses PollService already initialized in whatsmeowService (avoids double initialization)
	pollHandler := poll_handler.NewPollHandler(whatsmeowService.GetPollService(), loggerWrapper)

	r := gin.Default()

	// CORS middleware — must be before everything else
	r.Use(func(c *gin.Context) {
		c.Writer.Header().Set("Access-Control-Allow-Origin", "*")
		c.Writer.Header().Set("Access-Control-Allow-Credentials", "true")
		c.Writer.Header().Set("Access-Control-Allow-Methods", "GET, POST, PUT, PATCH, DELETE, OPTIONS")
		c.Writer.Header().Set("Access-Control-Allow-Headers", "Origin, Content-Type, Content-Length, Accept-Encoding, X-CSRF-Token, Authorization, Accept, Cache-Control, X-Requested-With, apikey, ApiKey")
		c.Writer.Header().Set("Access-Control-Expose-Headers", "Content-Length")
		if c.Request.Method == "OPTIONS" {
			c.AbortWithStatus(200)
			return
		}
		c.Next()
	})

	// ──────────────────────────────────────────────────────────────────
	// Manager frontend compatibility shims — /license/*
	//
	// The bundled Manager UI calls these endpoints on startup to gate
	// the login flow. Since the license system has been removed, we
	// return static responses that tell the frontend the application is
	// always "active" so it proceeds directly to normal API-key login.
	// ──────────────────────────────────────────────────────────────────
	lic := r.Group("/license")
	{
		// GET /license/status — frontend polls this first; "active" skips registration.
		lic.GET("/status", func(c *gin.Context) {
			c.JSON(http.StatusOK, gin.H{"status": "active"})
		})

		// GET /license/register — only reached when status isn't "active"; return
		// an empty register_url so the frontend shows an error instead of redirecting.
		lic.GET("/register", func(c *gin.Context) {
			c.JSON(http.StatusOK, gin.H{
				"status":       "active",
				"message":      "License not required",
				"register_url": "",
			})
		})

		// GET /license/activate — callback page after registration; always succeeds.
		lic.GET("/activate", func(c *gin.Context) {
			c.JSON(http.StatusOK, gin.H{
				"status":  "active",
				"message": "License not required",
			})
		})
	}

	// Passkey ceremony routes — PUBLIC (called by the browser extension from the
	// web.whatsapp.com origin, gated only by an opaque ephemeral token).
	passkey_handler.RegisterRoutes(r, whatsmeowService)

	routes.NewRouter(
		auth_middleware.NewMiddleware(config, instanceService),
		instance_handler.NewInstanceHandler(instanceService, config),
		user_handler.NewUserHandler(userService),
		send_handler.NewSendHandler(sendMessageService),
		message_handler.NewMessageHandler(messageService),
		chat_handler.NewChatHandler(chatService),
		group_handler.NewGroupHandler(groupService),
		call_handler.NewCallHandler(callService),
		community_handler.NewCommunityHandler(communityService),
		label_handler.NewLabelHandler(labelService),
		newsletter_handler.NewNewsletterHandler(newsletterService),
		pollHandler,
		server_handler.NewServerHandler(),
	).AssignRoutes(r)

	if config.ConnectOnStartup {
		go whatsmeowService.ConnectOnStartup(config.ClientName)
	}

	r.GET("/ws", func(c *gin.Context) {
		token := c.Query("token")
		instanceId := c.Query("instanceId")

		if token != config.GlobalApiKey {
			logger.LogError("Invalid token: %s", token)
			c.JSON(http.StatusUnauthorized, gin.H{"error": "Invalid token"})
			return
		}

		websocket_producer.ServeWs(c.Writer, c.Request, instanceId, websocketProducer)
	})

	return r
}

func migrate(db *gorm.DB) {
	err := db.AutoMigrate(&instance_model.Instance{}, &message_model.Message{}, &label_model.Label{})

	if err != nil {
		log.Fatal(err)
	}
}

func initAuthDB(config *config.Config) (*sql.DB, string, error) {
	if config.PostgresAuthDB != "" {
		return nil, "", nil
	}

	ex, err := os.Executable()
	if err != nil {
		panic(err)
	}
	exPath := filepath.Dir(ex)

	dbDirectory := exPath + "/dbdata"
	_, err = os.Stat(dbDirectory)
	if os.IsNotExist(err) {
		errDir := os.MkdirAll(dbDirectory, 0751)
		if errDir != nil {
			panic("Could not create dbdata directory")
		}
	}

	db, err := sql.Open("sqlite", exPath+"/dbdata/users.db?_pragma=foreign_keys(1)&_busy_timeout=3000")
	if err != nil {
		return nil, "", err
	}

	return db, exPath, nil
}

func initPostgresAuthDB(config *config.Config) (*sql.DB, error) {
	if config.PostgresAuthDB == "" {
		return nil, nil
	}

	if err := config.EnsureDBExists(config.PostgresAuthDB); err != nil {
		logger.LogWarn("Auto-setup auth DB failed (will try connecting anyway): %v", err)
	}

	db, err := sql.Open("postgres", config.PostgresAuthDB)
	if err != nil {
		return nil, fmt.Errorf("error connecting to AUTH PostgreSQL: %v", err)
	}

	// Configure connection pooling to avoid unclosed idle connections
	db.SetMaxOpenConns(25)                 // Maximum 25 connections open simultaneously
	db.SetMaxIdleConns(5)                  // Maximum 5 idle connections in the pool
	db.SetConnMaxLifetime(5 * time.Minute) // Reconnect after 5 minutes to avoid timeouts
	db.SetConnMaxIdleTime(1 * time.Minute) // Close idle connections after 1 minute

	err = db.Ping()
	if err != nil {
		return nil, fmt.Errorf("error pinging AUTH PostgreSQL: %v", err)
	}

	logger.LogInfo("Connected to AUTH PostgreSQL with pool configured")
	return db, nil
}

// @title Converso Whatsapp Api GO
// @version 1.0
// @description Converso Whatsapp Api GO - whatsmeow
func main() {
	flag.Parse()
	if *devMode {
		err := godotenv.Load(".env")
		if err != nil {
			log.Fatal(err)
		}
	}

	cfg := config.Load()

	logger.LogInfo("Starting Converso Whatsapp Api GO version %s", version)

	db, err := cfg.CreateUsersDB()
	if err != nil {
		log.Fatal(err)
	}

	// Initialize PostgreSQL AUTH
	authDB, err := initPostgresAuthDB(cfg)
	if err != nil {
		log.Fatal(err)
	}
	if authDB != nil {
		defer authDB.Close()
	}

	// Maintain SQLite initialization
	sqliteDB, exPath, err := initAuthDB(cfg)
	if err != nil {
		log.Fatal(err)
	}
	if sqliteDB != nil {
		defer sqliteDB.Close()
	}

	migrate(db)

	var conn *amqp.Connection

	if cfg.AmqpUrl != "" {
		logger.LogInfo("Attempting to connect to RabbitMQ...")

		// Create connection with heartbeat to prevent timeouts
		amqpConfig := amqp.Config{
			Heartbeat: 30 * time.Second, // Send heartbeat every 30 seconds
			Locale:    "en_US",
		}

		conn, err = amqp.DialConfig(cfg.AmqpUrl, amqpConfig)
		if err != nil {
			logger.LogError("Failed to connect to RabbitMQ, err: %v", err)
			logger.LogInfo("RabbitMQ producer will be created with reconnection capability")
		} else {
			logger.LogInfo("Successfully connected to RabbitMQ with heartbeat enabled")
			defer func(conn *amqp.Connection) {
				err := conn.Close()
				if err != nil {
					logger.LogError("Failed to close RabbitMQ connection, err: %v", err)
				}
			}(conn)
		}
	} else {
		logger.LogInfo("RabbitMQ URL not configured, skipping RabbitMQ connection")
	}

	r := setupRouter(db, authDB, sqliteDB, cfg, conn, exPath)

	srv := &http.Server{
		Addr:    ":" + os.Getenv("SERVER_PORT"),
		Handler: r,
	}

	quit := make(chan os.Signal, 1)
	signal.Notify(quit, syscall.SIGINT, syscall.SIGTERM)

	go func() {
		logger.LogInfo("Starting server on port %s", os.Getenv("SERVER_PORT"))
		if err := srv.ListenAndServe(); err != nil && err != http.ErrServerClosed {
			log.Fatalf("server error: %v", err)
		}
	}()

	<-quit
	logger.LogInfo("[SHUTDOWN] Signal received, shutting down...")

	shutdownCtx, shutdownCancel := context.WithTimeout(context.Background(), 10*time.Second)
	defer shutdownCancel()

	if err := srv.Shutdown(shutdownCtx); err != nil {
		logger.LogError("[SHUTDOWN] Server forced to shutdown: %v", err)
	}

	logger.LogInfo("[SHUTDOWN] Server exited")
}
