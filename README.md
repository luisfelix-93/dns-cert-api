# DNS & Certificate Analysis API

API para análise de registros DNS e certificados de segurança de um determinado domínio.

## Funcionalidades

- Analisa os registros DNS de um domínio.
- Analisa o certificado de segurança de um domínio.
- Armazena o histórico de análises em um banco de dados MongoDB.
- Fornece um endpoint para consultar o histórico de análises.

## Arquitetura do Projeto

A arquitetura do projeto segue uma abordagem em camadas, separando as responsabilidades para facilitar a manutenção e escalabilidade.

- `cmd/api/main.go`: É o ponto de entrada da aplicação. Ele é responsável por inicializar as dependências (como a conexão com o banco de dados e os serviços), configurar o roteador de requisições HTTP e iniciar o servidor.

- `pkg/`: Contém toda a lógica de negócio da aplicação, dividida em sub-pacotes:
    - `router`: Define as rotas da API e as associa aos seus respectivos `handlers`.
    - `handler`: Camada responsável por receber as requisições HTTP, validar os dados de entrada, chamar os serviços apropriados e retornar as respostas.
    - `analysis`: Contém a lógica de negócio principal para a análise de DNS e certificados.
    - `database`: Abstrai a comunicação com o banco de dados MongoDB, fornecendo métodos para criar, ler, atualizar e deletar registros.

- `configs/`: Armazena os arquivos de configuração da aplicação, como o `config.yaml`.

O fluxo de uma requisição é o seguinte:
1. A requisição chega a uma rota definida no pacote `router`.
2. O `router` direciona a requisição para o `handler` correspondente.
3. O `handler` processa a requisição, interage com o serviço de `analysis` para executar a lógica de negócio.
4. O serviço de `analysis` utiliza o pacote `database` para persistir ou consultar dados.
5. O `handler` formula a resposta e a envia de volta ao cliente.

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

## Executando com Docker

Para construir e executar a aplicação com Docker, siga os passos abaixo:

1.  **Construa a imagem Docker:**

    ```bash
    docker build -t dns-cert-api .
    ```

2.  **Execute o container:**

    Certifique-se de ter o arquivo `.env` configurado conforme a seção de configuração.

    ```bash
    docker run --env-file .env -p 8080:8080 dns-cert-api
    ```

    A flag `-p 8080:8080` mapeia a porta 8080 do seu host para a porta 8080 do container, que é a porta exposta pela aplicação. Se você configurou uma `SERVER_PORT` diferente no seu `.env`, ajuste o mapeamento da porta.
