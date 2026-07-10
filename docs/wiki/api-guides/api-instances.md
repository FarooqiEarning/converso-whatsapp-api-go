# Instance API

Complete documentation of endpoints to manage WhatsApp instances.

## Overview

An **instance** represents an individual connection to WhatsApp. Each instance maintains its own independent session, authentication, and settings.

**Important**: Most routes identify the instance automatically through the `apikey` header (instance token). Only administrative routes use `:instanceId` in the URL and require `GLOBAL_API_KEY` configured in the environment.

##Available Endpoints

### Basic Management (Administrative - uses GLOBAL_API_KEY)
- `POST /instance/create` - Create new instance
- `GET /instance/all` - List all instances
- `GET /instance/info/:instanceId` - Instance information
- `DELETE /instance/delete/:instanceId` - Delete instance

### Connection (uses instance token)
- `POST /instance/connect` - Connect via QR Code
- `GET /instance/qr` - Get QR Code
- `POST /instance/pair` - Connect via pairing code
- `GET /instance/status` - Connection status
- `POST /instance/disconnect` - Disconnect
- `POST /instance/reconnect` - Reconnect
- `DELETE /instance/logout` - Log out

### Advanced Management (Administrative - uses GLOBAL_API_KEY)
- `POST /instance/proxy/:instanceId` - Configure proxy
- `DELETE /instance/proxy/:instanceId` - Remove proxy
- `POST /instance/forcereconnect/:instanceId` - Force reconnection
- `GET /instance/logs/:instanceId` - Get logs
- `GET /instance/:instanceId/advanced-settings` - Advanced settings
- `PUT /instance/:instanceId/advanced-settings` - Update settings

---

## Create Instance

Creates a new WhatsApp instance.

### Endpoint
```
POST /instance/create
```
###Headers
```
Content-Type: application/json
apikey: SUA-GLOBAL-API-KEY
```
**⚠️ Attention**: This route uses the `GLOBAL_API_KEY` (environment variable), not the instance token.

###Body
```json
{
  "name": "vendas",
  "token": "token-seguro-unico",
  "webhook": "https://seu-servidor.com/webhook",
  "webhookEvents": ["messages.upsert", "connection.update"],
  "proxy": {
    "host": "proxy.exemplo.com",
    "port": "8080",
    "username": "usuario",
    "password": "senha"
  }
}
```
### Parameters

| Field | Type | Mandatory | Description |
|-------|------|-------------|-----------|
| name | string | ✅ Yes | Unique instance name |
| token | string | ✅ Yes | Instance authentication token |
| webhook | string | ❌ No | URL to receive webhooks |
| webhookEvents | array | ❌ No | Webhook-specific events |
| proxy | object | ❌ No | ProxyConfiguration |

### Response Success (200)
```json
{
  "message": "success",
  "data": {
    "name": "vendas",
    "token": "token-seguro-unico",
    "webhook": "https://seu-servidor.com/webhook",
    "status": "created",
    "createdAt": "2025-01-15T10:30:00Z"
  }
}
```
### Error Response (400)
```json
{
  "error": "name is required"
}
```
### cURL example
```bash
curl -X POST http://localhost:4000/instance/create   -H "Content-Type: application/json"   -H "apikey: SUA-CHAVE-API"   -d '{
    "name": "vendas",
    "token": "meu-token-seguro"
  }'
```
---

## Connect Instance

Starts the connection process via QR Code.

### Endpoint
```
POST /instance/connect
```
###Headers
```
Content-Type: application/json
apikey: TOKEN-DA-INSTANCIA
```
**⚠️ Attention**: Use the `token` you defined when creating the instance, NOT the `GLOBAL_API_KEY`.

###Body
```json
{
  "webhookUrl": "https://seu-servidor.com/webhook",
  "subscribe": ["messages.upsert", "connection.update"]
}
```
### Response Success (200)
```json
{
  "message": "success",
  "data": {
    "jid": "5511999999999@s.whatsapp.net",
    "webhookUrl": "https://seu-servidor.com/webhook",
    "eventString": "messages.upsert,connection.update"
  }
}
```
### cURL example
```bash
curl -X POST http://localhost:4000/instance/connect \
  -H "Content-Type: application/json" \
  -H "apikey: token-da-instancia-vendas" \
  -d '{
    "webhookUrl": "https://seu-servidor.com/webhook",
    "subscribe": ["messages.upsert"]
  }'
```
---

## Get QR Code

