package main

import (
	"context"
	"dns-cert-api/pkg/analysis"
	"dns-cert-api/pkg/database"
	"dns-cert-api/pkg/handler"
	"dns-cert-api/pkg/router"
	"log"
	"net/http"
	"os"

	"github.com/joho/godotenv"

)

func main() {
	if err := godotenv.Load(); err != nil {
		log.Printf("Erro ao carregar as variáveis de ambiente: %v", err)
	}

	mongoUri := os.Getenv("MONGO_URI")
	dbName := os.Getenv("MONGO_DATABASE")
	collectionName := os.Getenv("MONGO_COLLECTION")
	serverPort := os.Getenv("SERVER_PORT")


	// ---- INICIALIZAÇÃO DO BANCO DE DADOS E ID
	// 1. Camada de Banco de dados
	db, err := database.ConnectMongoDB(mongoUri, dbName)
	if err != nil {
		log.Fatalf("Erro ao conectar ao banco de dados: %v", err)
	}
	// Garante que a desconexão ocorra ao finalizar a aplicação
	defer db.Client().Disconnect(context.Background())
	log.Printf("Conectado ao banco de dados %s", dbName)
	// 2. Camada de Repositório (implementação concreta)
	analysisRepo := analysis.NewMongoRepository(db, collectionName)
	// 3. Camada de Serviço (implementação concreta)
	analysisService := analysis.NewService(analysisRepo)
	// 4. Camada de Controlador (implementação concreta)
	analysisHandler := handler.NewAnalysisHandler(analysisService)

	r :=router.SetupRouter(analysisHandler)
	
	log.Printf("Servidor iniciado e escutando na porta %s", serverPort)


	if err := http.ListenAndServe(serverPort, r); err != nil {
		log.Fatalf("Erro ao iniciar o servidor: %v", err)
	}

}
