package main

import (
	sistema_locacao "GoFoundryX/backend/cmd"
	"context"
	"embed"
	"log"
	"os"

	"github.com/wailsapp/wails/v2"
	"github.com/wailsapp/wails/v2/pkg/options"
	"github.com/wailsapp/wails/v2/pkg/options/assetserver"
)

// 🔥 EMBED CORRETO
//
//go:embed all:frontend/dist
var assets embed.FS

func main() {
	// cria/abre log.txt
	file, err := os.OpenFile("log.txt", os.O_CREATE|os.O_WRONLY|os.O_APPEND, 0666)
	if err != nil {
		panic(err)
	}

	// manda tudo pro arquivo
	log.SetOutput(file)

	log.Println("[INFO] Iniciando aplicação...")

	log.Println("[INFO] Criando instância do app...")
	app := NewApp()

	log.Println("[INFO] Criando backend...")
	backend := sistema_locacao.New()

	log.Println("[INFO] Inicializando Wails...")
	err = wails.Run(&options.App{
		Title:            "Acire Auto",
		Width:            1024,
		Height:           768,
		WindowStartState: options.Maximised,
		AssetServer: &assetserver.Options{
			Assets: assets,
		},
		OnStartup: func(ctx context.Context) {
			log.Println("[INFO] OnStartup iniciado")

			log.Println("[INFO] Iniciando backend...")
			backend.Start()
			log.Println("[INFO] Backend iniciado")

			log.Println("[INFO] Iniciando app...")
			app.startup(ctx)
			log.Println("[INFO] App pronto")
		},
		OnShutdown: func(ctx context.Context) {
			log.Println("[INFO] Encerrando aplicação...")

			log.Println("[INFO] Fechando backend...")
			backend.Close()
			log.Println("[INFO] Backend encerrado")
		},
	})

	if err != nil {
		log.Println("[ERROR] Falha ao iniciar Wails:", err)
	} else {
		log.Println("[INFO] Aplicação encerrada com sucesso")
	}
}
