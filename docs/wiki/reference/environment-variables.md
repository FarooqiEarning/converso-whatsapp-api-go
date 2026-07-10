# Environment Variables

Quick reference of Converso Whatsapp Api GO environment variables.

For detailed documentation, see: [Configuration](../fundamentals/configuration.md)

---

## Mandatory

| Variable | Description | Example |
|----------|-----------|---------|
| `GLOBAL_API_KEY` | API Authentication Key | `df16caad-d0d2-41b2-bec5-75b90048a0db` |
| `DATABASE_SAVE_MESSAGES` | Save messages in the bank | `false` |

---

## Server

| Variable | Standard | Description |
|----------|-----------|-----------|
| `SERVER_PORT` | `4000` | HTTP Port |
| `CLIENT_NAME` | `converso-whatsapp-api` | Identifier name |
| `OS_NAME` | `Linux` | Operating system |

---

## Database

| Variable | Description |
|----------|-----------|
| `POSTGRES_AUTH_DB` | Connection string authentication bank |
| `POSTGRES_USERS_DB` | Connection string user bank |

**Format:**
```env
POSTGRES_AUTH_DB=postgresql://user:pass@host:5432/evogo_auth?sslmode=disable
POSTGRES_USERS_DB=postgresql://user:pass@host:5432/evogo_users?sslmode=disable
```
---

## Logs

QUERY LENGTH LIMIT EXCEEDED. MAX ALLOWED QUERY: 500 CHARS

---

## Connection and Behavior

| Variable | Standard | Description |
|----------|-----------|-----------|
| `CONNECT_ON_STARTUP` | `false` | Connect instances when starting server |
| `WEBHOOK_FILES` | `true` | Send media URLs in webhooks |
| `QRCODE_MAX_COUNT` | `5` | Maximum QR Code Attempts |
| `CHECK_USER_EXISTS` | `true` | Validate recipient before sending |

---

## Events

| Variable | Standard | Description |
|----------|-----------|-----------|
| `EVENT_IGNORE_GROUP` | `false` | Ignore group events |
| `EVENT_IGNORE_STATUS` | `true` | Ignore status/stories events |
| `WEBHOOK_URL` | - | URL for HTTP callbacks |

---

## RabbitMQ (AMQP)

| Variable | Description |
|----------|-----------|
| `AMQP_URL` | RabbitMQ connection URL |
| `AMQP_GLOBAL_ENABLED` | Enable global queues |
| `AMQP_GLOBAL_EVENTS` | Events to publish (separated by comma) |
| `AMQP_SPECIFIC_EVENTS` | Instance-specific events |

**Example:**
```env
AMQP_URL=amqp://user:pass@rabbitmq:5672/vhost
AMQP_GLOBAL_ENABLED=true
AMQP_GLOBAL_EVENTS=messages.upsert,messages.update,connection.update
```
---

## NATS

| Variable | Description |
|----------|-----------|
| `NATS_URL` | NATS Connection URL |
| `NATS_GLOBAL_ENABLED` | Enable global publishing |
| `NATS_GLOBAL_EVENTS` | Events to be published |

**Example:**
```env
NATS_URL=nats://nats:4222
NATS_GLOBAL_ENABLED=true
NATS_GLOBAL_EVENTS=messages.upsert,connection.update
```
---

##MinIO/S3

| Variable | Description |
|----------|-----------|
| `MINIO_ENABLED` | Enable S3-compatible storage |
| `MINIO_ENDPOINT` | Server Endpoint |
| `MINIO_ACCESS_KEY` | Access Key for authentication |
| `MINIO_SECRET_KEY` | Secret Key for authentication |
| `MINIO_BUCKET` | Bucket name |
| `MINIO_USE_SSL` | Use HTTPS |
| `MINIO_REGION` | Bucket Region (AWS) |

**Example:**
```env
MINIO_ENABLED=true
MINIO_ENDPOINT=localhost:9000
MINIO_ACCESS_KEY=minioadmin
MINIO_SECRET_KEY=minioadmin
MINIO_BUCKET=converso-whatsapp-api-media
MINIO_USE_SSL=false
MINIO_REGION=us-east-1
```
---

## HTTP Proxy

| Variable | Description |
|----------|-----------|
| `PROXY_HOST` | Proxy hostname |
| `PROXY_PORT` | Proxy port |
| `PROXY_USERNAME` | User (optional) |
| `PROXY_PASSWORD` | Password (optional) |

**Example:**
```env
PROXY_HOST=proxy.empresa.com
PROXY_PORT=8080
PROXY_USERNAME=usuario
PROXY_PASSWORD=senha
```
---

## Additional Resources

| Variable | Description |
|----------|-----------|
| `API_AUDIO_CONVERTER` | Audio Conversion Service URL |
| `API_AUDIO_CONVERTER_KEY` | Converter Authentication Key |

---

## WhatsApp Version (Advanced)

| Variable | Description |
|----------|-----------|
| `WHATSAPP_VERSION_MAJOR` | Major version of WhatsApp Web |
| `WHATSAPP_VERSION_MINOR` | Minor version of WhatsApp Web |
| `WHATSAPP_VERSION_PATCH` | Patch version of WhatsApp Web |

**⚠️ Attention**: Modifying the WhatsApp version may result in blocking. Leave empty to use automatic version.

---

## Complete Example
```env
# Mandatory
GLOBAL_API_KEY=df16caad-d0d2-41b2-bec5-75b90048a0db
DATABASE_SAVE_MESSAGES=false

# Server
SERVER_PORT=4000
CLIENT_NAME=converso-whatsapp-api
OS_NAME=Linux

# Database
POSTGRES_AUTH_DB=postgresql://postgres:senha@postgres:5432/evogo_auth?sslmode=disable
POSTGRES_USERS_DB=postgresql://postgres:senha@postgres:5432/evogo_users?sslmode=disable

# Logs
WADEBUG=INFO
LOGTYPE=console

# Behavior
CONNECT_ON_STARTUP=false
WEBHOOK_FILES=true
CHECK_USER_EXISTS=true
EVENT_IGNORE_STATUS=true

# Webhook
WEBHOOK_URL=https://seu-servidor.com/webhook

# RabbitMQ (optional)
AMQP_URL=amqp://admin:admin@rabbitmq:5672/default
AMQP_GLOBAL_ENABLED=true
AMQP_GLOBAL_EVENTS=messages.upsert,connection.update

# MinIO (optional)
MINIO_ENABLED=true
MINIO_ENDPOINT=minio:9000
MINIO_ACCESS_KEY=minioadmin
MINIO_SECRET_KEY=minioadmin
MINIO_BUCKET=converso-whatsapp-api-media
MINIO_USE_SSL=false
```
---

## Features

- **[Detailed Configuration](../fundamentals/configuration.md)** - Complete documentation of each variable
- **[.env.example](https://github.com/FarooqiEarning/converso-whatsapp-api-go/converso-whatsapp-api-go/blob/main/docker/examples/.env.example)** - Example file with all variables

---

**Documentation Converso Whatsapp Api GO v1.0**