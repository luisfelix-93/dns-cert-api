package main

import (
	"log"
	"bytes"
	"context"
	"encoding/json"
	"dns-cert-api/pkg/analysis"
	"dns-cert-api/pkg/database"
	"dns-cert-api/pkg/handler"
	"dns-cert-api/pkg/router"
	"net/http"
	"net/http/httptest"
	"os"
	"testing"

	"github.com/joho/godotenv"
	"go.mongodb.org/mongo-driver/mongo"
)

var app App // Uma struct para guardar nossas dependências da aplicação
var testDB *mongo.Database

// App struct para manter as dependências da aplicação para os testes
type App struct {
	server *httptest.Server
	router http.Handler
	db     *mongo.Database
}

// TestMain é uma função especial que roda ANTES de todos os testes neste pacote.
// É o lugar perfeito para configurar nosso ambiente de teste.
func TestMain(m *testing.M) {
	// Carrega as variáveis do nosso arquivo .env.test
	if err := godotenv.Load("../../.env.test"); err != nil {
		log.Printf("Erro ao carregar o arquivo .env.test: %v", err)
	}

	// Conecta ao banco de dados de TESTE
	db, err := database.ConnectMongoDB(os.Getenv("MONGO_URI"), os.Getenv("MONGO_DATABASE"))
	if err != nil {
		log.Printf("Não foi possível conectar ao banco de dados de teste: %v", err)
	}
	testDB = db // Guarda a referência para limparmos a coleção

	// --- INJEÇÃO DE DEPENDÊNCIAS (igual ao main.go, mas para o teste) ---
	repo := analysis.NewMongoRepository(db, os.Getenv("MONGO_COLLECTION"))
	service := analysis.NewService(repo)
	handler := handler.NewAnalysisHandler(service)
	router := router.SetupRouter(handler)

	// Inicia um servidor de teste em memória
	server := httptest.NewServer(router)

	// Monta nossa struct App
	app = App{
		server: server,
		router: router,
		db:     db,
	}

	// Roda todos os testes
	code := m.Run()

	// Limpeza após os testes
	server.Close()
	db.Client().Disconnect(context.Background())

	os.Exit(code)
}

// clearCollection é uma função auxiliar para limpar nossa coleção antes de cada teste
func clearCollection() {
	if err := testDB.Collection(os.Getenv("MONGO_COLLECTION")).Drop(context.Background()); err != nil {
		// Ignoramos o erro se a coleção não existir, o que é normal na primeira execução
		if err.Error() != "ns not found" {
			log.Fatalf("Erro ao limpar a coleção de teste: %v", err)
		}
	}
}

// --- AGORA, OS TESTES DOS ENDPOINTS ---

func TestAnalyzeEndpoint(t *testing.T) {
	clearCollection() // Limpa o banco antes do teste

	t.Run("Deve criar uma nova análise com sucesso", func(t *testing.T) {
		payload := []byte(`{"target": "google.com"}`)

		req, _ := http.NewRequest("POST", app.server.URL+"/api/v1/analyze", bytes.NewBuffer(payload))
		req.Header.Set("Content-Type", "application/json")

		client := &http.Client{}
		res, err := client.Do(req)
		if err != nil {
			t.Fatalf("Erro ao fazer a requisição: %v", err)
		}
		defer res.Body.Close()

		// Verifica o status code
		if res.StatusCode != http.StatusOK {
			t.Errorf("Esperava status code 200, mas recebeu %d", res.StatusCode)
		}

		// Verifica o corpo da resposta
		var result analysis.AnalysisResult
		if err := json.NewDecoder(res.Body).Decode(&result); err != nil {
			t.Fatalf("Erro ao decodificar a resposta JSON: %v", err)
		}

		if result.Target != "google.com" {
			t.Errorf("Esperava target 'google.com', mas recebeu '%s'", result.Target)
		}
		if result.ID.String() == "00000000-0000-0000-0000-000000000000" {
			t.Error("Esperava um ID de UUID, mas recebeu nil")
		}
	})

	t.Run("Deve retornar erro 400 para requisição sem target", func(t *testing.T) {
		payload := []byte(`{}`)

		req, _ := http.NewRequest("POST", app.server.URL+"/api/v1/analyze", bytes.NewBuffer(payload))
		req.Header.Set("Content-Type", "application/json")

		client := &http.Client{}
		res, err := client.Do(req)
		if err != nil {
			t.Fatalf("Erro ao fazer a requisição: %v", err)
		}
		defer res.Body.Close()

		if res.StatusCode != http.StatusBadRequest {
			t.Errorf("Esperava status code 400, mas recebeu %d", res.StatusCode)
		}
	})
}

func TestHistoryAndByIDEndpoints(t *testing.T) {
	clearCollection()

	// 1. Primeiro, cria um registro para podermos buscar
	payload := []byte(`{"target": "cloudflare.com"}`)
	req, _ := http.NewRequest("POST", app.server.URL+"/api/v1/analyze", bytes.NewBuffer(payload))
	req.Header.Set("Content-Type", "application/json")
	client := &http.Client{}
	res, _ := client.Do(req)

	var createdResult analysis.AnalysisResult
	json.NewDecoder(res.Body).Decode(&createdResult)
	res.Body.Close()

	t.Run("Deve buscar o histórico de um target", func(t *testing.T) {
		req, _ := http.NewRequest("GET", app.server.URL+"/api/v1/history/cloudflare.com", nil)
		res, err := client.Do(req)
		if err != nil {
			t.Fatalf("Erro ao fazer a requisição: %v", err)
		}
		defer res.Body.Close()

		if res.StatusCode != http.StatusOK {
			t.Errorf("Esperava status 200, mas recebeu %d", res.StatusCode)
		}

		var historyResults []*analysis.AnalysisResult
		json.NewDecoder(res.Body).Decode(&historyResults)

		if len(historyResults) != 1 {
			t.Errorf("Esperava 1 resultado no histórico, mas recebeu %d", len(historyResults))
		}
		if historyResults[0].Target != "cloudflare.com" {
			t.Errorf("Target incorreto no histórico")
		}
	})

	t.Run("Deve buscar uma análise pelo seu ID", func(t *testing.T) {
		req, _ := http.NewRequest("GET", app.server.URL+"/api/v1/analysis/"+createdResult.ID.String(), nil)
		res, err := client.Do(req)
		if err != nil {
			t.Fatalf("Erro ao fazer a requisição: %v", err)
		}
		defer res.Body.Close()

		if res.StatusCode != http.StatusOK {
			t.Errorf("Esperava status 200, mas recebeu %d", res.StatusCode)
		}

		var foundResult analysis.AnalysisResult
		json.NewDecoder(res.Body).Decode(&foundResult)

		if foundResult.ID != createdResult.ID {
			t.Errorf("ID retornado é diferente do esperado")
		}
	})

	t.Run("Deve retornar 404 para um ID que não existe", func(t *testing.T) {
		req, _ := http.NewRequest("GET", app.server.URL+"/api/v1/analysis/00000000-0000-0000-0000-000000000000", nil)
		res, err := client.Do(req)
		if err != nil {
			t.Fatalf("Erro ao fazer a requisição: %v", err)
		}
		defer res.Body.Close()

		if res.StatusCode != http.StatusNotFound {
			t.Errorf("Esperava status 404, mas recebeu %d", res.StatusCode)
		}
	})
}