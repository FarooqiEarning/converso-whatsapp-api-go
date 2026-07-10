# WhatsApp Instances

How WhatsApp connections work in Converso Whatsapp Api GO - explained simply.

## 📋 Index

- [What is an Instance](#what-is-an-instance)
- [Instance Information](#instance-information)
- [Instance States](#instance-states)
- [Life Cycle](#life-cycle)
- [Advanced Settings](#advanced-settings)
- [Event System](#event-system)
- [Proxy](#proxy)
- [Good Practices](#good-practices)

---

## What is an Instance

An **instance** is an independent connection to WhatsApp. Think of it like this:

### Cell Phone Analogy

Imagine that each instance is like a separate cell phone:
- 📱 Cell phone 1 = "sales" instance
- 📱 Cell phone 2 = "support" instance  
- 📱 Cell phone 3 = "marketing" instance

Each:
- Have your own WhatsApp number
- Send and receive messages independently
- Does not interfere with others
- Has its own settings

###Features

**Isolation**: Each instance is completely separate
- Do not share messages
- Do not share contacts
- Do not share settings

**Persistence**: The connection is saved
- If the server restarts, it automatically reconnects
- No need to scan QR Code again
- Session saved securely

**Multi-Device**: Uses the WhatsApp Web protocol
- Works like WhatsApp on the computer
- Do not disconnect your cell phone
- Up to 4 devices per number

---

##Instance Information

### Basic Data

Every instance has this information:

**id** - Unique identifier (like a CPF)
```
Exemplo: abc-123-def-456
```
**name** - Friendly name
```
Exemplo: "vendas", "suporte", "atendimento-24h"
Deve ser único no sistema
```
**token** - Access key
```
Exemplo: "token-vendas-secreto-123"
Usado para autenticar requisições
Deve ser único no sistema
```
**jid** - WhatsApp ID (your number)
```
Formato: 5511999999999@s.whatsapp.net
Só aparece depois de conectar
```
**connected** - Are you connected?
```
true = Conectado e funcionando
false = Desconectado
```
**qrcode** - QR Code to connect
```
Formato: imagem_base64|codigo_texto
Expira em ~40 segundos
```
### Integration Data

**webhook** - URL to receive notifications
```
Exemplo: https://meusite.com/webhook
Recebe eventos em tempo real
```
**events** - What events do you want to receive
```
Exemplo: "MESSAGE,GROUP_UPDATE,CALL"
Pode ser "ALL" para receber tudo
```
**rabbitmqEnable** - Use RabbitMQ?
```
"true" = Sim, enviar eventos
"false" = Não usar
```
**websocketEnable** - Use WebSocket?
```
"true" = Sim, eventos em tempo real
"false" = Não usar
```
---

## Instance States

### State Diagram
```
┌──────────────┐
│   CRIADA     │ ← Acabou de criar
└──────┬───────┘
       │ (aguardando conexão)
       ▼
┌──────────────┐
│ DESCONECTADA │ ← Sem conexão WhatsApp
└──────┬───────┘
       │ (conectar)
       ▼
┌──────────────┐
│  CONECTANDO  │ ← Iniciando conexão
└──────┬───────┘
       │ (gera QR Code)
       ▼
┌──────────────┐
│AGUARDANDO QR │ ← Esperando escanear
└──────┬───────┘
       │ (escaneia no celular)
       ▼
┌──────────────┐
│    ABERTA    │ ← Conectado! ✓
└──────┬───────┘
       │ (pode enviar/receber)
       │
       │ (se desconectar)
       ▼
┌──────────────┐
│ DESCONECTADA │
└──────────────┘
```
### Checking the Status

**Via API**:
```bash
GET /instance/status?instanceName=vendas

Resposta:
{
  "connected": true,
  "loggedIn": true,
  "jid": "5511999999999@s.whatsapp.net",
  "name": "João Silva"
}
```
---

## Life Cycle

### 1. Create Instance

**Endpoint**: `POST /instance/create`

**What happens**:
1. System checks if the name already exists
2. Automatically generates a unique ID
3. Save to the database
4. Return instance information
5. **Doesn't connect yet** - just creates the record

**Example**:
```json
POST /instance/create
{
  "name": "vendas",
  "token": "meu-token-vendas"
}

Resposta:
{
  "id": "abc-123",
  "name": "vendas",
  "token": "meu-token-vendas",
  "connected": false
}
```
### 2. Connect Instance

**Endpoint**: `POST /instance/connect`

**What happens**:
1. System starts WhatsApp client
2. Generate QR Code
3. Save QR Code at the bank
4. Waits for you to scan

**Example**:
```json
POST /instance/connect
{
  "instanceName": "vendas",
  "webhookUrl": "https://meusite.com/webhook",
  "subscribe": ["MESSAGE", "GROUP_UPDATE"]
}
```
**Important**: The connection is asynchronous! The QR Code appears after a few seconds.

### 3. Get QR Code

**Endpoint**: `GET /instance/qr?instanceName=sales`

**What happens**:
1. System checks if you are already connected
2. If not, return the QR Code
3. QR Code has two parts separated by `|`

**QR Code Format**:
```
parte1|parte2

parte1 = imagem PNG em base64
parte2 = código texto do QR
```
**Practical use**:
```html
<!-- Mostrar QR Code na página -->
<img src="parte1" />

<!-- Ou usar a biblioteca JS -->
<qrcode value="parte2"></qrcode>
```
### 4. Pair with Code

**Endpoint**: `POST /instance/pair`

**Alternative to QR Code**: You receive an 8-digit code to enter on your cell phone.

**Example**:
```json
POST /instance/pair
{
  "instanceName": "vendas",
  "phone": "5511999999999"
}

Resposta:
{
  "pairingCode": "1234-5678"
}
```
**How to use**:
1. Open WhatsApp on your cell phone
2. Go to Connected Devices
3. Connect Device
4. Enter the code: 1234-5678

### 5. Reconnect

**Endpoint**: `POST /instance/reconnect`

**Important difference**:
- **Connect**: First time, needs QR Code
- **Reconnect**: Already connected before, reuse session

**When to use**:
- After restarting the server
- When you lose temporary connection
- To force reconnection

**No QR Code required!** The session is already saved.

### 6. Disconnect

**Endpoint**: `POST /instance/disconnect`

**What happens**:
1. Close the connection with WhatsApp
2. Stop receiving messages
3. **Keeps session saved**
4. You can reconnect later without QR Code

**When to use**:
- Temporary maintenance
- Pause operation
- Change settings

### 7. Logout

**Endpoint**: `POST /instance/logout`

**Difference from Disconnect**:
- **Disconnect**: Disconnect but keep session
- **Logout**: Removes the session completely

**What happens**:
1. Remove WhatsApp session
2. Disconnects completely
3. **You need a new QR Code** to connect again
4. As if I had never connected

**When to use**:
- Change number
- Clear connection completely
- Reset instance

### 8. Delete

**Endpoint**: `DELETE /instance/delete/:id`

**What happens**:
1. Log out if logged in
2. Remove all messages from this instance
3. Remove all labels from this instance
4. **Deletes everything from the database**
5. Irreversible operation!

**⚠️ ATTENTION**: There is no way to undo it!

---

## Advanced Settings

### What are they

Extra settings to change instance behavior.

### Available Options

**alwaysOnline** - Always appear online
```
true = Sempre mostra como "online"
false = Normal (online quando está usando)
```
**rejectCall** - Automatically reject calls
```
true = Rejeita chamadas de voz/vídeo
false = Aceita normalmente
```
**msgRejectCall** - Message when rejecting
```
Exemplo: "Desculpe, não atendo chamadas. Envie mensagem de texto."
Enviada automaticamente quando rejeitar
```
**readMessages** - Mark as read automatically
```
true = Marca todas as mensagens recebidas como lidas
false = Normal (você marca manualmente)
```
**ignoreGroups** - Ignore group messages
```
true = Não processa eventos de grupos
false = Normal (recebe tudo)
```
**ignoreStatus** - Ignore status/stories
```
true = Não processa atualizações de status
false = Normal (recebe tudo)
```
### How to Configure

**Endpoint**: `POST /instance/:id/advanced-settings`

**Example**:
```json
{
  "alwaysOnline": true,
  "rejectCall": true,
  "msgRejectCall": "Não atendo chamadas, envie mensagem!",
  "readMessages": false,
  "ignoreGroups": false,
  "ignoreStatus": true
}
```
**Effect**: Apps instantly without having to reconnect!

---

## Event System

### What are Events

Notifications that Converso Whatsapp Api GO sends when something happens.

**Analogy**: Like cell phone notifications
- "New message received!"
- "So-and-so joined the group!"
- "Call received!"

### Types of Events

**Messages**:
- `MESSAGE` - Message received
- `MESSAGE_SENT` - Message sent
- `MESSAGE_UPDATE` - Edited/deleted message
- `MESSAGE_REACTION` - Reaction in message

**Groups**:
- `GROUP_UPDATE` - Group updated
- `GROUP_PARTICIPANT_UPDATE` - Someone joined/left

**Connection**:
- `CONNECTION_UPDATE` - Changed connection status
- `QR_CODE` - Generated QR Code
- `QRCODE_UPDATED` - QR Code updated

**Others**:
- `PRESENCE_UPDATE` - Someone went online/offline
- `CALL` - Incoming call
- `CONTACT_UPDATE` - Contact updated
- `LABEL` - Label created/updated

### How to Subscribe

**When connecting, choose which events you want**:
```json
POST /instance/connect
{
  "instanceName": "vendas",
  "subscribe": ["MESSAGE", "GROUP_UPDATE", "CALL"]
}
```
**Options**:
- Specific list: `["MESSAGE", "CALL"]`
- All events: `["ALL"]`
- Messages only (default): `["MESSAGE"]`

### Event Destinations

You can send to several places at the same time:

**Webhook** (HTTP POST):
```json
{
  "webhookUrl": "https://meusite.com/webhook"
}
```
**RabbitMQ** (Message queue):
```json
{
  "rabbitmqEnable": "true"
}
```
**WebSocket** (Real-time):
```json
{
  "websocketEnable": "true"
}
```
**NATS** (Event System):
```json
{
  "natsEnable": "true"
}
```
**You can activate them all together!** Each event will be sent to all configured destinations.

---

##Proxy

### What is Proxy

An intermediary server between you and WhatsApp.

**Analogy**: How to use a courier company
- You → Mail → Recipient
- Your IP is hidden
- WhatsApp sees the proxy IP

### When to Use

**Recommended if**:
- Has many instances (>10)
- Want to hide your real IP
- Need multiple IPs
- WhatsApp blocked your IP

### How to Configure

**Endpoint**: `POST /instance/proxy/:id`

**Example**:
```json
  {
  "host": "proxy.exemplo.com",
  "port": "8080",
  "username": "usuario",      // Opcional
  "password": "senha"          // Opcional
}
```
**Important**: You need to reconnect to apply!

### How to Remove

**Endpoint**: `DELETE /instance/proxy/:id`

Remove the proxy and return to direct connection.

---

## Good Practices

### 1. Appointment

Use descriptive names:

**✅Good**:
- `sales-region-sul`
- `support-level-1`
- `marketing-campaigns`
- `24h service`

**❌Bad**:
- `test`
- `instance1`
- `my-instance`
- `zap`

### 2. Manage Events

**Subscribe only as necessary**:
```json
// ✅ Good - Just what you need
{"subscribe": ["MESSAGE", "GROUP_UPDATE"]}

// ❌ Bad - Too much unnecessary traffic
{"subscribe": ["ALL"]}
```
Fewer events = less processing = faster

### 3. Advanced Settings

**Optimize for your case**:
```json
// Service bot
{
  "ignoreGroups": true,    // Não precisa de grupos
  "ignoreStatus": true,    // Não precisa de status
  "readMessages": true     // Marca como lido automaticamente
}

// Group monitoring
{
  "ignoreGroups": false,   // Precisa de grupos
  "ignoreStatus": true,    // Não precisa de status
  "readMessages": false    // Não marca como lido
}
```
### 4. Use Proxy

**If you have many instances** (>10):

- Prevents IP blocking
- Distributes the load
- More stable

### 5. Monitor Logs

**Track your instance**:
```bash
GET /instance/logs/vendas?level=ERROR&limit=50
```
Catch errors before they cause problems!

### 6. Regular Cleaning

**Delete unused instances**:
```bash
DELETE /instance/delete/teste-antigo
```
Frees up resources and organizes the system.

### 7. Reconnect vs Logout

**Understand the difference**:

| Situation | Use |
|----------|-----|
| Restarted server | Reconnect |
| Lost connection | Reconnect |
| Change number | Logout |
| Clear all | Logout + Delete |

---

## Limitations

### WhatsApp Limits

**Devices**:
- Maximum 4 devices per number
- Converso WhatsApp API GO counts as 1 device

**QR Code**:
- Exhale in ~40 seconds
- Maximum attempts per hour

**Reconnection**:
- Do not reconnect more than 1x per minute
- Can be temporarily blocked

### Whatsapp Api GO Conversion Limits

**By Server**:
- Depends on available RAM
- Each instance uses ~50-100MB
- Example: 16GB RAM = ~100 instances

**Database**:
- PostgreSQL: 100 simultaneous connections (default)
- You can configure more if necessary

---

## Troubleshooting

### "no active session found"

**Problem**: Customer does not exist.

**Cause**: Not connected yet or session has expired.

**Solution**:
1. Connect via `POST /instance/connect`
2. Scan QR Code
3. Wait to connect

### "client disconnected"

**Problem**: Lost connection to WhatsApp.

**Cause**: Internet down or WhatsApp unstable.

**Solution**:
```bash
POST /instance/reconnect
```
### QR Code does not appear

**Problem**: Empty or null QR Code.

**Cause**: Client still initializing.

**Solution**:
1. Wait 2-3 seconds after `/connect`
2. Try `/instance/qr` again
3. If it persists, try reconnecting

### Does not reconnect after restart

**Problem**: Need to scan QR Code again.

**Cause**: Session corrupted or expired.

**Solution**:
```bash
# 1. Complete Logout
POST /instance/logout

# 2. Connect again
POST /instance/connect

# 3. Scan new QR Code
```
### Messages do not arrive

**Problem**: Events are not received.

**Cause**: Wrong event configuration.

**Solution**:
1. Check if you have registered for the `MESSAGE` event
2. Test the webhook/RabbitMQ
3. View instance logs

---

## Complete Example

### From Zero to Send Message
```bash
# 1. Create instance
POST /instance/create
{
  "name": "vendas",
  "token": "token-vendas-123"
}

# 2.Connect
POST /instance/connect
{
  "instanceName": "vendas",
  "webhookUrl": "https://meusite.com/webhook",
  "subscribe": ["MESSAGE"]
}

# 3. Wait 2 seconds...

# 4. Get QR Code
GET /instance/qr?instanceName=vendas

# 5. Scan QR Code on your cell phone

# 6. Wait to connect (~5 seconds)

# 7. Send message! 🎉
POST /send/text
Headers: apikey: token-vendas-123
{
  "number": "5511999999999",
  "text": "Olá! Primeira mensagem!"
}
```
---

## Quick Summary

| Concept | Explanation |
|----------|--------------------------|
| **Instance** | An independent WhatsApp connection |
| **QR Code** | Code to pair with cell phone |
| **Connect** | First connection (needs QR) |
| **Reconnect** | Reconnection (no need for QR) |
| **Logout** | Remove session completely |
| **Delete** | Erases everything (irreversible) |
| **Events** | Notifications when something happens |
| **Proxy** | Intermediate server |

**Remember**:
- 📱 Each instance = 1 WhatsApp
- 🔄 Reconnect does not need QR Code
- 🚪 Logout removes everything
- 📊 Configure only necessary events
- 🔒 Use proxy for many instances
- 🗑️ Delete unused instances

---

**Documentation Converso Whatsapp Api GO v1.0**