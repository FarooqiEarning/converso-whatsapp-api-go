# Quick Start

Practical tutorial to configure your first WhatsApp instance and send messages via Converso Whatsapp Api GO.

## Prerequisites

- Converso WhatsApp API GO installed and running
- Configured API key (GLOBAL_API_KEY)
- Smartphone with active WhatsApp

If you have not installed it yet, see the [Installation Guide](./installation.md).

---

## 1. Check API

Confirm that the server is responding:
```bash
curl http://localhost:4000/server/ok
```
**Expected response:**
```json
{
  "status": "ok"
}
```
---

## 2. Create Instance

An instance represents a single WhatsApp connection. Create your first:
```bash
curl -X POST http://localhost:4000/instance/create \
  -H "Content-Type: application/json" \
  -H "apikey: SUA-GLOBAL-API-KEY" \
  -d '{
    "name": "minha-instancia",
    "token": "token-secreto-da-instancia"
  }'
```
> **Important:**
> - `apikey` header: Use the `GLOBAL_API_KEY` configured on the server
> - `token`: Create a unique token for this instance (will be used to authenticate requests from this instance)
> - `name`: Instance identifier name

**Answer:**
```json
{
  "message": "success",
  "data": {
    "instanceId": "uuid-gerado",
    "name": "minha-instancia",
    "token": "token-secreto-da-instancia",
    "status": "created"
  }
}
```
The instance has been created but is not yet authenticated with WhatsApp.

---

## 3. Authenticate via QR Code

### Start Connection
```bash
curl -X POST http://localhost:4000/instance/connect \
  -H "Content-Type: application/json" \
  -H "apikey: token-secreto-da-instancia"
```
> **Note:** Now use the instance's `token` in the `apikey` header (no longer the GLOBAL_API_KEY).

### Get QR Code

**Via browser:**
```
http://localhost:4000/instance/qr
```
(with the header `apikey: token-secreto-da-instance`)

**Via API:**
```bash
curl "http://localhost:4000/instance/qr" \
  -H "apikey: token-secreto-da-instancia"
```
### Scan on WhatsApp

1. Open WhatsApp on your smartphone
2. Access **More options (⋮)** → **Connected devices**
3. Tap **Connect a device**
4. Scan the displayed QR Code

The connection should be established in approximately 10 seconds.

---

## 4. Check Status

Confirm that the instance is connected:
```bash
curl "http://localhost:4000/instance/status" \
  -H "apikey: token-secreto-da-instancia"
```
**Response when connected:**
```json
{
  "message": "success",
  "data": {
    "instanceId": "uuid-da-instancia",
    "name": "minha-instancia",
    "status": "open",
    "profilePictureUrl": "https://...",
    "profileName": "Nome do Perfil"
  }
}
```
**Possible statuses:**
- `created` - Instance created, awaiting authentication
- `connecting` - Connection process in progress
- `open` - Connected and operational
- `close` - Disconnected

---

## 5. Send Message

### Text Message
```bash
curl -X POST http://localhost:4000/send/text \
  -H "Content-Type: application/json" \
  -H "apikey: token-secreto-da-instancia" \
  -d '{
    "number": "5511999999999",
    "text": "Mensagem de teste via Converso Whatsapp Api GO"
  }'
```
> **Note:** The instance is identified by the token in the `apikey` header. It is not necessary to send `instanceName` in the body.

**Number format:**
- DDI + DDD + Number (digits only)
- Example Brazil: `5511999999999` (55=Brazil, 11=São Paulo)

**Answer:**
```json
{
  "message": "success",
  "data": {
    "messageId": "3EB0...",
    "status": "sent"
  }
}
```
### Messaging with Media
```bash
curl -X POST http://localhost:4000/send/media \
  -H "Content-Type: application/json" \
  -H "apikey: token-secreto-da-instancia" \
  -d '{
    "number": "5511999999999",
    "mediaUrl": "https://exemplo.com/imagem.jpg",
    "caption": "Legenda da imagem"
  }'
```
### Message with Document
```bash
curl -X POST http://localhost:4000/send/media \
  -H "Content-Type: application/json" \
  -H "apikey: token-secreto-da-instancia" \
  -d '{
    "number": "5511999999999",
    "mediaUrl": "https://exemplo.com/documento.pdf",
    "fileName": "relatorio.pdf"
  }'
```
---

