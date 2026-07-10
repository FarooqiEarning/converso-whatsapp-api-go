# Chat API

Complete documentation of endpoints to manage conversations (pin, file, mute).

## 📋 Index

- [Pin Conversation](#pin-conversation)
- [Unpin Conversation](#unpin-conversation)
- [Archive Conversation](#archive-conversation)
- [Unarchive Conversation](#unarchive-conversation)
- [Mute Conversation](#silence-conversation)
- [Unmute Conversation](#unmute-conversation)
- [Sync History](#sync-history)

---

## Pin Conversation

Pins a conversation to the top of the chat list.

**Endpoint**: `POST /chat/pin`

**Headers**:
```
Content-Type: application/json
apikey: SUA-CHAVE-API
```
**Body**:
```json
{
  "chat": "5511999999999@s.whatsapp.net"
}
```
**Parameters**:

| Field | Type | Mandatory | Description |
|-------|------|-------------|-----------|
| `chat` | string | ✅ Yes | Chat JID (individual or group) |

**Successful Response (200)**:
```json
{
  "message": "success",
  "data": {
    "timestamp": "2025-11-11T10:30:00Z"
  }
}
```
**cURL example**:
```bash
# Pin one-on-one chat
curl -X POST http://localhost:4000/chat/pin \
  -H "Content-Type: application/json" \
  -H "apikey: SUA-CHAVE-API" \
  -d '{
    "chat": "5511999999999@s.whatsapp.net"
  }'

# Pin group
curl -X POST http://localhost:4000/chat/pin \
  -H "Content-Type: application/json" \
  -H "apikey: SUA-CHAVE-API" \
  -d '{
    "chat": "120363XXXXXXXXXX@g.us"
  }'
```
---

## Unpin Conversation

Removes pinning from a conversation.

**Endpoint**: `POST /chat/unpin`

**Body**:
```json
{
  "chat": "5511999999999@s.whatsapp.net"
}
```
**Parameters**:

| Field | Type | Mandatory | Description |
|-------|------|-------------|-----------|
| `chat` | string | ✅ Yes | Chat JID |

**Successful Response (200)**:
```json
{
  "message": "success",
  "data": {
    "timestamp": "2025-11-11T10:30:00Z"
  }
}
```
**cURL example**:
```bash
curl -X POST http://localhost:4000/chat/unpin \
  -H "Content-Type: application/json" \
  -H "apikey: SUA-CHAVE-API" \
  -d '{
    "chat": "5511999999999@s.whatsapp.net"
  }'
```
---

## Archive Conversation

Moves a conversation to the archive.

**Endpoint**: `POST /chat/archive`

**Body**:
```json
{
  "chat": "5511999999999@s.whatsapp.net"
}
```
**Parameters**:

| Field | Type | Mandatory | Description |
|-------|------|-------------|-----------|
| `chat` | string | ✅ Yes | Chat JID |

**Note**: Archived conversations do not appear in the main list, but they still receive messages.

**Successful Response (200)**:
```json
{
  "message": "success",
  "data": {
    "timestamp": "2025-11-11T10:30:00Z"
  }
}
```
**cURL example**:
```bash
curl -X POST http://localhost:4000/chat/archive \
  -H "Content-Type: application/json" \
  -H "apikey: SUA-CHAVE-API" \
  -d '{
    "chat": "5511999999999@s.whatsapp.net"
  }'
```
---

## Unarchive Conversation

Restores an archived conversation to the main list.

**Endpoint**: `POST /chat/unarchive`

**Body**:
```json
{
  "chat": "5511999999999@s.whatsapp.net"
}
```
**Parameters**:

| Field | Type | Mandatory | Description |
|-------|------|-------------|-----------|
| `chat` | string | ✅ Yes | Chat JID |

**Successful Response (200)**:
```json
{
  "message": "success",
  "data": {
    "timestamp": "2025-11-11T10:30:00Z"
  }
}
```
**cURL example**:
```bash
curl -X POST http://localhost:4000/chat/unarchive \
  -H "Content-Type: application/json" \
  -H "apikey: SUA-CHAVE-API" \
  -d '{
    "chat": "5511999999999@s.whatsapp.net"
  }'
```
---

## Mute Conversation

Silence notifications for a conversation for 1 hour.

**Endpoint**: `POST /chat/mute`

**Body**:
```json
{
  "chat": "5511999999999@s.whatsapp.net"
}
```
**Parameters**:

| Field | Type | Mandatory | Description |
|-------|------|-------------|-----------|
| `chat` | string | ✅ Yes | Chat JID |

**Note**: Muting is fixed for **1 hour** (hard-coded in the code: `1*time.Hour`). To permanently mute, use the WhatsApp app.

**Successful Response (200)**:
```json
{
  "message": "success",
  "data": {
    "timestamp": "2025-11-11T10:30:00Z"
  }
}
```
**cURL example**:
```bash
curl -X POST http://localhost:4000/chat/mute \
  -H "Content-Type: application/json" \
  -H "apikey: SUA-CHAVE-API" \
  -d '{
    "chat": "5511999999999@s.whatsapp.net"
  }'
```
---

## Unmute Conversation

Unmute a conversation.

**Endpoint**: `POST /chat/unmute`

**Body**:
```json
{
  "chat": "5511999999999@s.whatsapp.net"
}
```
**Parameters**:

| Field | Type | Mandatory | Description |
|-------|------|-------------|-----------|
| `chat` | string | ✅ Yes | Chat JID |

**Successful Response (200)**:
```json
{
  "message": "success",
  "data": {
    "timestamp": "2025-11-11T10:30:00Z"
  }
}
```
**cURL example**:
```bash
curl -X POST http://localhost:4000/chat/unmute \
  -H "Content-Type: application/json" \
  -H "apikey: SUA-CHAVE-API" \
  -d '{
    "chat": "5511999999999@s.whatsapp.net"
  }'
```
---

## Sync History

Requests syncing of old message history (WhatsApp Multi-Device).

**Endpoint**: `POST /chat/history-sync`

**Body**:
```json
{
  "messageInfo": {
    "Chat": "5511999999999@s.whatsapp.net",
    "IsFromMe": false,
    "IsGroup": false,
    "ID": "3EB0C5A277F7F9B6C599",
    "Timestamp": "2025-11-11T10:00:00Z"
  },
  "count": 50
}
```
**Parameters**:

QUERY LENGTH LIMIT EXCEEDED. MAX ALLOWED QUERY: 500 CHARS

**Note**: This endpoint is used to sync old messages from WhatsApp Multi-Device history. Requires a valid reference message.

**Successful Response (200)**:
```json
{
  "message": "success",
  "data": {
    "Timestamp": "2025-11-11T10:30:00Z",
    "ID": "abc123",
    "ServerID": 12345
  }
}
```
**cURL example**:
```bash
curl -X POST http://localhost:4000/chat/history-sync \
  -H "Content-Type: application/json" \
  -H "apikey: SUA-CHAVE-API" \
  -d '{
    "messageInfo": {
      "Chat": "5511999999999@s.whatsapp.net",
      "IsFromMe": false,
      "IsGroup": false,
      "ID": "3EB0C5A277F7F9B6C599",
      "Timestamp": "2025-11-11T10:00:00Z"
    },
    "count": 50
  }'
```
---

## Common Usage Flows

### Organize Priority Conversations
```bash
# 1. Pin important conversations
curl -X POST http://localhost:4000/chat/pin \
  -H "Content-Type: application/json" \
  -H "apikey: SUA-CHAVE-API" \
  -d '{"chat": "5511999999999@s.whatsapp.net"}'

# 2. Archive old conversations
curl -X POST http://localhost:4000/chat/archive \
  -H "Content-Type: application/json" \
  -H "apikey: SUA-CHAVE-API" \
  -d '{"chat": "5511888888888@s.whatsapp.net"}'
```
### Manage Notifications
```bash
# Temporarily mute group (1 hour)
curl -X POST http://localhost:4000/chat/mute \
  -H "Content-Type: application/json" \
  -H "apikey: SUA-CHAVE-API" \
  -d '{"chat": "120363XXXXXXXXXX@g.us"}'

# Reactivate notifications
curl -X POST http://localhost:4000/chat/unmute \
  -H "Content-Type: application/json" \
  -H "apikey: SUA-CHAVE-API" \
  -d '{"chat": "120363XXXXXXXXXX@g.us"}'
```
### Clear Chat List
```bash
# Archive multiple conversations
CHATS=("5511111111111@s.whatsapp.net" "5511222222222@s.whatsapp.net" "5511333333333@s.whatsapp.net")

for chat in "\${CHATS[@]}"; do
  curl -X POST http://localhost:4000/chat/archive \
    -H "Content-Type: application/json" \
    -H "apikey: SUA-CHAVE-API" \
    -d "{"chat": "$chat"}"
done
```
---

## Common Error Codes

| Code | Error | Solution |
|--------|------|---------|
| 400 | `chat is required` | Provide the `chat` field |
| 500 | `instance not found` | Instance not connected |
| 500 | `invalid phone number` | Invalid JID (incorrect format) |

---

## Good Practices

### 1. Validate JID
Always use JIDs in the correct format:
- Individual chat: `5511999999999@s.whatsapp.net`
- Group: `120363XXXXXXXXXX@g.us`

### 2. Manage Status
Keep track of the status of chats in your application:
- Record which chats are pinned, archived and muted
- Remember: a chat cannot be pinned and archived at the same time
- When pinning a chat, it is automatically unarchived by WhatsApp

### 3. Temporary Muting
Remember that the mute only lasts 1 hour. For permanent muting:
- Use the native WhatsApp app
- Or implement logic to periodically re-mute

### 4. Fixed Chat Limit
WhatsApp allows you to pin up to **3 chats** at the top. There is no validation in the API, but this is a limitation of WhatsApp.

### 5. History Sync
Use with caution - syncing history consumes resources. Recommendations:
- Sync a maximum of **100 messages** at a time
- Wait for a response before synchronizing again
- Use only when necessary (new installation, restore)

---

## Differences in Behavior

### Pin vs Archive
- **Pin**: Keeps conversation on top (max 3)
- **Archive**: Removes from the main list, but keeps notifications

### Mute vs Archive
- **Mute**: Silences notifications, but chat remains visible
- **Archive**: Hides chat, but notifications continue (unless it is also muted)

### To Combine
```bash
# Archive and mute (to "hide" completely)
curl -X POST http://localhost:4000/chat/archive ...
curl -X POST http://localhost:4000/chat/mute ...

# Pin (automatically unarchives)
curl -X POST http://localhost:4000/chat/pin ...
```
---

## Next Steps

- [Labels API](./api-labels.md) - Organize chats with labels
- [Messages API](./api-messages.md) - Manage messages
- [Groups API](./api-groups.md) - Manage groups
- [API Overview](./api-overview.md)

---

**Documentation generated for Converso Whatsapp Api GO v1.0**