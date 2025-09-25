# DNS & Certificate Analysis API

API para análise de registros DNS e certificados de segurança de um determinado domínio.

## Funcionalidades

- Analisa os registros DNS de um domínio.
- Analisa o certificado de segurança de um domínio.
- Armazena o histórico de análises em um banco de dados MongoDB.
- Fornece um endpoint para consultar o histórico de análises.

## Endpoints da API

- `POST /api/v1/analyze`: Inicia uma nova análise para um domínio.
- `GET /api/v1/history/{target}`: Retorna o histórico de análises para um domínio.
- `GET /health`: Verifica o status da API.

## Como Começar

### Pré-requisitos

- Go 1.18 ou superior
- MongoDB

### Instalação

1. Clone o repositório:
   ```bash
   git clone https://github.com/your-username/dns-cert-api.git
   ```
2. Instale as dependências:
   ```bash
   go mod tidy
   ```
3. Configure as variáveis de ambiente (veja a seção de configuração).
4. Inicie o servidor:
   ```bash
   go run cmd/api/main.go
   ```

## Configuração

Crie um arquivo `.env` na raiz do projeto com as seguintes variáveis de ambiente:

```
MONGO_URI=<sua-uri-de-conexao-com-o-mongodb>
MONGO_DATABASE=<nome-do-banco-de-dados>
MONGO_COLLECTION=<nome-da-colecao>
SERVER_PORT=<porta-do-servidor>
```

## Como Usar

### Analisar um domínio

Envie uma requisição `POST` para `/api/v1/analyze` com o seguinte corpo:

```json
{
  "target": "example.com"
}
```

### Consultar o histórico de um domínio

Envie uma requisição `GET` para `/api/v1/history/example.com`.
