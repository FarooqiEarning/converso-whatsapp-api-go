# Labels API

Complete documentation of endpoints to organize chats and messages with labels.

## 📋 Index

- [Add Label in Chat](#add-label-in-chat)
- [Add Label in Message](#add-label-in-message)
- [Edit Label](#edit-label)
- [Remove Chat Label](#remove-chat-label)
- [Remove Message Label](#remove-message-label)
- [List All Labels](#list-all-labels)

---

## Add Label in Chat

Adds a label to a chat.

**Endpoint**: `POST /label/chat`

**Headers**:
```
Content-Type: application/json
apikey: SUA-CHAVE-API
```
**Body**:
```json
{
  "jid": "5511999999999@s.whatsapp.net",
  "labelId": "1"
}
```
**Parameters**:

| Field | Type | Mandatory | Description |
|-------|------|-------------|-----------|
| `jid` | string | ✅ Yes | Chat JID (individual or group) |
| `labelId` | string | ✅ Yes | label ID |

**Successful Response (200)**:
```json
{
  "message": "success"
}
```
**cURL example**:
```bash
curl -X POST http://localhost:4000/label/chat \
  -H "Content-Type: application/json" \
  -H "apikey: SUA-CHAVE-API" \
  -d '{
    "jid": "5511999999999@s.whatsapp.net",
    "labelId": "1"
  }'
```
---

## Add Label to Message

Adds a tag to a specific message.

**Endpoint**: `POST /label/message`

**Body**:
```json
{
  "jid": "5511999999999@s.whatsapp.net",
  "labelId": "2",
  "messageId": "3EB0C5A277F7F9B6C599"
}
```
**Parameters**:

| Field | Type | Mandatory | Description |
|-------|------|-------------|-----------|
| `jid` | string | ✅ Yes | Chat JID |
| `labelId` | string | ✅ Yes | label ID |
| `messageId` | string | ✅ Yes | Message ID |

**Successful Response (200)**:
```json
{
  "message": "success"
}
```
**cURL example**:
```bash
curl -X POST http://localhost:4000/label/message \
  -H "Content-Type: application/json" \
  -H "apikey: SUA-CHAVE-API" \
  -d '{
    "jid": "5511999999999@s.whatsapp.net",
    "labelId": "2",
    "messageId": "3EB0C5A277F7F9B6C599"
  }'
```
---

## Edit Label

Edit name, color or delete an existing label.

**Endpoint**: `POST /label/edit`

**Body**:
```json
{
  "labelId": "1",
  "name": "Clientes VIP",
  "color": 0,
  "deleted": false
}
```
**Parameters**:

| Field | Type | Mandatory | Description |
|-------|------|-------------|-----------|
| `labelId` | string | ✅ Yes | Label ID to edit |
| `name` | string | ✅ Yes | New label name |
| `color` | int | ❌ No | Color code (0-19) |
| `deleted` | bool | ❌ No | If true, marks label as deleted |

**Available Colors** (0-19):

| Code | Color |
|--------|-----|
| 0 | Blue |
| 1 | Pink |
| 2 | Purple |
| 3 | Green |
| 4 | Orange |
| 5 | Gray |
| 6 | Red |
| 7 | Brown |
| 8 | Green water |
| 9 | Yellow |
| 10-19 | Variations |

**Successful Response (200)**:
```json
{
  "message": "success"
}
```
**cURL example**:
```bash
# Rename label
curl -X POST http://localhost:4000/label/edit \
  -H "Content-Type: application/json" \
  -H "apikey: SUA-CHAVE-API" \
  -d '{
    "labelId": "1",
    "name": "Clientes VIP",
    "color": 3
  }'

# Delete label
curl -X POST http://localhost:4000/label/edit \
  -H "Content-Type: application/json" \
  -H "apikey: SUA-CHAVE-API" \
  -d '{
    "labelId": "1",
    "name": "Label antiga",
    "deleted": true
  }'
```
---

## Remove Chat Label

Removes a tag from a chat.

**Endpoint**: `POST /unlabel/chat`

**Body**:
```json
{
  "jid": "5511999999999@s.whatsapp.net",
  "labelId": "1"
}
```
**Parameters**:

| Field | Type | Mandatory | Description |
|-------|------|-------------|-----------|
| `jid` | string | ✅ Yes | Chat JID |
| `labelId` | string | ✅ Yes | ID of the label to remove |

**Successful Response (200)**:
```json
{
  "message": "success"
}
```
**cURL example**:
```bash
curl -X POST http://localhost:4000/unlabel/chat \
  -H "Content-Type: application/json" \
  -H "apikey: SUA-CHAVE-API" \
  -d '{
    "jid": "5511999999999@s.whatsapp.net",
    "labelId": "1"
  }'
```
---

## Remove Message Label

Removes a tag from a specific message.

**Endpoint**: `POST /unlabel/message`

**Body**:
```json
{
  "jid": "5511999999999@s.whatsapp.net",
  "labelId": "2",
  "messageId": "3EB0C5A277F7F9B6C599"
}
```
**Parameters**:

| Field | Type | Mandatory | Description |
|-------|------|-------------|-----------|
| `jid` | string | ✅ Yes | Chat JID |
| `labelId` | string | ✅ Yes | label ID |
| `messageId` | string | ✅ Yes | Message ID |

**Successful Response (200)**:
```json
{
  "message": "success"
}
```
**cURL example**:
```bash
curl -X POST http://localhost:4000/unlabel/message \
  -H "Content-Type: application/json" \
  -H "apikey: SUA-CHAVE-API" \
  -d '{
    "jid": "5511999999999@s.whatsapp.net",
    "labelId": "2",
    "messageId": "3EB0C5A277F7F9B6C599"
  }'
```
---

## List All Labels

Gets all instance labels.

**Endpoint**: `GET /label`

**Headers**:
```
apikey: SUA-CHAVE-API
```
**Successful Response (200)**:
```json
[
  {
    "ID": 1,
    "LabelID": "1",
    "Name": "Clientes VIP",
    "Color": 3,
    "Deleted": false,
    "PredefinedID": 0,
    "InstanceID": "minha-instancia"
  },
  {
    "ID": 2,
    "LabelID": "2",
    "Name": "Suporte",
    "Color": 6,
    "Deleted": false,
    "PredefinedID": 0,
    "InstanceID": "minha-instancia"
  }
]
```
**Response Fields**:
- `ID`: internal ID of the database
- `LabelID`: label ID on WhatsApp
- `Name`: Name of the label
- `Color`: Color code (0-19)
- `Deleted`: If it was deleted
- `PredefinedID`: predefined label ID (0 if customized)
- `InstanceID`: Instance ID

**cURL example**:
```bash
curl -X GET http://localhost:4000/label \
  -H "apikey: SUA-CHAVE-API"
```
---

## Complete Usage Flows

### 1. Customer Categorization System
```bash
# 1. List existing labels
LABELS=$(curl -s -X GET http://localhost:4000/label \
  -H "apikey: SUA-CHAVE-API")

echo $LABELS | jq '.'

# 2. Create new label (via editing)
curl -X POST http://localhost:4000/label/edit \
  -H "Content-Type: application/json" \
  -H "apikey: SUA-CHAVE-API" \
  -d '{
    "labelId": "10",
    "name": "Lead Qualificado",
    "color": 3,
    "deleted": false
  }'

# 3. Tag customer chats
CLIENTES=("5511999999999@s.whatsapp.net" "5511888888888@s.whatsapp.net")

for cliente in "\${CLIENTES[@]}"; do
  curl -X POST http://localhost:4000/label/chat \
    -H "Content-Type: application/json" \
    -H "apikey: SUA-CHAVE-API" \
    -d "{
      "jid": "$cliente",
      "labelId": "10"
    }"
done
```
### 2. Mark Important Messages
```bash
# Tag specific message as "Urgent"
curl -X POST http://localhost:4000/label/message \
  -H "Content-Type: application/json" \
  -H "apikey: SUA-CHAVE-API" \
  -d '{
    "jid": "5511999999999@s.whatsapp.net",
    "labelId": "5",
    "messageId": "3EB0C5A277F7F9B6C599"
  }'
```
### 3. Manage Support Labels
```bash
# Create service status labels
LABELS=(
  "1:Aguardando:0"
  "2:Em Atendimento:3"
  "3:Resolvido:4"
  "4:Cancelado:6"
)

for label_data in "\${LABELS[@]}"; do
  IFS=':' read -r id name color <<< "$label_data"
  
  curl -X POST http://localhost:4000/label/edit \
    -H "Content-Type: application/json" \
    -H "apikey: SUA-CHAVE-API" \
    -d "{
      "labelId": "$id",
      "name": "$name",
      "color": $color,
      "deleted": false
    }"
done
```
### 4. Rearrange Labels
```bash
# Rename existing label
curl -X POST http://localhost:4000/label/edit \
  -H "Content-Type: application/json" \
  -H "apikey: SUA-CHAVE-API" \
  -d '{
    "labelId": "1",
    "name": "Clientes Premium",
    "color": 1
  }'

# Delete obsolete label
curl -X POST http://localhost:4000/label/edit \
  -H "Content-Type: application/json" \
  -H "apikey: SUA-CHAVE-API" \
  -d '{
    "labelId": "99",
    "name": "Label Antiga",
    "deleted": true
  }'
```
---

## Practical Use Cases

### Simple CRM
Use labels to categorize customers:
- **Label 1**: Leads
- **Label 2**: Active Customers
- **Label 3**: Inactive Customers
- **Label 4**: VIP

### Customer Support
Organize tickets by status:
- **Label 1**: Open
- **Label 2**: In Progress
- **Label 3**: Waiting for Customer
- **Label 4**: Resolved

### E-commerce
Categorize conversations by stage:
- **Label 1**: Interested
- **Label 2**: Order Fulfilled
- **Label 3**: Sent
- **Label 4**: Delivered

### Teams
Assign conversations to departments:
- **Label 1**: Sales
- **Label 2**: Support
- **Label 3**: Financial
- **Label 4**: Board of Directors

---

## Common Error Codes

| Code | Error | Solution |
|--------|------|---------|
| 400 | `jid is required` | Provide chat JID |
| 400 | `label id is required` | Provide the label ID |
| 400 | `message id is required` | Provide Message ID |
| 400 | `name is required` | Provide label name (when editing) |
| 500 | `instance not found` | Instance not connected |
| 500 | `error parse community jid` | Invalid JID |

---

## Good Practices

### 1. Plan your Labels
Set up a categorization system before you begin. Example:
- **Label 1**: "New Lead" (color: blue/0)
- **Label 2**: "Qualified" (color: green/3)
- **Label 3**: "Customer" (color: pink/1)
- **Label 4**: "Inactive" (color: brown/5)

### 2. Use Consistent Colors
Maintain a color standard:
- **Green (3)**: Positive status
- **Red (6)**: Urgent/Problem
- **Blue (0)**: New/Neutral
- **Orange (4)**: In progress

### 3. Document IDs
Keep a reference table:
```
ID | Nome | Cor | Descrição
---|------|-----|----------
1  | VIP  | 1   | Clientes premium
2  | Lead | 0   | Novos contatos
3  | Urg  | 6   | Requer atenção
```
### 4. Don't Abuse Labels
Limit yourself to **10-15 labels** maximum. Too many labels make organization difficult.

### 5. Clean up old labels
Periodically review and delete unused labels:
```bash
# List all
curl -s http://localhost:4000/label -H "apikey: KEY" | jq '.'

# Delete obsolete
curl -X POST http://localhost:4000/label/edit \
  -H "Content-Type: application/json" \
  -H "apikey: KEY" \
  -d '{"labelId": "99", "name": "Old", "deleted": true}'
```
### 6. Labels in Messages
Use labels in messages only for special cases:
- Messages with orders
- Important information for reference
- Complaints/Problems

**Avoid**: Labeling all messages (creates visual pollution).

---

## Limitations of WhatsApp

### Known Limits
- **Maximum labels**: Not officially documented, but it is recommended not to exceed 100
- **Labels per chat**: No known limit
- **Labels per message**: 1 label per message

### Synchronization
Labels are synchronized between devices via WhatsApp Multi-Device. Changes may take a few seconds to appear on other devices.

### Visibility
Labels are **private** - only you see your labels. The recipient doesn't see that you tagged the chat or message.

---

## Next Steps

- [Chats API](./api-chats.md) - Manage conversations (pin, archive, mute)
- [Messages API](./api-messages.md) - Send and manage messages
- [User API](./api-user.md) - Manage profile and contacts
- [API Overview](./api-overview.md)

---

**Documentation generated for Converso Whatsapp Api GO v1.0**