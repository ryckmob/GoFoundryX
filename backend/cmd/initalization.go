package cmd

import (
	"os"

	"github.com/gofiber/fiber/v2"
	"github.com/gofiber/fiber/v2/middleware/cors"
	"go.uber.org/zap"
	"go.uber.org/zap/zapcore"

	"GoFoundryX/backend/database"
	httpRoutes "GoFoundryX/backend/internal/http"
)

type Server struct {
	app    *fiber.App
	logger *zap.Logger
}

func New() *Server {
	logFile, err := os.OpenFile("startup.log", os.O_CREATE|os.O_WRONLY|os.O_TRUNC, 0644)
	if err != nil {
		panic(err)
	}

	encoderConfig := zap.NewProductionEncoderConfig()
	encoderConfig.TimeKey = "timestamp"

	core := zapcore.NewCore(
		zapcore.NewJSONEncoder(encoderConfig),
		zapcore.AddSync(logFile),
		zap.InfoLevel,
	)

	logger := zap.New(core)

	app := fiber.New()

	app.Use(cors.New(cors.Config{
		AllowOrigins: "*",
		AllowHeaders: "Origin, Content-Type, Accept",
		AllowMethods: "*",
	}))

	if err := database.Connect(); err != nil {
		logger.Error("erro ao conectar no banco", zap.Error(err))
		panic(err)
	}

	httpRoutes.RegisterAll(app)

	return &Server{
		app:    app,
		logger: logger,
	}
}

func (s *Server) Start() {
	go func() {
		if err := s.app.Listen(":8000"); err != nil {
			s.logger.Error("erro ao subir servidor", zap.Error(err))
		}
	}()
}

func (s *Server) Close() {
	if err := database.DB.Close(); err != nil {
		s.logger.Error("erro ao fechar banco", zap.Error(err))
	}

	if err := s.app.Shutdown(); err != nil {
		s.logger.Error("erro ao desligar servidor", zap.Error(err))
	}

	s.logger.Sync()
}