Returns the QR Code to scan with WhatsApp.

### Endpoint
```
GET /instance/qr
```
###Headers
```
apikey: TOKEN-DA-INSTANCIA
```
**Important**: The instance is automatically identified by the token in the header.

### Response Success (200)
```json
{
  "message": "success",
  "data": {
    "qrcode": "2@abcd1234...",
    "code": "data:image/png;base64,iVBORw0KGgoAAAANSUhEUg..."
  }
}
```
### cURL example
```bash
curl "http://localhost:4000/instance/qr" \
  -H "apikey: token-da-instancia-vendas"
```
---

## Connect via Pairing Code

Connect using an 8-digit code instead of a QR Code.

### Endpoint
```
POST /instance/pair
```
###Headers
```
Content-Type: application/json
apikey: TOKEN-DA-INSTANCIA
```
###Body
```json
{
  "phone": "5511999999999"
}
```
### Response Success (200)
```json
{
  "message": "success",
  "data": {
    "code": "12345678"
  }
}
```
### How to Use
1. Make the request with your number
2. Receive the 8-digit code
3. On WhatsApp: Connected devices > Connect device > Connect with phone number
4. Enter the code received

### cURL example
```bash
curl -X POST http://localhost:4000/instance/pair \
  -H "Content-Type: application/json" \
  -H "apikey: token-da-instancia-vendas" \
  -d '{"phone": "5511999999999"}'
```
---

## Connection Status

Checks the current status of the instance.

### Endpoint
```
GET /instance/status
```
###Headers
```
apikey: TOKEN-DA-INSTANCIA
```
### Response Success (200)
```json
{
  "message": "success",
  "data": {
    "connected": true,
    "loggedIn": true,
    "name": "Minha Empresa",
    "myJid": "5511999999999@s.whatsapp.net"
  }
}
```
### Possible Statuses
- `connected: false, loggedIn: false` - Instance created but not connected
- `connected: true, loggedIn: false` - Connecting (waiting for QR Code)
- `connected: true, loggedIn: true` - Logged in and active
- `connected: false, loggedIn: true` - Valid session but temporarily disconnected

### cURL example
```bash
curl "http://localhost:4000/instance/status" \
  -H "apikey: token-da-instancia-vendas"
```
---

## List All Instances

Returns all registered instances.

### Endpoint
```
GET /instance/all
```
###Headers
```
apikey: SUA-GLOBAL-API-KEY
```
**⚠️ Attention**: This route uses the `GLOBAL_API_KEY` (administrative).

### Response Success (200)
```json
{
  "message": "success",
  "data": [
    {
      "id": "abc123",
      "name": "vendas",
      "connected": true,
      "jid": "5511999999999@s.whatsapp.net"
    },
    {
      "id": "def456",
      "name": "suporte",
      "connected": false,
      "jid": null
    }
  ]
}
```
### cURL example
```bash
curl "http://localhost:4000/instance/all" \
  -H "apikey: SUA-GLOBAL-API-KEY"
```
---

## Instance Information

Gets detailed information for a specific instance.

### Endpoint
```
GET /instance/info/:instanceId
```
###Headers
```
apikey: SUA-GLOBAL-API-KEY
```
**⚠️ Attention**: This route uses the `GLOBAL_API_KEY` (administrative) and the instance ID in the path.

### Response Success (200)
```json
{
  "message": "success",
  "data": {
    "id": "abc123",
    "name": "vendas",
    "token": "token-seguro",
    "webhook": "https://seu-servidor.com/webhook",
    "events": "messages.upsert,connection.update",
    "connected": true,
    "jid": "5511999999999@s.whatsapp.net",
    "createdAt": "2025-01-15T10:30:00Z"
  }
}
```
### cURL example
```bash
curl "http://localhost:4000/instance/info/vendas" \
  -H "apikey: SUA-GLOBAL-API-KEY"
```
---

## Disconnect Instance

Disconnects the instance but keeps the data.

### Endpoint
```
POST /instance/disconnect
```
###Headers
```
apikey: TOKEN-DA-INSTANCIA
```
###Body
```json
{}
```
**Note**: The body can be empty. The instance is identified by the apikey header.

### Response Success (200)
```json
{
  "message": "success"
}
```
### cURL example
```bash
curl -X POST http://localhost:4000/instance/disconnect \
  -H "Content-Type: application/json" \
  -H "apikey: token-da-instancia-vendas" \
  -d '{}'
```
---

## Reconnect Instance

