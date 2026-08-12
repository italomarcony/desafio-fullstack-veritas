# Desafio Fullstack – Mini Kanban de Tarefas

Aplicação de gerenciamento de tarefas em formato Kanban, com três colunas
fixas (A Fazer, Em Progresso, Concluídas), construída como desafio técnico
fullstack. O projeto usa **React + TypeScript** no frontend e **Go** no
backend, expondo uma API REST simples e bem documentada.

## Demonstração do Fluxo

O fluxo completo de uso (acesso, criação, edição, movimentação e exclusão
de tarefas) está documentado visualmente em [`docs/user-flow.png`](docs/user-flow.png),
com o código-fonte do diagrama em [`docs/user-flow.md`](docs/user-flow.md).
O fluxo de dados entre as camadas está em [`docs/data-flow.png`](docs/data-flow.png).

## Tecnologias Utilizadas

**Frontend:**
- React 18 com TypeScript
- Vite (build tool)
- Fetch API nativa (sem bibliotecas HTTP externas)

**Backend:**
- Go 1.26+
- `net/http` da biblioteca padrão (sem framework web externo)
- `github.com/google/uuid` para geração de identificadores únicos

**Outros:**
- Markdown para documentação
- Mermaid para diagramas de fluxo

## Funcionalidades

- Visualização de tarefas agrupadas em três colunas fixas por status.
- Criação de tarefas com título obrigatório e descrição opcional.
- Edição de título, descrição e status.
- Movimentação de tarefas entre colunas (via botões dedicados).
- Exclusão de tarefas, com confirmação prévia.
- Estados de carregamento, erro e vazio tratados na interface.
- Validação de dados tanto no frontend (feedback imediato) quanto no
  backend (fonte de verdade).
- Filtro de tarefas por status via query string na API (`GET /tasks?status=todo`).

## Estrutura de Pastas

desafio-fullstack-veritas/
├── backend/ # API REST em Go
│ ├── go.mod
│ ├── main.go # inicialização e montagem do router
│ ├── handlers.go # handlers HTTP das rotas de tarefas
│ ├── models.go # modelo Task e regras de status
│ ├── store.go # interface Store (contrato de persistência)
│ ├── store_memory.go # implementação em memória do Store
│ ├── middleware.go # CORS, logging e recovery
│ └── handlers_test.go # testes automatizados do backend
├── frontend/ # aplicação React + TypeScript
│ └── src/
│ ├── types/ # tipos TypeScript do domínio
│ ├── services/ # serviço de comunicação com a API
│ ├── hooks/ # hook useTasks (estado centralizado)
│ └── components/ # componentes visuais do Kanban
├── docs/ # diagramas de fluxo (PNG)
├── README.md
├── .gitignore
└── docker-compose.yml # (bônus, se implementado)


## Pré-requisitos

