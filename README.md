# Desafio Fullstack – Mini Kanban de Tarefas

Aplicação fullstack de gerenciamento de tarefas em formato Kanban, com três
colunas fixas:

- A Fazer.
- Em Progresso.
- Concluídas.

O projeto foi desenvolvido como um desafio técnico utilizando React,
TypeScript, Vite e Go, com uma API RESTful e persistência local em arquivo JSON.

## Demonstração

![Demonstração do Mini Kanban](docs/mini_kanban.png)

A aplicação permite criar, editar, excluir e mover tarefas entre as colunas
por meio de drag and drop.

Os fluxos da aplicação estão documentados nos diagramas:

- [User Flow em PNG](docs/user-flow.png)
- [Data Flow em PNG](docs/data-flow.png)

## Tecnologias Utilizadas

### Frontend

- React com TypeScript.
- Vite.
- Fetch API nativa.
- `@dnd-kit/react` para drag and drop.
- CSS responsivo sem biblioteca visual externa.

### Backend

- Go 1.26+.
- `net/http` da biblioteca padrão.
- `encoding/json` para serialização.
- `github.com/google/uuid` para geração de IDs.
- `sync.RWMutex` para proteção contra condições de corrida.

### Persistência e documentação

- Arquivo JSON local para persistência das tarefas.
- Markdown para documentação.
- Mermaid para diagramas de fluxo.
- Git e GitHub para versionamento.

## Funcionalidades

- Visualização de tarefas agrupadas em três colunas fixas por status.
- Criação de tarefas com título obrigatório e descrição opcional.
- Edição de título, descrição e status.
- Movimentação de tarefas entre colunas por drag and drop.
- Exclusão de tarefas com confirmação prévia.
- Estados de carregamento, erro e vazio tratados na interface.
- Validação de dados no frontend e no backend.
- Atualização da interface após criar, editar, mover ou excluir tarefas.
- Persistência das tarefas em arquivo JSON.
- Recuperação das tarefas após reiniciar o backend.
- Filtro de tarefas por status na API.
- Layout responsivo para dispositivos móveis.
- Acessibilidade básica com labels, mensagens de erro e atributos ARIA.
- Testes automatizados do backend.

## Estrutura de Pastas

```text
desafio-fullstack-veritas/
├── backend/
│   ├── go.mod
│   ├── go.sum
│   ├── main.go
│   ├── handlers.go
│   ├── models.go
│   ├── store.go
│   ├── store_memory.go
│   ├── store_json.go
│   ├── middleware.go
│   ├── handlers_test.go
│   ├── store_json_test.go
│   ├── tasks.json
│   └── README.md
├── frontend/
│   ├── package.json
│   ├── package-lock.json
│   ├── tsconfig.json
│   ├── vite.config.ts
│   ├── index.html
│   └── src/
│       ├── main.tsx
│       ├── App.tsx
│       ├── App.css
│       ├── index.css
│       ├── types/
│       │   └── task.ts
│       ├── services/
│       │   └── api.ts
│       ├── hooks/
│       │   └── useTasks.ts
│       └── components/
│           ├── KanbanBoard.tsx
│           ├── KanbanColumn.tsx
│           ├── TaskCard.tsx
│           ├── TaskForm.tsx
│           ├── Modal.tsx
│           ├── Loading.tsx
│           └── ErrorMessage.tsx
├── docs/
│   ├── mini_kanban.png
│   ├── user-flow.md
│   ├── user-flow.png
│   ├── data-flow.md
│   └── data-flow.png
├── README.md
└── .gitignore
```

> O arquivo `backend/tasks.json` é criado localmente durante a execução e é
> ignorado pelo Git. Ele não deve ser versionado no repositório.

## Pré-requisitos

