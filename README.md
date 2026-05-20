#  Gestão de Pedidos API

Uma API robusta e escalável para gerenciamento de pedidos, produtos e usuários, desenvolvida em **Go (Golang)** seguindo os princípios da **Clean Architecture**.

##  Tecnologias
- **Go 1.24+**
- **PostgreSQL** (Banco de dados relacional)
- **Docker & Docker Compose** (Containerização)
- **JWT** (Autenticação e Segurança)
- **sql.Tx** (Transações para consistência de dados)

##  Arquitetura
O projeto segue uma estrutura baseada em camadas para garantir separação de responsabilidades e facilidade de manutenção:
- **Cmd**: Ponto de entrada da aplicação.
- **Controller**: Camada de transporte (HTTP), responsável por lidar com requests e responses.
- **Service**: Onde reside a lógica de negócio (Core da aplicação).
- **Repository**: Camada de infraestrutura que lida com a persistência de dados.
- **Entity**: Modelos de domínio do sistema.
- **DTO**: Objetos de transferência de dados para respostas limpas.

##  Diferenciais Técnicos
- **Transações Atômicas**: Uso de `sql.Tx` no processo de criação de pedidos para garantir que o estoque só seja baixado se o pedido for criado com sucesso (Atomicidade).
- **Injeção de Dependência**: Uso extensivo de interfaces facilitando testes unitários e mocks.
- **Ambiente Isolado**: Configuração completa com Docker Compose para subir App + DB com um único comando.

##  Como Executar
1. Clone o repositório.
2. Certifique-se de ter o Docker instalado.
3. Execute o comando:
   ```bash
   docker-compose up --build
   ```
4. A API estará disponível em `http://localhost:8080`.

##  Testes
Para rodar os testes unitários:
```bash
go test ./...
```
