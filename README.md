# 🛒 API de Gerenciamento de Loja

Esta é uma API REST desenvolvida em **Go (Golang)** para o gerenciamento de clientes, produtos e pedidos de uma loja. O projeto segue uma arquitetura limpa em camadas (Clean Architecture) utilizando apenas a biblioteca padrão do Go para roteamento (a partir do Go 1.22+) e o driver nativo `pgxpool` para persistência no PostgreSQL.

---

## 🏗️ Estrutura do Projeto

O código está estruturado em camadas bem definidas para garantir a separação de responsabilidades:

*   **`cmd/`**: Ponto de entrada da aplicação.
    *   `api/main.go`: Inicialização do servidor HTTP, conexão com o banco e injeção de dependências.
    *   `seed/main.go`: Script para resetar e popular o banco com dados de teste.
*   **`database/`**: Configuração do pool de conexões com o PostgreSQL (`pgxpool`).
*   **`migrations/`**: Arquivos SQL de migração para criação das tabelas.
*   **`model/`**: Definições das entidades de domínio, interfaces dos repositórios e erros de domínio.
*   **`repository/`**: Implementação das consultas SQL no banco de dados (acesso direto e transacional).
*   **`services/`**: Camada onde residem todas as regras de negócio e validações da aplicação.
*   **`controllers/`**: Manipuladores de requisições HTTP (handlers), parsing de JSON, paginação e mapeamento de erros de negócio para status HTTP apropriados.
*   **`routes/`**: Definição e registro de caminhos (endpoints) HTTP.
*   **`docs/`**: Arquivos de documentação gerados pelo Swaggo (Swagger UI).

---

## 🚀 Como Executar o Projeto

### Pré-requisitos
*   **Go** instalado (versão 1.22 ou superior)
*   **Docker** e **Docker Compose** instalados

### Passo a Passo

1.  **Subir o Banco de Dados (PostgreSQL):**
    Na raiz do projeto, inicie o container do banco:
    ```bash
    docker-compose up -d
    ```

2.  **Executar o Script de Seed:**
    Antes de testar, rode o script de seed para limpar o banco e inserir dados mockados (2 clientes padrão e 25 produtos):
    ```bash
    go run cmd/seed/main.go
    ```

3.  **Iniciar a API:**
    Rode a aplicação:
    ```bash
    go run cmd/api/main.go
    ```
    A API estará ativa em `http://localhost:8080`.

