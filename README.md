# DNS & Certificate Analysis API

API para análise de registros DNS e certificados de segurança de um determinado domínio.

## Funcionalidades

- Analisa os registros DNS de um domínio.
- Analisa o certificado de segurança de um domínio.
- Analisa os cabeçalhos HTTP de um domínio.
- Armazena o histórico de análises em um banco de dados MongoDB.
- Fornece um endpoint para consultar o histórico de análises.

## Arquitetura do Projeto

A arquitetura do projeto segue uma abordagem em camadas, separando as responsabilidades para facilitar a manutenção e escalabilidade.

- `cmd/api/main.go`: É o ponto de entrada da aplicação. Ele é responsável por inicializar as dependências (como a conexão com o banco de dados e os serviços), configurar o roteador de requisições HTTP e iniciar o servidor.

- `pkg/`: Contém toda a lógica de negócio da aplicação, dividida em sub-pacotes:
    - `router`: Define as rotas da API e as associa aos seus respectivos `handlers`.
    - `handler`: Camada responsável por receber as requisições HTTP, validar os dados de entrada, chamar os serviços apropriados e retornar as respostas.
    - `analysis`: Contém a lógica de negócio principal para a análise de DNS, certificados e cabeçalhos HTTP.
    - `database`: Abstrai a comunicação com o banco de dados MongoDB, fornecendo métodos para criar, ler, atualizar e deletar registros.

- `configs/`: Armazena os arquivos de configuração da aplicação, como o `config.yaml`.

O fluxo de uma requisição é o seguinte:
1. A requisição chega a uma rota definida no pacote `router`.
2. O `router` direciona a requisição para o `handler` correspondente.
3. O `handler` processa a requisição, interage com o serviço de `analysis` para executar a lógica de negócio.
4. O serviço de `analysis` executa as análises de DNS, SSL e cabeçalhos HTTP em paralelo e utiliza o pacote `database` para persistir ou consultar dados.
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

## Testes

O projeto possui testes end-to-end que validam os principais fluxos da API. Para executar os testes localmente, siga os passos:

1.  **Crie um arquivo de ambiente para testes**:
    Na raiz do projeto, crie um arquivo chamado `.env.test` com a seguinte configuração, apontando para um banco de dados de teste:

    ```
    MONGO_URI=mongodb://localhost:27017
    MONGO_DATABASE=health_checker_test_db
    MONGO_COLLECTION=test_results
    SERVER_PORT=:8081
    ```

2.  **Inicie um container do MongoDB**:
    Se você não tiver um MongoDB rodando localmente, pode usar o Docker:
    ```bash
    docker run -d -p 27017:27017 --name mongo-test mongo:latest
    ```

3.  **Execute os testes**:
    Com o banco de dados de teste acessível, execute o seguinte comando na raiz do projeto:
    ```bash
    go test -v ./...
    ```

## Integração e Entrega Contínua (CI/CD)

O projeto utiliza GitHub Actions para automatizar os processos de teste, integração e entrega.

### Integração Contínua (CI)

O workflow de CI, definido em `.github/workflows/ci.yaml`, é acionado a cada `push` para qualquer branch do repositório. Ele executa os seguintes passos:
1.  **Configura o ambiente**: Inicia um container do MongoDB para ser usado nos testes.
2.  **Instala as dependências**: Executa `go mod tidy`.
3.  **Executa os testes**: Roda todos os testes end-to-end da aplicação.
4.  **Compila a aplicação**: Gera o binário da aplicação para garantir que o código está compilando corretamente.
5.  **Cria Pull Request (Opcional)**: Se o push não for para a branch `main`, um Pull Request é criado automaticamente para facilitar a revisão do código.

### Entrega Contínua (CD)

O workflow de CD, definido em `.github/workflows/docker.yaml`, é acionado quando um Pull Request é fechado e mesclado na branch `main`. Ele realiza os seguintes passos:
1.  **Login no Docker Hub**: Autentica no Docker Hub usando credenciais armazenadas em `secrets`.
2.  **Build e Push da Imagem**: Constrói uma nova imagem Docker da aplicação.
3.  **Publica a Imagem**: Envia a imagem para o Docker Hub com duas tags: `latest` e uma tag com a data atual (no formato `YYYYMMDD`).
