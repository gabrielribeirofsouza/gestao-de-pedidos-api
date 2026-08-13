# Gestão de Pedidos API

API REST para gestão de usuários, produtos, estoque e pedidos, desenvolvida em Go com PostgreSQL.

O projeto foi criado para praticar regras de negócio, separação de responsabilidades, transações e testes unitários em uma aplicação backend executável com Docker Compose.

## Tecnologias

- Go 1.24+
- PostgreSQL
- Docker e Docker Compose
- JWT
- `database/sql` e `sql.Tx`

## Estrutura

- `cmd/api`: inicialização da aplicação e registro das rotas
- `controller`: transporte HTTP e respostas
- `services`: regras de negócio
- `repository`: persistência no PostgreSQL
- `entity`: entidades do domínio
- `DTO`: objetos de entrada e saída

A organização segue uma arquitetura em camadas. O objetivo é manter transporte, regras de negócio e persistência separados.

## Funcionalidades implementadas

- cadastro e autenticação de usuários;
- cadastro de produtos;
- consulta de estoque;
- criação de pedidos;
- cancelamento de pedidos;
- atualização do estoque durante o fluxo de pedidos.

## Rotas atuais

| Rota | Finalidade |
| --- | --- |
| `POST /auth/register` | cadastrar usuário |
| `POST /auth/login` | autenticar usuário |
| `/cadastrarProduto` | cadastrar produto |
| `/consultarEstoque` | consultar estoque |
| `/createOrder` | criar pedido |
| `/cancellOrder` | cancelar pedido |

> Os métodos HTTP e os contratos completos ainda serão consolidados em uma especificação OpenAPI.

## Decisão técnica: transação de pedido

A criação do pedido e a atualização do estoque são protegidas por uma transação. Se alguma etapa falhar, o rollback evita que o banco persista apenas parte da operação.

Interfaces e injeção de dependência são usadas para isolar as regras de negócio e facilitar testes unitários com mocks.

## Como executar

### Pré-requisitos

- Docker
- Docker Compose

### Inicialização

1. Clone o repositório.
2. Copie as variáveis necessárias com base em `.env.example`.
3. Execute:

```bash
docker compose up --build
```

A aplicação usa a porta `8080` por padrão.

## Testes

```bash
go test ./...
```

## Limitações atuais

- documentação OpenAPI ainda não disponível;
- ausência de métricas de carga e desempenho;
- projeto ainda sem estratégia de deploy em nuvem;
- endpoints ainda serão padronizados;
- cobertura de testes ainda não é publicada automaticamente.

## Próximos passos

- documentar contratos com OpenAPI;
- padronizar rotas e respostas HTTP;
- ampliar testes unitários e adicionar testes de integração;
- automatizar testes com GitHub Actions;
- documentar migrations e modelo relacional.
