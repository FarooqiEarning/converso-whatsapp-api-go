# Installation Guide

Converso Whatsapp Api GO installation methods for different environments.

## Index

- [Requirements](#requirements)
- [Installation with Docker (Recommended)](#installation-with-docker-recommended)
- [Local Installation](#local-installation)
- [Installation with Docker Swarm](#installation-with-docker-swarm)
- [Full Stack](#complete-stack)
- [Verification](#verification)
- [Troubleshooting](#troubleshooting)

---

## Requirements

### Docker (Recommended)

- Docker 20.10+
- Docker Compose 2.0+
- PostgreSQL 12+ (containerized)
- Minimum 1GB RAM
- Minimum 2GB disk

### Local Installation

-Go 1.24+
- PostgreSQL 12+
- Git
- Minimum 1GB RAM
- Minimum 2GB disk

### Options

- RabbitMQ - Queuing system
- NATS - Distributed messaging
- MinIO - Storage S3-compatible

---

## Installation with Docker (Recommended)

Simplest and most suitable method for production.

### 1. Get Files

**Option A: Clone repository**
```bash
git clone https://github.com/FarooqiEarning/converso-whatsapp-api-go/converso-whatsapp-api-go.git
cd converso-whatsapp-api-go
```
**Option B: Direct Download**
```bash
mkdir converso-whatsapp-api-go-deploy && cd converso-whatsapp-api-go-deploy

curl -o docker-compose.yml https://raw.githubusercontent.com/FarooqiEarning/converso-whatsapp-api-go/main/docker/examples/docker-compose.yml
curl -o init-db.sql https://raw.githubusercontent.com/FarooqiEarning/converso-whatsapp-api-go/main/docker/examples/init-db.sql
```
### 2. Configure API Key

Generate a secure key:
```bash
# Linux/Mac
uuidgen

# Python
python3 -c "import uuid; print(uuid.uuid4())"

# Example result: df16caad-d0d2-41b2-bec5-75b90048a0db
```
Edit `docker-compose.yml`:
```bash
nano docker-compose.yml
```
Find and replace:
```yaml
GLOBAL_API_KEY: "SUA-CHAVE-API-SEGURA-AQUI"
```
By:
```yaml
GLOBAL_API_KEY: "df16caad-d0d2-41b2-bec5-75b90048a0db"
```
### 3. Start Services
```bash
docker-compose up -d
```
Wait ~30 seconds for complete initialization.

### 4. Check Logs
```bash
# Converso WhatsApp API GO
docker-compose logs -f converso-whatsapp-api-go

# PostgreSQL
docker-compose logs -f postgres
```
### 5. Access Application

- **API**: http://localhost:4000
- **Swagger**: http://localhost:4000/swagger/index.html
- **Health Check**: http://localhost:4000/server/ok

---

## Local Installation

For development environments.

### 1. Install PostgreSQL

**Ubuntu/Debian:**
```bash
sudo apt-get update
sudo apt-get install postgresql postgresql-contrib
```
**macOS:**
```bash
brew install postgresql@15
brew services start postgresql@15
```
**Windows:**  
Download: https://www.postgresql.org/download/windows/

### 2. Configure Database
```bash
sudo -u postgres psql
```

```sql
CREATE DATABASE evogo_auth;
CREATE DATABASE evogo_users;
\q
```
### 3. Install Go

Download: https://go.dev/dl/

Check:
```bash
go version
```
### 4. Clone Repository
```bash
git clone https://github.com/FarooqiEarning/converso-whatsapp-api-go/converso-whatsapp-api-go.git
cd converso-whatsapp-api-go
```
### 5. Install Dependencies
```bash
go mod download
```
Or:
```bash
make deps
```
### 6. Configure Environment
```bash
cp .env.example .env
nano .env
```
Minimum configuration:
```env
SERVER_PORT=4000
GLOBAL_API_KEY=sua-chave-gerada

POSTGRES_AUTH_DB=postgresql://postgres:postgres@localhost:5432/evogo_auth?sslmode=disable
POSTGRES_USERS_DB=postgresql://postgres:postgres@localhost:5432/evogo_users?sslmode=disable
DATABASE_SAVE_MESSAGES=false

WADEBUG=DEBUG
LOGTYPE=console
CONNECT_ON_STARTUP=false
WEBHOOK_FILES=true
OS_NAME=Linux
```
### 7. Execute

**Development mode:**
```bash
make dev
```
Or:
```bash
go run cmd/converso-whatsapp-api-go/main.go -dev
```
**Build production:**
```bash
make build-local
./build/converso-whatsapp-api-go
```
---

## Installation with Docker Swarm

For environments with high availability.

### 1. Initialize Swarm
```bash
docker swarm init
```
### 2. Create Resources
```bash
docker volume create converso-whatsapp-api_go_data
docker volume create converso-whatsapp-api_go_logs
docker network create --driver overlay network_public
```
### 3. Configure Stack
```bash
cp docker/examples/docker-compose.swarm.yml ./docker-compose.swarm.yml
nano docker-compose.swarm.yml
```
Configure:
- `GLOBAL_API_KEY`
- `POSTGRES_AUTH_DB`
- `POSTGRES_USERS_DB`
- Traefik Labels (if applicable)

### 4. Deploy
```bash
docker stack deploy -c docker-compose.swarm.yml converso-whatsapp-api
```
### 5. Check
```bash
docker service ls
docker service logs converso-whatsapp-api_converso-whatsapp-api_go -f
```
---

## Full Stack

Including RabbitMQ, MinIO and NATS.
```bash
curl -o docker-compose-full.yml https://raw.githubusercontent.com/FarooqiEarning/converso-whatsapp-api-go/main/docker/examples/docker-compose.full.yml

nano docker-compose-full.yml  # Configurar API Key

docker-compose -f docker-compose-full.yml up -d
```
**Services included:**

| Service | Door | Function |
|---------|-------|--------|
| Converso WhatsApp API GO | 4000 | Main API |
| PostgreSQL | 5432 | Database |
| RabbitMQ | 5672, 15672 | Message queues |
| MinIO | 9000, 9001 | Object storage |
| NATS | 4222 | Messaging (optional) |

**Accesses:**

- Converso WhatsApp API GO: http://localhost:4000
- Swagger: http://localhost:4000/swagger/index.html
- RabbitMQ: http://localhost:15672 (admin/admin)
- MinIO: http://localhost:9001 (minioadmin/minioadmin)

**MinIO configuration (first time):**

1. Go to http://localhost:9001
2. Login: minioadmin / minioadmin
3. Create bucket: `converso-whatsapp-api-media`
4. Configure access policy

---

## Verification

### Health Check
```bash
curl http://localhost:4000/server/ok
```
Expected answer:
```json
{
  "status": "ok"
}
```
### Swagger UI

Visit: http://localhost:4000/swagger/index.html

### Create Test Instance
```bash
curl -X POST http://localhost:4000/instance/create \
  -H "Content-Type: application/json" \
  -H "apikey: sua-chave-api-global" \
  -d '{
    "name": "teste",
    "token": "token-unico-para-esta-instancia"
  }'
```
> **Note:** Use `GLOBAL_API_KEY` in the header and provide `name` + `token` in the body.

### Check Logs

**Docker:**
```bash
docker-compose logs -f converso-whatsapp-api-go
```
**Location:**
```bash
tail -f logs/converso-whatsapp-api-go.log
```
---

## Troubleshooting

### Connection Refused (PostgreSQL)

**Diagnosis:**
```bash
docker-compose ps postgres
# Or location:
sudo systemctl status postgresql
```
**Check databases:**
```bash
docker-compose exec postgres psql -U postgres -c "\l"
```
### Port in Use

Change port in `docker-compose.yml`:
```yaml
ports:
  - "4001:4000"
```
Access via: http://localhost:4001

### Container Restarting

**View logs:**
```bash
docker-compose logs converso-whatsapp-api-go
```
**Common causes:**
- `GLOBAL_API_KEY` not defined
- PostgreSQL not accessible
- Incorrect credentials

### Volume Permissions
```bash
mkdir -p logs dbdata
chmod 777 logs dbdata
```
Or use bind mounts:
```yaml
volumes:
  - ./logs:/app/logs
  - ./dbdata:/app/dbdata
```
### MinIO Bucket Does Not Exist

1. Access console: http://localhost:9001
2. Login: minioadmin / minioadmin
3. Create bucket: `converso-whatsapp-api-media`

Or via CLI:
```bash
docker-compose exec minio mc mb /data/converso-whatsapp-api-media
```
---

## Useful Commands

### Docker Compose
```bash
# Start
docker-compose up -d

# To stop
docker-compose stop

# Restart
docker-compose restart

# Status
docker-compose ps

# Logs
docker-compose logs -f

# Remove
docker-compose down

# To update
docker-compose pull
docker-compose up -d
```
### Docker Swarm
```bash
# List services
docker service ls

# Logs
docker service logs converso-whatsapp-api_converso-whatsapp-api_go -f

# Climb
docker service scale converso-whatsapp-api_converso-whatsapp-api_go=3

# To update
docker service update --image evoapicloud/converso-whatsapp-api-go:latest converso-whatsapp-api_converso-whatsapp-api_go

# Remove
docker stack rm converso-whatsapp-api
```
---

## Next Steps

- **[Configuration](./configuration.md)** - Environment variables
- **[Quickstart](./quickstart.md)** - First instance
- **[API Overview](../api-guides/api-overview.md)** - API Structure
- **[Docker Deployment](../production-deploy/docker-deployment.md)** - Advanced deployment

---

## Example Files

Available in `docker/examples/`:

- [docker-compose.yml](../../../docker/examples/docker-compose.yml)
- [docker-compose.swarm.yml](../../../docker/examples/docker-compose.swarm.yml)
- [docker-compose.full.yml](../../../docker/examples/docker-compose.full.yml)
- [init-db.sql](../../../docker/examples/init-db.sql)
- [.env.example](../../../docker/examples/.env.example)

---

**Documentation Converso Whatsapp Api GO v1.0**