4.  **Acessar a Documentação Interativa (Swagger):**
    Com o servidor rodando, abra o link no seu navegador:
    👉 **[http://localhost:8080/swagger/index.html](http://localhost:8080/swagger/index.html)**

---

## 🧪 Casos de Teste (Cenários para Validação)

Como o banco gera IDs em formato UUID aleatórios, utilize o roteiro abaixo para simular casos de sucesso e de falha utilizando comandos `curl` no terminal.

### 👤 1. Clientes (Cadastro e Validação)

#### Caso de Sucesso: Cadastrar Novo Cliente
Cria um cliente com senha criptografada em segundo plano.
```bash
curl -X POST http://localhost:8080/clientes \
  -H "Content-Type: application/json" \
  -d '{
    "name": "Prof Testador",
    "email": "professor@ufpe.br",
    "password": "senha_secreta"
  }'
```
*   **Resposta Esperada**: Status `201 Created` contendo os dados do cliente (sem expor o hash da senha).

#### Caso de Falha: E-mail Duplicado
Tente cadastrar o mesmo cliente novamente:
```bash
curl -X POST http://localhost:8080/clientes \
  -H "Content-Type: application/json" \
  -d '{
    "name": "Outro Nome",
    "email": "professor@ufpe.br",
    "password": "outrasenha"
  }'
```
*   **Resposta Esperada**: Status `409 Conflict` com a mensagem `"email already exists"`.

---

### 📦 2. Produtos (Validação e Busca)

Antes de criar um pedido, precisamos consultar os produtos inseridos pelo `seed.go` para pegar os seus IDs de teste. Também podemos testar o sistema de validação acumulativa de produtos.

#### Buscar lista de produtos (Com paginação)
```bash
curl "http://localhost:8080/produtos?limit=5&offset=0"
```
*   **Resposta Esperada**: Status `200 OK` trazendo os primeiros 5 produtos de tecnologia da lista (com seus nomes e IDs). Escolha um produto e **copie o seu `id`** (ex: "Placa de Video RTX 4060").

#### Caso de Falha: Validação Acumulativa (`errors.Join`)
Tente cadastrar um produto inválido forçando múltiplos erros simultâneos (nome vazio, preço menor ou igual a zero e estoque negativo):
```bash
curl -X POST http://localhost:8080/produtos \
  -H "Content-Type: application/json" \
  -d '{
    "name": "",
    "price": -100,
    "stock": -5
  }'
```
*   **Resposta Esperada**: Status `500 Internal Server Error` (ou mapeado apropriadamente) contendo **todas as três mensagens de erro acumuladas** na mesma resposta:
    ```json
    {
      "error": "product name cannot be empty\nproduct price must be greater than zero\nproduct stock cannot be negative"
    }
    ```

---

### 🛍️ 3. Pedidos e Estoque (Fluxo de Venda e Desconto)

Com o ID do cliente criado no passo 1 e o ID de um produto do passo 2, faremos os testes abaixo:

#### Caso de Sucesso: Criar um Pedido Válido
*Substitua `<ID_CLIENTE>` e `<ID_PRODUTO>` pelos UUIDs copiados:*
```bash
curl -X POST http://localhost:8080/pedidos \
  -H "Content-Type: application/json" \
  -d '{
    "client_id": "<ID_CLIENTE>",
    "items": [
      {
        "product_id": "<ID_PRODUTO>",
        "quantity": 2
      }
    ]
  }'
```
*   **Resposta Esperada**: Status `201 Created` mostrando o pedido com o status inicial `"PENDING"`, o total calculado e o preço do item travado no valor atual.
*   **Efeito Colateral**: O estoque deste produto será decrementado em 2 unidades no banco de dados através de uma transação segura.

#### Caso de Sucesso com Desconto Automático (Total > R$ 5.000,00)
Tente comprar uma quantidade que ultrapasse R$ 5.000,00. Por exemplo, 3 unidades de "Placa de Video RTX 4060" (preço unitário: R$ 2.200,00, total de R$ 6.600,00):
```bash
curl -X POST http://localhost:8080/pedidos \
  -H "Content-Type: application/json" \
  -d '{
    "client_id": "<ID_CLIENTE>",
    "items": [
      {
        "product_id": "<ID_PRODUTO_RTX_4060>",
        "quantity": 3
      }
    ]
  }'
```
*   **Resposta Esperada**: Status `201 Created` mostrando o pedido com o total calculado com **10% de desconto automático** (R$ 5.940,00 ao invés de R$ 6.600,00).

#### Caso de Falha: Estoque Insuficiente
Tente criar um pedido pedindo uma quantidade absurda de itens (ex: 9999):
```bash
curl -X POST http://localhost:8080/pedidos \
  -H "Content-Type: application/json" \
  -d '{
    "client_id": "<ID_CLIENTE>",
    "items": [
      {
        "product_id": "<ID_PRODUTO>",
        "quantity": 9999
      }
    ]
  }'
```
*   **Resposta Esperada**: Status `409 Conflict` com a mensagem `"insufficient stock"`.

---

### 💳 4. Transições de Status, Filtros e Devolução de Estoque

#### Caso de Sucesso: Pagar Pedido
*Substitua `<ID_PEDIDO>` pelo ID do pedido criado com sucesso:*
```bash
curl -X POST http://localhost:8080/pedidos/<ID_PEDIDO>/pagar
```
*   **Resposta Esperada**: Status `200 OK` com a mensagem `"order paid successfully"`. O status do pedido passa a ser `PAID`.

#### Caso de Sucesso: Listar apenas Pedidos Pagos (Filtro por Predicado)
Obtenha a lista apenas de pedidos que foram pagos:
```bash
curl "http://localhost:8080/pedidos/pagos?limit=10&offset=0"
```
*   **Resposta Esperada**: Status `200 OK` trazendo apenas os pedidos com status `PAID` (e com a lista de itens inclusa e preenchida).

#### Caso de Falha: Cancelar um Pedido Pago
Tente cancelar o pedido que acabou de ser pago:
```bash
curl -X POST http://localhost:8080/pedidos/<ID_PEDIDO>/cancelar
```
*   **Resposta Esperada**: Status `409 Conflict` com a mensagem `"only pending orders can be canceled"`.

#### Caso de Sucesso: Cancelar Pedido e Devolver Estoque
Crie um novo pedido pendente (anote o ID dele) e execute o cancelamento:
```bash
curl -X POST http://localhost:8080/pedidos/<NOVO_ID_PEDIDO>/cancelar
```
*   **Resposta Esperada**: Status `200 OK` com a mensagem `"order canceled successfully"`.
*   **Efeito Colateral**: O estoque de todos os itens deste pedido será automaticamente devolvido aos respectivos produtos no banco de dados.
