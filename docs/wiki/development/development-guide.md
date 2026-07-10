# Development Guide

Complete guide to developing and contributing to Converso Whatsapp Api GO.

##Index

- [Overview](#overview)
- [Requirements](#requirements)
- [Initial Setup](#initial-setup)
- [Project Structure](#project-structure)
- [Running Locally](#running-locally)
- [Makefile and Commands](#makefile-e-comandos)
- [IDE configuration](#ide-configuration)
- [Code Conventions](#code-conventions)
- [Development Workflow](#development-workflow)
- [Next Steps](#next-steps)

---

## Overview

Converso Whatsapp Api GO is a **WhatsApp API gateway** written in Go, using:

- **Language**: Go 1.24+
- **Web Framework**: Gin
- **ORM**: GORM
- **Database**: PostgreSQL / SQLite
- **WhatsApp Library**: whatsmeow
- **API Documentation**: Swagger

---

##Requirements

### Mandatory

- **Go 1.24+** ([Download](https://go.dev/dl/))
- **Git** ([Download](https://git-scm.com/downloads))
- **PostgreSQL 12+** ([Download](https://www.postgresql.org/download/))
  - Or use Docker: `docker run -d -p 5432:5432 -e POSTGRES_PASSWORD=postgres postgres:15-alpine`

### Options

- **Make** (included in Linux/Mac, Windows: `choco install make`)
- **Docker** and **Docker Compose** (for development with containers)
- **RabbitMQ** (to test event system)
- **MinIO** (for testing media storage)

### Recommended Tools

- **IDE**: VSCode, GoLand, or Vim/Neovim
- **Postman** or **Insomnia** (to test API)
- **PostgreSQL Client**: pgAdmin, DBeaver, or psql
- **Git GUI**: GitKraken, Sourcetree (optional)

---

## Initial Setup

### 1. Clone the Repository
```bash
# Via HTTPS
git clone https://git.evoai.app/Converso Whatsapp Api/converso-whatsapp-api-go.git
cd converso-whatsapp-api-go

# Or via SSH (if configured)
git clone git@git.evochat.com:Converso Whatsapp Api/converso-whatsapp-api-go.git
cd converso-whatsapp-api-go
```
### 2. Install Go Dependencies
```bash
# Download dependencies
go mod download

# Or using Make
make deps
```
### 3. Configure PostgreSQL

**Option A: PostgreSQL Local**
```bash
# Ubuntu/Debian
sudo apt-get install postgresql postgresql-contrib
sudo systemctl start postgresql

# macOS
brew install postgresql@15
brew services start postgresql@15

# Create databases
sudo -u postgres psql << EOF
CREATE DATABASE evogo_auth;
CREATE DATABASE evogo_users;
EOF
```
**Option B: PostgreSQL via Docker**
```bash
docker run -d \
  --name postgres \
  -p 5432:5432 \
  -e POSTGRES_PASSWORD=postgres \
  -v postgres_data:/var/lib/postgresql/data \
  postgres:15-alpine

# Create databases
docker exec -i postgres psql -U postgres << EOF
CREATE DATABASE evogo_auth;
CREATE DATABASE evogo_users;
EOF
```
### 4. Configure Environment Variables
```bash
# Copy example file
cp .env.example .env

# Edit settings
nano .env
```
**Minimal configuration (.env)**:
```env
# Server
SERVER_PORT=4000
CLIENT_NAME=converso-whatsapp-api-dev

# API Key (generate a secure one)
GLOBAL_API_KEY=dev-key-12345

# PostgreSQL
POSTGRES_AUTH_DB=postgresql://postgres:postgres@localhost:5432/evogo_auth?sslmode=disable
POSTGRES_USERS_DB=postgresql://postgres:postgres@localhost:5432/evogo_users?sslmode=disable
DATABASE_SAVE_MESSAGES=false

# Logs
WADEBUG=DEBUG
LOGTYPE=console

# Development Settings
CONNECT_ON_STARTUP=false
WEBHOOK_FILES=true
OS_NAME=Linux
```
### 5. Check Installation
```bash
# Check Go version
go version
# It should show: go version go1.24.x ...

# Check dependencies
go mod verify

# Compile (test)
go build ./cmd/converso-whatsapp-api-go
```
---

## Project Structure
```
converso-whatsapp-api-go/
├── cmd/
│   └── converso-whatsapp-api-go/
│       └── main.go              # Entry point da aplicação
│
├── pkg/                         # Pacotes principais
│   ├── config/                  # Configuração e env vars
│   │   ├── config.go
│   │   └── env.go
│   │
│   ├── instance/                # Gerenciamento de instâncias
│   │   ├── handler.go           # HTTP handlers
│   │   ├── service.go           # Lógica de negócio
│   │   ├── repository.go        # Acesso ao banco
│   │   └── model/
│   │       └── instance_model.go
│   │
│   ├── whatsmeow/               # Cliente WhatsApp
│   │   ├── whatsmeow.go
│   │   └── events.go
│   │
│   ├── message/                 # Mensagens
│   │   ├── handler.go
│   │   ├── service.go
│   │   ├── repository.go
│   │   └── model/
│   │
│   ├── sendMessage/             # Envio de mensagens
│   │   ├── handler.go
│   │   └── service.go
│   │
│   ├── events/                  # Produtores de eventos
│   │   ├── webhook/
│   │   ├── rabbitmq/
│   │   ├── nats/
│   │   └── websocket/
│   │
│   ├── storage/                 # Armazenamento de mídia
│   │   ├── media_storage.go
│   │   └── minio/
│   │
│   └── utils/                   # Utilitários
│       ├── logger/
│       └── validator/
│
├── docs/                        # Documentação Swagger
│   ├── docs.go
│   ├── swagger.json
│   └── swagger.yaml
│
├── docker/                      # Configurações Docker
│   └── examples/
│       ├── docker-compose.yml
│       ├── docker-compose.swarm.yml
│       └── .env.example
│
├── Dockerfile                   # Imagem Docker
├── Makefile                     # Comandos de automação
├── go.mod                       # Dependências Go
├── go.sum                       # Checksums de dependências
├── .env.example                 # Exemplo de variáveis de ambiente
└── README.md                    # Documentação principal
```
### Layered Architecture

Each module follows the **Handler → Service → Repository** pattern:
```
┌─────────────┐
│   Handler   │  ← Recebe requests HTTP (Gin)
└──────┬──────┘
       │
       ▼
┌─────────────┐
│   Service   │  ← Lógica de negócio
└──────┬──────┘
       │
       ▼
┌─────────────┐
│ Repository  │  ← Acesso ao banco (GORM)
└─────────────┘
```
---

## Running Locally

### Development Mode (Hot Reload)
```bash
# Run in dev mode
make dev

# Or directly
go run cmd/converso-whatsapp-api-go/main.go -dev
```
**Expected output**:
```
[GIN-debug] [WARNING] Creating an Engine instance with the Logger and Recovery middleware already attached.
[GIN-debug] [WARNING] Running in "debug" mode. Switch to "release" mode in production.
[GIN-debug] GET    /swagger/*any             --> github.com/swaggo/gin-swagger.CustomWrapHandler.func1 (3 handlers)
[GIN-debug] GET    /server/ok                --> main.main.func1 (3 handlers)
[GIN-debug] POST   /instance/create          --> converso-whatsapp-api-go/pkg/instance.(*InstanceHandler).Create-fm (4 handlers)
...
[GIN-debug] Listening and serving HTTP on :4000
```
### Build and Run
```bash
# Build local
make build-local

# Run binary
./build/converso-whatsapp-api-go
```
### With Docker Compose
```bash
# Copy example
cp docker/examples/docker-compose.yml ./

# Edit GLOBAL_API_KEY
nano docker-compose.yml

# Start
docker-compose up -d

# View logs
docker-compose logs -f converso-whatsapp-api-go
```
### Access the Application

- **API Base**: http://localhost:4000
- **Health Check**: http://localhost:4000/server/ok
- **Swagger UI**: http://localhost:4000/swagger/index.html

---

## Makefile and Commands

### Development Commands
```bash
# Run in dev mode (hot reload)
make dev

# Build for production (Linux)
make build

# Build local (your OS)
make build-local

# Build and run
make run
```
### Quality Commands
```bash
# Install dependencies
make deps

# Update dependencies
make deps-update

# Format code
make fmt

# Lint (fmt + vet)
make lint

# Check all (deps + lint)
make check
```
### Documentation Commands
```bash
# Generate Swagger documentation
make swagger

# Requires: go install github.com/swaggo/swag/cmd/swag@latest
```
### Docker Commands
```bash
# Build Docker image
make docker-build

# Run container
make docker-run

# Run in dev mode
make docker-run-dev

# Clear images
make docker-clean
```
### Auxiliary Commands
```bash
# View logs
make logs

# Clean builds
make clean

# Complete setup (deps + tools)
make setup

# Quick start
make quick-start
```
---

## IDE Configuration

### Visual Studio Code

#### Recommended Extensions
```json
{
  "recommendations": [
    "golang.go",                    // Go support
    "ms-vscode.makefile-tools",     // Makefile support
    "humao.rest-client",            // REST client
    "42crunch.vscode-openapi",      // Swagger/OpenAPI
    "streetsidesoftware.code-spell-checker"
  ]
}
```
Save to `.vscode/extensions.json`.

####Settings
```json
{
  "go.useLanguageServer": true,
  "go.lintTool": "golangci-lint",
  "go.lintOnSave": "package",
  "go.formatTool": "goimports",
  "editor.formatOnSave": true,
  "go.testFlags": ["-v"],
  "go.coverOnSave": false,
  "[go]": {
    "editor.codeActionsOnSave": {
      "source.organizeImports": true
    }
  }
}
```
Save to `.vscode/settings.json`.

####Tasks
```json
{
  "version": "2.0.0",
  "tasks": [
    {
      "label": "Run Dev",
      "type": "shell",
      "command": "make dev",
      "group": {
        "kind": "build",
        "isDefault": true
      }
    },
    {
      "label": "Build",
      "type": "shell",
      "command": "make build-local"
    },
    {
      "label": "Lint",
      "type": "shell",
      "command": "make lint"
    }
  ]
}
```
Save to `.vscode/tasks.json`.

#### Launch (Debug)
```json
{
  "version": "0.2.0",
  "configurations": [
    {
      "name": "Launch Converso Whatsapp Api GO",
      "type": "go",
      "request": "launch",
      "mode": "debug",
      "program": "${workspaceFolder}/cmd/converso-whatsapp-api-go",
      "args": ["-dev"],
      "env": {
        "WADEBUG": "DEBUG"
      },
      "showLog": true
    }
  ]
}
```
Save to `.vscode/launch.json`.

### GoLand / IntelliJ IDEA

#### Run Configuration

1. **Run → Edit Configurations**
2. **Add New Configuration → Go Build**
3. Configure:
   - **Name**: Converso Whatsapp Api GO Dev
   - **Run kind**: Directory
   - **Directory**: `cmd/converso-whatsapp-api-go`
   - **Program arguments**: `-dev`
   - **Environment**: `WADEBUG=DEBUG`
   - **Working directory**: Project root

#### File Watchers (optional)

1. **Settings → Tools → File Watchers**
2. **Add → go fmt**
3. **Add → goimports**

---

## Code Conventions

### Package Structure
```go
// Each module must have:
package instance

// handler.go - HTTP handlers
type InstanceHandler struct {
    service InstanceService
}

func (h *InstanceHandler) Create(c *gin.Context) { }

// service.go - Business logic
type InstanceService interface {
    Create(data CreateInstanceDTO) (*Instance, error)
}

// repository.go - Database
type InstanceRepository interface {
    Save(instance *Instance) error
    FindByID(id string) (*Instance, error)
}

// model/instance_model.go - Structs
type Instance struct {
    Id   string
    Name string
}
```
### Nomenclature
```go
// Variables: camelCase
var instanceName string

// Constants: PascalCase or UPPER_CASE
const MaxRetries = 5
const DEFAULT_TIMEOUT = 30

// Structs: PascalCase
type InstanceConfig struct { }

// Interfaces: PascalCase + "er" suffix or descriptive name
type InstanceRepository interface { }
type MessageSender interface { }

// Methods: PascalCase
func (h *Handler) CreateInstance() { }

// Private functions: camelCase
func parseConfig() { }

// Public functions: PascalCase
func NewInstanceHandler() { }
```
### Comments
```go
// Package comments (in <package>_doc.go or in the main file)
// Package instance provides WhatsApp instance management.
package instance

// Exported function comments (required for Swagger)
// CreateInstance creates a new WhatsApp instance.
// 
// @Summary Create instance
// @Description Creates a new WhatsApp instance
// @Tags instance
// @Accept json
// @Produce json
// @Param data body CreateInstanceDTO true "Instance data"
// @Success 201 {object} Instance
// @Failure 400 {object} ErrorResponse
// @Router /instance/create [post]
func (h *InstanceHandler) CreateInstance(c *gin.Context) {
    // Implementation...
}

// Inline comments for complex logic
// Generates UUID v4 for unique identification
instanceID := uuid.New().String()
```
### Error Handling
```go
// Always return errors, don't panic
func CreateInstance(name string) (*Instance, error) {
    if name == "" {
        return nil, fmt.Errorf("name cannot be empty")
    }
    
    instance := &Instance{Name: name}
    if err := repository.Save(instance); err != nil {
        return nil, fmt.Errorf("failed to save instance: %w", err)
    }
    
    return instance, nil
}

// In HTTP handlers
func (h *Handler) Create(c *gin.Context) {
    var dto CreateDTO
    if err := c.ShouldBindJSON(&dto); err != nil {
        c.JSON(400, gin.H{"error": err.Error()})
        return
    }
    
    instance, err := h.service.Create(dto)
    if err != nil {
        logger.LogError("Failed to create instance: %v", err)
        c.JSON(500, gin.H{"error": "Internal server error"})
        return
    }
    
    c.JSON(201, instance)
}
```
### Logging
```go
import "converso-whatsapp-api-go/pkg/utils/logger"

// Log Levels
logger.LogInfo("Instance %s created successfully", instanceName)
logger.LogWarn("Webhook URL not configured for instance %s", instanceName)
logger.LogError("Failed to connect to database: %v", err)
logger.LogDebug("Processing message: %+v", message)
```
---

## Development Workflow

### 1. Create Branch
```bash
# Update main
git checkout main
git pull origin main

# Create feature branch
git checkout -b feature/nome-da-feature

# Or bugfix
git checkout -b fix/nome-do-bug
```
### 2. Develop
```bash
# Run in dev mode
make dev

# In another terminal, make changes to the code
# Server restarts automatically with hot-reload
```
### 3. Test Manually
```bash
# Test health check
curl http://localhost:4000/server/ok

# Create instance
curl -X POST http://localhost:4000/instance/create \
  -H "Content-Type: application/json" \
  -H "apikey: dev-key-12345" \
  -d '{"instanceName": "teste"}'

# Check Swagger
open http://localhost:4000/swagger/index.html
```
### 4. Format and Lint
```bash
# Format code
make fmt

# Lint
make lint
```
### 5. Update Swagger (if you changed endpoints)
```bash
# Generate documentation
make swagger

# Check if docs/ has been updated
git status
```
### 6. Commit
```bash
# Add changes
git add .

# Commit with descriptive message
git commit -m "feat: adiciona endpoint de listagem de instâncias

- Implementa GET /instance/list
- Adiciona paginação
- Atualiza documentação Swagger"

# Commit patterns:
# feat: new feature
# fix: bug fix
# docs: documentation
# refactor: refactoring
# cry: maintenance tasks
```
### 7. Push and Pull Request
```bash
# Push to origin
git push origin feature/nome-da-feature

# Create PR on GitLab/GitHub
# Fill in detailed description
# Wait for code review
```
---

## Next Steps

After complete setup:

1. **[How to Contribute](./contributing.md)** - Contribution process and PR
2. **[Debugging](./debugging.md)** - Troubleshooting and problem solving
3. **[Architecture](../core-concepts/architecture.md)** - Understand the architecture
4. **[API Overview](../api-guides/api-overview.md)** - Start developing on the API

---

## Additional Resources

- **Go Documentation**: https://go.dev/doc/
- **GORM**: https://gorm.io/docs/
- **Gin Framework**: https://gin-gonic.com/docs/
- **Whatsmeow**: https://github.com/tulir/whatsmeow
- **Swagger**: https://swagger.io/docs/

---

**Tip**: Use `make help` to see all available commands!

**Maintained by**: EvoAI Services Team  
**Version**: 1.0.0