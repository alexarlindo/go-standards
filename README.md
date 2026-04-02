# go-standards

Guia de boas práticas e convenções para organizar um projecto em Go. Este repositório serve como referência para estruturar projectos Go de forma clara, escalável e consistente com os padrões adoptados pela comunidade.

---

## Estrutura de Pastas Recomendada

```
meu-projecto/
├── cmd/
│   └── api/
│       └── main.go
├── internal/
│   ├── handler/
│   ├── service/
│   ├── repository/
│   └── model/
├── pkg/
├── routes/
├── config/
├── migrations/
├── docs/
├── scripts/
├── .env.example
├── go.mod
├── go.sum
└── README.md
```

---

## Descrição das Pastas

### `cmd/`
Ponto de entrada da aplicação. Cada subdirectório representa um binário executável (ex.: `cmd/api`, `cmd/worker`). O ficheiro `main.go` deve ser simples — apenas inicializar e ligar os componentes.

### `internal/`
Código privado da aplicação, não importável por outros módulos externos. Organizado em camadas:

- **`handler/`** – Responsável por receber e responder às requisições HTTP. Faz a ponte entre a camada de transporte e a camada de serviço.
- **`service/`** – Contém a lógica de negócio. Orquestra chamadas ao repositório e aplica as regras do domínio.
- **`repository/`** – Camada de acesso a dados (base de dados, cache, etc.). Abstrai a fonte de dados da lógica de negócio.
- **`model/`** – Definição das entidades e estruturas de dados utilizadas na aplicação.

### `pkg/`
Código reutilizável que pode ser importado por outros projectos. Deve conter apenas utilitários genéricos e independentes do domínio (ex.: helpers de formatação, middlewares genéricos, clientes HTTP).

### `routes/`
Define e agrupa as rotas da aplicação. É aqui que se registam os endpoints, se associam os handlers e se aplicam middlewares por grupo de rotas.

Exemplo de estrutura:

```go
// routes/routes.go
func Setup(r *gin.Engine, h *handler.Handler) {
    api := r.Group("/api/v1")
    {
        api.GET("/users", h.ListUsers)
        api.POST("/users", h.CreateUser)
        api.GET("/users/:id", h.GetUser)
    }
}
```

Manter as rotas separadas dos handlers facilita a leitura, o controlo de versões da API e a aplicação de middlewares por grupo.

### `config/`
Gestão de configurações da aplicação. Leitura de variáveis de ambiente, ficheiros `.env` ou sistemas de configuração externos (ex.: Vault, AWS SSM).

### `migrations/`
Scripts de migração da base de dados. Permite versionar alterações ao esquema da base de dados de forma controlada.

### `docs/`
Documentação do projecto, como especificações da API (ex.: Swagger/OpenAPI), diagramas de arquitectura, ou guias de desenvolvimento.

### `scripts/`
Scripts auxiliares para automação de tarefas (ex.: build, deploy, geração de código, inicialização do ambiente).

---

## Convenções Gerais

- **Nomes de pacotes** devem ser curtos, em minúsculas e sem underscores: `handler`, `service`, `repository`.
- **Nomes de ficheiros** em minúsculas com underscores quando necessário: `user_service.go`.
- **Interfaces** definidas no pacote que as consome (não no pacote que as implementa).
- **Erros** tratados explicitamente; nunca ignorados com `_`.
- **Testes** colocados no mesmo pacote que o código testado, com o sufixo `_test.go`.

---

## Exemplo de Fluxo de uma Requisição

```
Cliente → routes/ → handler/ → service/ → repository/ → Base de Dados
                                         ↑
                                      model/
```

Cada camada tem uma responsabilidade única, facilitando testes, manutenção e evolução do projecto.

---

## Referências

- [Standard Go Project Layout](https://github.com/golang-standards/project-layout)
- [Effective Go](https://go.dev/doc/effective_go)
- [Go Code Review Comments](https://github.com/golang/go/wiki/CodeReviewComments)