Reconnects a disconnected instance.

### Endpoint
```
POST /instance/reconnect
```
###Headers
```
apikey: TOKEN-DA-INSTANCIA
```
###Body
```json
{}
```
### Response Success (200)
```json
{
  "message": "success"
}
```
### cURL example
```bash
curl -X POST http://localhost:4000/instance/reconnect \
  -H "Content-Type: application/json" \
  -H "apikey: token-da-instancia-vendas" \
  -d '{}'
```
---

##Logout

Log out completely, removing the WhatsApp session.

### Endpoint
```
DELETE /instance/logout
```
###Headers
```
apikey: TOKEN-DA-INSTANCIA
```
###Body
```json
{}
```
### Response Success (200)
```json
{
  "message": "success"
}
```
**⚠️ Attention**: After logging out, you will need to scan the QR Code again.

### cURL example
```bash
curl -X DELETE http://localhost:4000/instance/logout \
  -H "Content-Type: application/json" \
  -H "apikey: token-da-instancia-vendas" \
  -d '{}'
```
---

## Delete Instance

Completely removes the instance and all its data.

### Endpoint
```
DELETE /instance/delete/:instanceId
```
###Headers
```
apikey: SUA-GLOBAL-API-KEY
```
**⚠️ Attention**: This route uses the `GLOBAL_API_KEY` (administrative). This action is irreversible!

### Response Success (200)
```json
{
  "message": "success"
}
```
### cURL example
```bash
curl -X DELETE "http://localhost:4000/instance/delete/vendas" \
  -H "apikey: SUA-GLOBAL-API-KEY"
```
---

## Configure Proxy

Configure HTTP proxy for the instance.

### Endpoint
```
POST /instance/proxy/:instanceId
```
###Headers
```
Content-Type: application/json
apikey: SUA-GLOBAL-API-KEY
```
###Body
```json
{
  "host": "proxy.exemplo.com",
  "port": "8080",
  "username": "usuario",
  "password": "senha"
}
```
### Response Success (200)
```json
{
  "message": "success",
  "data": {
    "host": "proxy.exemplo.com",
    "port": "8080",
    "hasAuth": true
  }
}
```
### cURL example
```bash
curl -X POST "http://localhost:4000/instance/proxy/vendas" \
  -H "Content-Type: application/json" \
  -H "apikey: SUA-GLOBAL-API-KEY" \
  -d '{
    "host": "proxy.exemplo.com",
    "port": "8080",
    "username": "usuario",
    "password": "senha"
  }'
```
---

## Remove Proxy

Remove proxy configuration from the instance.

### Endpoint
```
DELETE /instance/proxy/:instanceId
```
###Headers
```
apikey: SUA-GLOBAL-API-KEY
```
### Response Success (200)
```json
{
  "message": "success"
}
```
### cURL example
```bash
curl -X DELETE "http://localhost:4000/instance/proxy/vendas" \
  -H "apikey: SUA-GLOBAL-API-KEY"
```
---

## Force Reconnection

Force reconnection with specific number (useful for troubleshooting).

### Endpoint
```
POST /instance/forcereconnect/:instanceId
```
###Headers
```
Content-Type: application/json
apikey: SUA-GLOBAL-API-KEY
```
###Body
```json
{
  "number": "5511999999999"
}
```
### Response Success (200)
```json
{
  "message": "success"
}
```
### cURL example
```bash
curl -X POST "http://localhost:4000/instance/forcereconnect/vendas" \
  -H "Content-Type: application/json" \
  -H "apikey: SUA-GLOBAL-API-KEY" \
  -d '{"number": "5511999999999"}'
```
---

## Get Logs

Get instance logs.

### Endpoint
```
GET /instance/logs/:instanceId?start_date=DATA&end_date=DATA&level=NIVEL&limit=N
```
###Headers
```
apikey: SUA-GLOBAL-API-KEY
```
### Query Parameters
| Parameter | Type | Required | Description |
|-----------|------|-------------|-----------|
| start_date | string | ❌ No | Start date (YYYY-MM-DD) |
| end_date | string | ❌ No | End date (YYYY-MM-DD) |
| level | string | ❌ No | Log level (INFO, DEBUG, ERROR) |
| limit | integer | ❌ No | Number of records (default: 100) |