## Management Operations

### List Instances
```bash
curl "http://localhost:4000/instance/all" \
  -H "apikey: SUA-GLOBAL-API-KEY"
```
> **Note:** Use `GLOBAL_API_KEY` to list all instances.

### Instance Details
```bash
curl "http://localhost:4000/instance/info/uuid-da-instancia" \
  -H "apikey: SUA-GLOBAL-API-KEY"
```
> **Note:** Use the `instanceId` (UUID) of the instance in the URL.

### Disconnect
```bash
curl -X POST http://localhost:4000/instance/disconnect \
  -H "Content-Type: application/json" \
  -H "apikey: token-secreto-da-instancia"
```
### Reconnect (new QR Code)
```bash
curl -X POST http://localhost:4000/instance/reconnect \
  -H "Content-Type: application/json" \
  -H "apikey: token-secreto-da-instancia"
```
### Delete
```bash
curl -X DELETE "http://localhost:4000/instance/delete/uuid-da-instancia" \
  -H "apikey: SUA-GLOBAL-API-KEY"
```
> **Note:** Use the `GLOBAL_API_KEY` and the `instanceId` (UUID) to delete.

---

## Interactive Documentation (Swagger)

Access the Swagger interface to explore and test all endpoints:
```
http://localhost:4000/swagger/index.html
```
**Steps:**
1. Click **Authorize** at the top of the page
2. Enter your API key
3. Confirm authentication
4. Explore and test available endpoints

---

## Troubleshooting

### QR Code Expires

QR Code has limited validity (~60 seconds). If expired:
```bash
curl -X POST http://localhost:4000/instance/reconnect \
  -H "Content-Type: application/json" \
  -H "apikey: token-secreto-da-instancia"
```
### Instance Not Found

Check that you are using the correct token:
```bash
# List all instances
curl "http://localhost:4000/instance/all" \
  -H "apikey: SUA-GLOBAL-API-KEY"
```
### Message Not Delivered

**Checks:**

1. **Connection Status:**
```bash
curl "http://localhost:4000/instance/status" \
  -H "apikey: token-secreto-da-instancia"
```
Status must be `open`.

2. **Number format:**
   - Digits only (no spaces, hyphens or symbols)
   - Include DDI and DDD
   - Validate if the number exists on WhatsApp

3. **Server Logs:**
```bash
docker-compose logs -f converso-whatsapp-api-go
```
### Authentication Error

Check if you are sending the correct header:
```bash
-H "apikey: sua-chave-aqui"
```
Confirm the key configured in `docker-compose.yml` or `.env`.

---

## Next Steps

### API documentation

- **[Messages API](../api-guides/api-messages.md)** - All message types
- **[Groups API](../api-guides/api-groups.md)** - Group management
- **[Users API](../api-guides/api-users.md)** - Profiles and contacts
- **[Full Reference](../api-guides/api-overview.md)** - All endpoints

### Advanced Features

- **[Event System](../advanced-features/events-system.md)** - Webhooks and queues
- **[Webhooks](../advanced-features/webhooks.md)** - Receive notifications
- **[RabbitMQ](../advanced-features/rabbitmq.md)** - Asynchronous processing
- **[MinIO/S3](../advanced-features/minio.md)** - Media storage

### Deployment and Security

- **[Configuration](./configuration.md)** - Environment variables
- **[Docker Deployment](../production-deploy/docker-deployment.md)** - Deploy in production
- **[Security](../production-deploy/security.md)** - Good security practices

---

**Documentation Converso Whatsapp Api GO v1.0**