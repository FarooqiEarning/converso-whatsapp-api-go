# API Overview

Complete guide to using the Converso Whatsapp Api GO REST API.

## Base URL
```
http://localhost:4000
```
## Authentication

All requests need the `apikey` header:
```bash
curl -H "apikey: SUA-CHAVE-API" http://localhost:4000/endpoint
```
**Types of API Key**:
- **GLOBAL_API_KEY**: Configured in the environment variable, used for administrative operations (create/delete instances)
- **Instance Token**: Defined when creating the instance, used for instance operations (sending messages, connecting, etc.)

## Request Format

### Content-Type
```
Content-Type: application/json
```
### Request Example
```bash
curl -X POST http://localhost:4000/instance/create \
  -H "Content-Type: application/json" \
  -H "apikey: GLOBAL_API_KEY" \
  -d '{
    "name": "teste",
    "token": "token-teste-123"
  }'
```
## Response Format

### Success (HTTP 200/201)
```json
{
  "message": "success",
  "data": {
    "id": "uuid-abc-123",
    "name": "teste",
    "token": "token-teste-123",
    "connected": false
  }
}
```
### Error (HTTP 4xx/5xx)
```json
{
  "error": "Instance not found",
  "message": "A instância especificada não existe"
}
```
## HTTP Status Codes

| Code | Meaning |
|--------|-------------|
| 200 | OK - Request successful |
| 201 | Created - Resource created successfully |
| 400 | Bad Request - Invalid data |
| 401 | Unauthorized - Invalid API key |
| 404 | Not Found - Resource not found |
| 500 | Internal Server Error - Server error |

## API Structure

The API is organized into modules:

### Instances
Manage WhatsApp connections
- `POST /instance/create` - Create instance
- `POST /instance/connect` - Connect via QR Code
- `GET /instance/status` - View status
- `DELETE /instance/delete/:id` - Delete

### Messages
Send and manage messages
- `POST /send/text` - Plain text
- `POST /send/link` - Link with preview
- `POST /send/media` - Media (image, video, audio, document)
- `POST /send/sticker` - Sticker/sticker
- `POST /send/location` - Location
- `POST /send/contact` - Contact
- `POST /send/poll` - Poll
- `POST /send/button` - Interactive buttons
- `POST /send/list` - List of options

### Manage Messages
Interact with sent/received messages
- `POST /message/react` - React to message
- `POST /message/markread` - Mark as read
- `POST /message/delete` - Delete for everyone
- `POST /message/edit` - Edit message
- `POST /message/presence` - Set presence (typing, recording)
- `POST /message/downloadmedia` - Download media
- `POST /message/status` - View delivery status

QUERY LENGTH LIMIT EXCEEDED. MAX ALLOWED QUERY: 500 CHARS

QUERY LENGTH LIMIT EXCEEDED. MAX ALLOWED QUERY: 500 CHARS

###Chats
Manage conversations
- `POST /chat/pin` - Pin conversation
- `POST /chat/unpin` - Unpin conversation
- `POST /chat/archive` - Archive conversation
- `POST /chat/unarchive` - Unarchive
- `POST /chat/mute` - Mute notifications
- `POST /chat/unmute` - Reactivate notifications
- `POST /chat/history-sync` - Request history sync

### Labels
Organize conversations with tags
- `POST /label/chat` - Add label to chat
- `POST /label/message` - Add label to message
- `POST /label/edit` - Create/edit label
- `GET /label/list` - List all labels
- `POST /unlabel/chat` - Remove chat label
- `POST /unlabel/message` - Remove message label

### Calls
Manage calls
- `POST /call/reject` - Reject call

### Newsletter (Channels)
Manage newsletters/channels
- `POST /newsletter/create` - Create newsletter
- `GET /newsletter/list` - List newsletters
- `POST /newsletter/info` - Newsletter information
- `POST /newsletter/link` - Get invite link
- `POST /newsletter/subscribe` - Subscribe
- `POST /newsletter/messages` - View messages

### Community
Manage communities
- `POST /community/create` - Create community
- `POST /community/add` - Add group to community
- `POST /community/remove` - Remove group from community

## Common Parameters

### number
WhatsApp number (DDI + DDD + Number)
- Format: Digits only
- Example: `"5511999999999"` (Brazil)
- Example: `"1234567890"` (USA)

## Number Format

### Individual Number
```json
{
  "number": "5511999999999"
}
```
### Group
```json
{
  "number": "120363XXXXXXXXXX@g.us"
}
```
Converso Whatsapp Api GO automatically formats numbers when necessary.

## Pagination

Endpoints that return lists support pagination:
```bash
GET /endpoint?page=1&limit=50
```
##WebSocket

To receive real-time events via WebSocket:
```
ws://localhost:4000/ws?token=SUA-CHAVE-API&instanceId=minha-instancia
```
## Webhooks

Configure webhooks via environment variable:
```env
WEBHOOK_URL=https://seu-servidor.com/webhook
```
Events will be sent via POST to the configured URL.

## Rate Limiting

There is currently no rate limiting configured, but it is recommended:
- Maximum 50 requests per second per instance
- Wait for a response before sending the next message

## Swagger/OpenAPI

Interactive documentation available at:
```
http://localhost:4000/swagger/index.html
```
Swagger Features:
- Test endpoints directly
- View all parameters
- Request/response examples
- Integrated authentication

## Practical Examples

### Create and Connect Instance
```bash
# 1. Create instance (uses GLOBAL_API_KEY)
curl -X POST http://localhost:4000/instance/create \
  -H "Content-Type: application/json" \
  -H "apikey: GLOBAL_API_KEY" \
  -d '{
    "name": "vendas",
    "token": "token-vendas-123"
  }'

# 2. Connect (uses instance token)
curl -X POST http://localhost:4000/instance/connect \
  -H "Content-Type: application/json" \
  -H "apikey: token-vendas-123" \
  -d '{
    "webhookUrl": "https://meu-servidor.com/webhook"
  }'

# 3. View QR Code (uses instance token)
curl -X GET http://localhost:4000/instance/qr \
  -H "apikey: token-vendas-123"
```
### Send Message with Media
```bash
curl -X POST http://localhost:4000/send/media \
  -H "Content-Type: application/json" \
  -H "apikey: token-vendas-123" \
  -d '{
    "number": "5511999999999",
    "url": "https://exemplo.com/produto.jpg",
    "type": "image",
    "caption": "Confira nosso produto!"
  }'
```
### Create Group
```bash
curl -X POST http://localhost:4000/group/create \
  -H "Content-Type: application/json" \
  -H "apikey: token-vendas-123" \
  -d '{
    "name": "Equipe de Vendas",
    "participants": ["5511999999999", "5511888888888"]
  }'
```
## Good Practices

### 1. Validate Numbers
Use `/user/check` to check if number exists on WhatsApp

### 2. Manage Errors
Always handle HTTP 4xx and 5xx errors

### 3. Use Webhooks
To receive messages, configure webhooks instead of polling

### 4. Multiple Instances
Use one instance per WhatsApp number

### 5. Logs
Configure logs appropriately for debugging

## Troubleshooting

### Error 401 Unauthorized
Check if the `apikey` is correct

### Error 404 Instance not found
Make sure you created the instance first

### Message not sent
1. Check connection status
2. Confirm number format
3. Check if the number exists on WhatsApp

## Next Steps

- [Instances API](./api-instances.md) - Manage instances
- [Messages API](./api-messages.md) - Send messages
- [Groups API](./api-groups.md) - Manage groups
- [Events System](../advanced-features/events-system.md) - Webhooks and events

---

**Tip**: Use Swagger to explore all available endpoints!