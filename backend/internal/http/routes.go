package http

// ================================= AVISO =================================
// Arquivo responsável por registrar todas as rotas dos módulos do projeto.
// Importe aqui os apps que possuem rotas a serem expostas e registre-os
// no método RegisterAll.
// ================================= AVISO =================================

import (
	"GoFoundryX/backend/internal/apps/auth"

	"github.com/gofiber/fiber/v2"
)

func RegisterAll(app *fiber.App) {
	// Para cada app importado, chame RegisterRoutes passando o app do Fiber.
	// Exemplo:
	auth.RegisterRoutes(app)
}