- [Go](https://go.dev/dl/) 1.22 ou superior.
- [Node.js](https://nodejs.org/) 18 ou superior.
- npm, incluído na instalação do Node.js.
- Git.

Versões utilizadas durante o desenvolvimento:

```text
Go: 1.26.5
Node.js: 24.19.0
npm: 11.17.0
Git: 2.53.0
```
## Como Executar com Docker

Pré-requisitos:

- Docker Desktop instalado e em execução.
- Docker Compose disponível através do comando `docker compose`.

Na raiz do projeto, execute:

```bash
docker compose build
docker compose up -d
```

Serviços disponíveis:

- Frontend: http://localhost:5173
- Backend: http://localhost:8080
- API: http://localhost:8080/tasks

Para verificar os containers:

```bash
docker compose ps
```

Para visualizar os logs:

```bash
docker compose logs -f
```

Para parar os containers:

```bash
docker compose down
```

A persistência das tarefas é mantida no arquivo local:

```text
backend/data/tasks.json
```

Esse arquivo é montado no container através de um volume e não é versionado
pelo Git.


## Como Executar o Backend

Entre na pasta do backend:

```bash
cd backend
```

Organize as dependências:

```bash
go mod tidy
```

Compile o executável:

```bash
go build -o backend.exe .
```

Execute o servidor:

```bash
./backend.exe
```

O backend será iniciado por padrão em:

```text
http://localhost:8080
```

> Em alguns ambientes Windows, `go run .` pode ser bloqueado por políticas de
> segurança do sistema porque executa binários a partir de uma pasta temporária.
> Por isso, este projeto recomenda usar `go build` e executar o binário gerado.


### Configurar o armazenamento

O backend utiliza armazenamento em arquivo JSON por padrão.

Para utilizar o arquivo padrão:

```bash
./backend.exe
```

O arquivo será criado em:

```text
backend/tasks.json
```

Para configurar outro caminho no Git Bash:

```bash
TASKS_FILE=./data/tasks.json ./backend.exe
```

No PowerShell:

```powershell
$env:TASKS_FILE="./data/tasks.json"
./backend.exe
```

Para utilizar armazenamento somente em memória no Git Bash:

```bash
TASKS_STORAGE=memory ./backend.exe
```

No PowerShell:

```powershell
$env:TASKS_STORAGE="memory"
./backend.exe
```

O armazenamento em memória é útil para testes e desenvolvimento temporário.
Nesse modo, os dados são perdidos quando o processo é encerrado.

## Como Executar o Frontend

Em outro terminal, entre na pasta do frontend:

```bash
cd frontend
```

Instale as dependências:

```bash
npm install
```

Execute o build de produção para validar o projeto:

```bash
npm run build
```

Inicie o servidor de desenvolvimento:

```bash
npm run dev
```

A aplicação estará disponível em:

```text
http://localhost:5173
```

O frontend espera que o backend esteja disponível em:

```text
http://localhost:8080
```

### Configurar a URL da API

Crie um arquivo `frontend/.env` baseado no arquivo `frontend/.env.example`:

```env
VITE_API_URL=http://localhost:8080
```

O arquivo `.env` não deve ser versionado.

## URLs Locais

| Serviço | URL |
|---|---|
| Frontend | http://localhost:5173 |
| Backend | http://localhost:8080 |
| API de tarefas | http://localhost:8080/tasks |

## Contrato da API

Os status permitidos são:

- `todo`
- `in_progress`
- `done`

Os erros seguem o formato:

```json
{
  "error": "mensagem descritiva"
}
```

### Listar tarefas

```http
GET /tasks
```

Exemplo:

```bash
curl -i http://localhost:8080/tasks
```

A resposta contém um array de tarefas.

### Filtrar por status

```http
GET /tasks?status=todo
```

Exemplo:

```bash
curl -i "http://localhost:8080/tasks?status=in_progress"
```

### Buscar tarefa por ID

```http
GET /tasks/{id}
```

Exemplo:

```bash
curl -i http://localhost:8080/tasks/id-da-tarefa
```

Se a tarefa não existir, a API retorna:

```http
404 Not Found
```

```json
{
  "error": "tarefa não encontrada"
}
```

### Criar tarefa

```http
POST /tasks
Content-Type: application/json
```

Exemplo:

```bash
curl -i -X POST http://localhost:8080/tasks \
  -H "Content-Type: application/json" \
  -d '{
    "title": "Estudar Go",
    "description": "Revisar handlers e interfaces"
  }'
```

O campo `title` é obrigatório. O campo `description` é opcional. Se o campo
`status` não for informado, o backend utiliza `todo` como valor padrão.

Resposta esperada:

```http
201 Created
```

Exemplo de resposta:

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

### Atualizar tarefa

```http
PUT /tasks/{id}
Content-Type: application/json
```

Exemplo:

```bash
curl -i -X PUT http://localhost:8080/tasks/id-da-tarefa \
  -H "Content-Type: application/json" \
  -d '{
    "title": "Estudar Go avançado",
    "description": "Revisar concorrência e persistência",
    "status": "in_progress"
  }'
```

O título deve ser informado e o status deve ser válido.

### Excluir tarefa

```http
DELETE /tasks/{id}
```

Exemplo:

```bash
curl -i -X DELETE http://localhost:8080/tasks/id-da-tarefa
```

Resposta esperada:

```http
204 No Content
```

### Exemplo de erro de validação

Requisição:

```bash
curl -i -X POST http://localhost:8080/tasks \
  -H "Content-Type: application/json" \
  -d '{
    "description": "sem título"
  }'
```

Resposta:

```http
400 Bad Request
```

```json
{
  "error": "o título é obrigatório"
}
```

## Códigos HTTP

| Código | Significado |
|---|---|
| `200 OK` | Consulta ou atualização executada com sucesso |
| `201 Created` | Tarefa criada com sucesso |
| `204 No Content` | Tarefa excluída com sucesso |
| `400 Bad Request` | Payload inválido ou regra de validação violada |
| `404 Not Found` | Tarefa não encontrada |
| `405 Method Not Allowed` | Método HTTP não permitido para a rota |
| `500 Internal Server Error` | Erro interno inesperado |

## Como Executar os Testes

Execute os testes do backend:

```bash
cd backend
go test -v ./...
```

Para verificar a cobertura:

```bash
go test -cover ./...
```

A cobertura atual do backend é de aproximadamente:

```text
74,5%
```

Os testes cobrem:

- Criação válida.
- Título vazio.
- Título contendo apenas espaços.
- Status inválido.
- Status padrão.
- Listagem de tarefas.
- Filtro por status.
- Busca de tarefa inexistente.
- Atualização válida.
- Atualização com título inválido.
- Atualização com status inválido.
- Atualização de tarefa inexistente.
- Exclusão válida.
- Exclusão de tarefa inexistente.
- Métodos HTTP inválidos.
- Persistência após criação.
- Persistência após atualização.
- Persistência após exclusão.
- Arquivo inexistente.
- JSON inválido.

Testes automatizados de frontend ainda não foram implementados. Essa melhoria
pode ser adicionada futuramente com Vitest e React Testing Library.

## Diagramas

Os diagramas estão disponíveis na pasta `docs/`:

- [User Flow em PNG](docs/user-flow.png)
- [Data Flow em PNG](docs/data-flow.png)

## Decisões Técnicas

- **`net/http` em vez de um framework web:** para a quantidade de endpoints
  deste desafio, a biblioteca padrão do Go é suficiente e reduz dependências.
- **Roteamento nativo do Go:** o projeto utiliza os padrões de rota disponíveis
  nas versões atuais do `net/http`, como `/tasks/{id}`.
- **Interface `Store`:** permite trocar o mecanismo de persistência sem alterar
  os handlers HTTP.
- **`MemoryStore`:** utilizado para testes rápidos e isolados.
- **`JSONFileStore`:** utilizado por padrão para persistir tarefas localmente.
- **`sync.RWMutex`:** protege leituras e escritas concorrentes.
- **Rollback em operações JSON:** alterações em memória são revertidas se a
  gravação do arquivo falhar.
- **UUID:** evita colisões de identificadores.
- **Validação no frontend e backend:** o frontend fornece feedback imediato,
  enquanto o backend garante a integridade dos dados.
- **Fetch nativo:** suficiente para as operações HTTP do projeto.
- **Hook `useTasks`:** centraliza o carregamento, criação, atualização, exclusão
  e tratamento de erros.
- **Drag and drop:** implementado com `@dnd-kit/react`, mantendo a atualização
  do status por meio do mesmo endpoint `PUT /tasks/{id}`.
- **Componentização:** a interface foi dividida em board, colunas, cards,
  formulário, modal e componentes de estado.

## Armazenamento e Persistência

O backend utiliza `JSONFileStore` por padrão.

As tarefas são armazenadas em:

```text
backend/tasks.json
```

O arquivo é carregado quando o backend inicia e atualizado após operações de
criação, edição e exclusão.

O arquivo `tasks.json` é ignorado pelo Git porque contém dados locais da
execução.

O projeto também mantém o `MemoryStore`, que pode ser ativado para testes:

```bash
TASKS_STORAGE=memory ./backend.exe
```

A interface `Store` permite substituir futuramente o arquivo JSON por SQLite,
PostgreSQL ou outro mecanismo de persistência.

## Limitações Conhecidas

- A persistência atual utiliza um arquivo JSON local.
- O arquivo JSON é adequado para execução local e baixo volume de dados.
- O arquivo não é recomendado para múltiplas instâncias simultâneas do backend.
- Não há autenticação ou controle de usuários.
- Qualquer cliente com acesso à API pode criar, editar ou excluir tarefas.
- Não há paginação em `GET /tasks`.
- A ordenação das tarefas dentro de cada coluna não é persistida.
- Os testes automatizados cobrem apenas o backend.
- A acessibilidade está implementada parcialmente.
- O arquivo JSON ainda não foi substituído por um banco de dados.
- O ambiente Docker utiliza o arquivo JSON local como armazenamento.
- O arquivo JSON não é adequado para múltiplas instâncias simultâneas em produção.

## Melhorias Futuras

- Substituir o arquivo JSON por SQLite ou PostgreSQL.
- Implementar testes do frontend com Vitest e React Testing Library.
- Persistir a posição das tarefas dentro de cada coluna.
- Adicionar autenticação e controle de usuários.
- Adicionar paginação e ordenação configurável.
- Melhorar a navegação completa por teclado.
- Adicionar notificações visuais após operações bem-sucedidas.
- Adicionar pipeline de CI para executar testes automaticamente.
- Adicionar validação de qualidade com lint e formatação automatizados.

## Critérios do Desafio Atendidos

### Funcionalidade — 40%

- [x] Criar tarefa.
- [x] Listar tarefas.
- [x] Editar tarefa.
- [x] Mover tarefa.
- [x] Excluir tarefa.
- [x] Validar título.
- [x] Validar status.
- [x] Atualizar a interface após as operações.
- [x] Exibir loading.
- [x] Exibir mensagens de erro.
- [x] Exibir estado vazio.

### Código e Arquitetura — 25%

- [x] Backend organizado.
- [x] Frontend componentizado.
- [x] API REST funcionando.
- [x] Tipagem TypeScript.
- [x] Separação de responsabilidades.
- [x] Tratamento de erros.
- [x] Store protegido contra condições de corrida.
- [x] Persistência abstraída pela interface `Store`.

### UI/UX — 15%

- [x] Três colunas visíveis.
- [x] Formulário intuitivo.
- [x] Feedback visual.
- [x] Layout responsivo.
- [x] Botões compreensíveis.
- [x] Confirmação de exclusão.
- [x] Drag and drop.
- [x] Labels associados aos campos.
- [x] Estados ARIA básicos.

### Documentação — 15%

- [x] README completo.
- [x] User Flow em Markdown.
- [x] User Flow em PNG.
- [x] Data Flow em Markdown.
- [x] Data Flow em PNG.
- [x] Instruções de execução.
- [x] Contrato da API.
- [x] Decisões técnicas.
- [x] Limitações conhecidas.
- [x] Melhorias futuras.

### Git — 5%

- [x] Repositório público.
- [x] Nome correto do repositório.
- [x] Commits organizados.
- [x] Mensagens claras.
- [x] Projeto executável seguindo o README.

## Bônus

| Bônus | Status |
|---|---|
| Testes no backend | ✅ Implementado |
| Persistência em arquivo JSON | ✅ Implementado |
| Drag and drop | ✅ Implementado |
| Responsividade mobile | ✅ Implementado |
| Docker e Docker Compose | ✅ Implementado |

## Licença

Este projeto foi desenvolvido para fins de estudo, portfólio e avaliação técnica.