### Response Success (200)
```json
[
  {
    "timestamp": "2025-01-15T10:30:00Z",
    "level": "INFO",
    "message": "Instance connected successfully",
    "instanceId": "vendas"
  }
]
```
### cURL example
```bash
curl "http://localhost:4000/instance/logs/vendas?start_date=2025-01-01&limit=50" \
  -H "apikey: SUA-GLOBAL-API-KEY"
```
---

## Advanced Settings

### Get Settings
```
GET /instance/:instanceId/advanced-settings
```
###Headers
```
apikey: SUA-GLOBAL-API-KEY
```
### Reply (200)
```json
{
  "rejectCall": false,
  "msgCall": "Não estou disponível para chamadas",
  "groupsIgnore": true,
  "alwaysOnline": false,
  "readMessages": false,
  "readStatus": false,
  "syncFullHistory": false
}
```
### Update Settings
```
PUT /instance/:instanceId/advanced-settings
```
###Headers
```
Content-Type: application/json
apikey: SUA-GLOBAL-API-KEY
```
###Body
```json
{
  "rejectCall": true,
  "msgCall": "Por favor, envie mensagem",
  "groupsIgnore": false,
  "alwaysOnline": true,
  "readMessages": true,
  "readStatus": true,
  "syncFullHistory": false
}
```
### cURL example
```bash
curl -X PUT "http://localhost:4000/instance/vendas/advanced-settings" \
  -H "Content-Type: application/json" \
  -H "apikey: SUA-GLOBAL-API-KEY" \
  -d '{
    "rejectCall": true,
    "alwaysOnline": true
  }'
```
---

## Complete Usage Flow

### 1. Create Instance (Administrative)
```bash
curl -X POST http://localhost:4000/instance/create \
  -H "Content-Type: application/json" \
  -H "apikey: SUA-GLOBAL-API-KEY" \
  -d '{
    "name": "vendas",
    "token": "token-vendas-123"
  }'
```
### 2. Connect (Using Instance Token)
```bash
curl -X POST http://localhost:4000/instance/connect \
  -H "Content-Type: application/json" \
  -H "apikey: token-vendas-123" \
  -d '{
    "webhookUrl": "https://meu-servidor.com/webhook",
    "subscribe": ["messages.upsert"]
  }'
```
### 3. Get QR Code
```bash
curl "http://localhost:4000/instance/qr" \
  -H "apikey: token-vendas-123"
```
### 4. Scan QR Code with WhatsApp

Open WhatsApp → Connected devices → Connect a device → Scan QR Code

### 5. Check Status
```bash
curl "http://localhost:4000/instance/status" \
  -H "apikey: token-vendas-123"
```
---

## Good Practices

### 1. Token Management

**GLOBAL_API_KEY**:
- Use for administrative routes (create, delete, list instances)
- Keep it secret (environment variable)
- Never expose in frontend code
- Rotate periodically

**Instance Token**:
- Defines when creating the instance (`token` in the body)
- Use for instance-specific operations (send messages, get status)
- A unique token per instance
- Use UUIDs: `uuidgen` or `python3 -c "import uuid; print(uuid.uuid4())"`

### 2. Instance Name
- Use descriptive and unique names
- Only letters, numbers and hyphen
- Example: `company-sales`, `support-01`

### 3. Webhooks
- Configure webhook to receive events in real time
- Use HTTPS in production
- Validate received events
- Return status 200 quickly

### 4. Management
- Monitor the status of instances regularly
- Configure automatic reconnection if necessary
- Keep logs for debugging
- Use advanced settings as needed

---

## Common Errors

### "not authorized"
**Cause**: Incorrect or missing API key
**Solution**:
- Administrative routes: Use `GLOBAL_API_KEY`
- Operation routes: Use instance token

### "instance not found"
**Cause**: Instance does not exist or incorrect token
**Solution**: Check that the instance was created and is using the correct token

### "name is required"
**Cause**: Mandatory field not sent
**Solution**: Include all required fields in the body

### QR Code Expires
**Cause**: QR Code is valid for ~40 seconds
**Solution**: Use `/instance/reconnect` to generate new QR

### "session already logged in"
**Cause**: Tried to obtain QR Code from already connected instance
**Solution**: Instance is already connected, no QR Code required

---

## Next Steps

- [Messages API](./api-messages.md) - Send different types of messages
- [User API](./api-user.md) - Manage profile and contacts
- [Events System](../advanced-features/events-system.md) - Webhooks and events
- [Configuration](../fundamentals/configuration.md) - Environment variables

---

**Tip**: Use Swagger at `http://localhost:4000/swagger/index.html` to test endpoints interactively!