- [Go](https://go.dev/dl/) 1.22 ou superior (testado com 1.26.5)
- [Node.js](https://nodejs.org/) 18 ou superior (testado com 24.19.0)
- npm (incluso na instalação do Node)
- Git

## Como Executar o Backend

```bash
cd backend
go mod tidy
go build -o backend.exe .
./backend.exe
```

> **Nota (Windows):** em alguns ambientes, `go run .` pode ser bloqueado por
> políticas de segurança do Windows (Smart App Control / Application
> Control), pois executa binários a partir de uma pasta temporária do
> sistema. Por isso, recomendamos sempre compilar explicitamente com
> `go build` e executar o binário gerado dentro do próprio projeto.

O servidor inicia em `http://localhost:8080` por padrão. Para usar outra
porta:

```bash
PORT=8081 ./backend.exe
```

## Como Executar o Frontend

```bash
cd frontend
npm install
npm run dev
```

A aplicação estará disponível em `http://localhost:5173`.

> O frontend espera que o backend esteja rodando em `http://localhost:8080`.
> Para apontar para outra URL, crie um arquivo `.env` em `frontend/` baseado
> em `.env.example`, definindo `VITE_API_URL`.

## URLs Locais

| Serviço | URL |
|---|---|
| Frontend (Vite) | http://localhost:5173 |
| Backend (API) | http://localhost:8080 |

## Contrato da API

| Método | Rota | Descrição | Sucesso | Erros |
|---|---|---|---|---|
| GET | `/tasks` | Lista todas as tarefas (filtro opcional `?status=`) | 200 | 400 |
| GET | `/tasks/{id}` | Busca uma tarefa específica | 200 | 404 |
| POST | `/tasks` | Cria uma nova tarefa | 201 | 400 |
| PUT | `/tasks/{id}` | Atualiza título, descrição e status | 200 | 400, 404 |
| DELETE | `/tasks/{id}` | Remove uma tarefa | 204 | 404 |

Status válidos: `todo`, `in_progress`, `done`.

### Exemplo — Criar Tarefa

**Requisição:**
```bash
curl -X POST http://localhost:8080/tasks \
  -H "Content-Type: application/json" \
  -d '{"title":"Estudar Go","description":"Revisar handlers e interfaces"}'
```

**Resposta (201 Created):**
```json
{
  "id": "35c65acf-ec6c-457b-85c4-39c056e3b6c8",
  "title": "Estudar Go",
  "description": "Revisar handlers e interfaces",
  "status": "todo",
  "createdAt": "2026-08-11T22:37:03.926Z",
  "updatedAt": "2026-08-11T22:37:03.926Z"
}
```

### Exemplo — Erro de Validação

**Requisição:**
```bash
curl -X POST http://localhost:8080/tasks \
  -H "Content-Type: application/json" \
  -d '{"description":"sem título"}'
```

**Resposta (400 Bad Request):**
```json
{ "error": "o título é obrigatório" }
```

## Como Executar os Testes

```bash
cd backend
go test -v ./...
```

Para ver o percentual de cobertura de código:

```bash
go test -cover ./...
```

> Testes automatizados de frontend não foram implementados nesta entrega.
> A decisão foi priorizar a cobertura completa do backend (que usa apenas
> a biblioteca padrão do Go, sem configuração adicional) em detrimento de
> testes de frontend, que exigiriam configurar Vitest e React Testing
> Library — um investimento de tempo melhor aplicado em documentação e
> organização do repositório dentro do escopo deste desafio.

## Diagramas

Os diagramas estão escritos disponiveis na pasta docs.

## Decisões Técnicas

- **`net/http` puro em vez de framework (chi, gin, etc.):** para 5
  endpoints, um framework adicionaria uma dependência sem ganho
  proporcional. O Go 1.22+ já suporta roteamento com parâmetros de path
  (`/tasks/{id}`) nativamente.
- **Interface `Store` separada da implementação `MemoryStore`:** permite
  trocar o mecanismo de persistência (arquivo JSON, banco de dados) sem
  alterar nenhuma linha dos handlers.
- **`sync.RWMutex` para proteção de concorrência:** leituras (`GET`) podem
  ocorrer em paralelo; escritas (`POST`/`PUT`/`DELETE`) são exclusivas,
  evitando corrupção do mapa em memória sob requisições simultâneas.
- **UUID em vez de contador incremental:** elimina risco de colisão de ID
  sem exigir lógica adicional de sincronização.
- **Validação duplicada (frontend + backend) de forma intencional:** o
  frontend valida por experiência do usuário (feedback imediato); o
  backend valida por integridade dos dados, pois é a única camada que
  não pode ser contornada por um cliente externo (curl, Postman, etc.).
- **`fetch` nativo em vez de axios:** suficiente para as 5 chamadas HTTP
  do projeto, sem dependência adicional.
- **Hook `useTasks` centraliza todo o estado de tarefas:** os componentes
  visuais (`KanbanBoard`, `KanbanColumn`, `TaskCard`) recebem dados e
  emitem eventos, sem conhecer os detalhes de comunicação com a API.

## Armazenamento e Persistência

O backend utiliza **armazenamento em memória** (`MemoryStore`). Isso
significa que **todas as tarefas são perdidas quando o processo do
backend é encerrado**. Essa é uma limitação conhecida e intencional do
MVP — a interface `Store` foi desenhada desde o início para permitir a
troca futura por uma implementação com persistência em arquivo JSON ou
banco de dados, sem exigir alterações na camada de handlers.

## Limitações Conhecidas

- Dados não são persistidos entre execuções do backend (ver seção acima).
- Não há autenticação ou controle de usuários — qualquer cliente pode
  criar, editar ou excluir qualquer tarefa.
- A movimentação de tarefas entre colunas é feita por botões dedicados,
  não por arrastar e soltar (drag and drop).
- Testes automatizados cobrem apenas o backend.
- Não há paginação em `GET /tasks` — todas as tarefas são retornadas de
  uma só vez (aceitável para o volume de dados de um desafio técnico).

## Melhorias Futuras

- Implementar persistência em arquivo JSON ou banco de dados (SQLite/PostgreSQL),
  aproveitando a interface `Store` já definida.
- Adicionar drag and drop para movimentação de tarefas.
- Adicionar testes de frontend com Vitest e React Testing Library.
- Containerizar a aplicação com Docker e Docker Compose.
- Adicionar autenticação básica e associação de tarefas a usuários.
- Adicionar paginação e ordenação configurável em `GET /tasks`.

## Critérios do Desafio Atendidos

- [x] CRUD completo de tarefas (criar, listar, editar, mover, excluir).
- [x] Três colunas fixas com contagem de tarefas.
- [x] Validação de título e status no backend e no frontend.
- [x] Estados de carregamento, erro e vazio tratados na interface.
- [x] API REST documentada com contrato formal.
- [x] Backend organizado em camadas (models, store, handlers, middleware).
- [x] Frontend componentizado com tipagem TypeScript completa.
- [x] Testes automatizados no backend.
- [x] Diagramas de user flow (PNG obrigatório) e data flow.
- [x] Repositório público no GitHub com commits organizados.

## Bônus

| Bônus | Status |
|---|---|
| Testes no backend | ✅ Implementado |
| Persistência em arquivo JSON | ❌ Em implementação |
| Drag and drop | ❌ Em implementação |
| Docker e Docker Compose | ❌ Em implementação |
| Testes no frontend | ❌ Em implementação |
| Melhorias de acessibilidade | ⚠️ Parcial (labels associados, `aria-live`, `role="alert"`, navegação por teclado no modal) |
| Responsividade mobile | ✅ Implementado (colunas empilham em telas estreitas) |