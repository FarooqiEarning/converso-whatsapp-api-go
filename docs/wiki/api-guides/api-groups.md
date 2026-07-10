# Groups API

Complete documentation of endpoints for managing WhatsApp groups.

## 📋 Index

- [List Groups](#list-groups)
- [Group Information](#group-information)
- [Invitation Link](#invitation-link)
- [Create Group](#create-group)
- [Manage Participants](#manage-participants)
- [Group Settings](#group-settings)
  - [Change Photo](#change-photo)
  - [Change Name](#change-name)
  - [Change Description](#change-description)
- [My Groups (Admin)](#my-groups-admin)
- [Enter via Link](#enter-via-link)
- [Leave the Group](#leave-the-group)

---

## List Groups

List all groups you join.

**Endpoint**: `GET /group/list`

**Headers**:
```
apikey: SUA-CHAVE-API
```
**Successful Response (200)**:
```json
{
  "message": "success",
  "data": [
    {
      "JID": "120363XXXXXXXXXX@g.us",
      "OwnerJID": "5511999999999@s.whatsapp.net",
      "GroupName": {
        "Name": "Equipe de Vendas",
        "NameSetAt": "2025-01-15T10:30:00Z",
        "NameSetBy": "5511999999999@s.whatsapp.net"
      },
      "GroupTopic": {
        "Topic": "Discussões sobre vendas e metas",
        "TopicID": "abc123",
        "TopicSetAt": "2025-01-15T10:35:00Z",
        "TopicSetBy": "5511999999999@s.whatsapp.net"
      },
      "GroupCreated": "2025-01-15T10:00:00Z",
      "Participants": [
        {
          "JID": "5511999999999@s.whatsapp.net",
          "IsAdmin": true,
          "IsSuperAdmin": true
        },
        {
          "JID": "5511888888888@s.whatsapp.net",
          "IsAdmin": false,
          "IsSuperAdmin": false
        }
      ],
      "ParticipantVersionID": "abc123"
    }
  ]
}
```
**Response Fields**:
- `JID`: unique ID of the group (always ends with @g.us)
- `OwnerJID`: Group creator
- `GroupName`: Name and metadata
- `GroupTopic`: Description of the group
- `Participants`: List of participants with permissions

**cURL example**:
```bash
curl -X GET http://localhost:4000/group/list \
  -H "apikey: SUA-CHAVE-API"
```
---

## Group Information

Gets detailed information for a specific group.

**Endpoint**: `POST /group/info`

**Body**:
```json
{
  "groupJid": "120363XXXXXXXXXX@g.us"
}
```
**Parameters**:

| Field | Type | Required | Description |
|-------|------|-------------|-----------|
| `groupJid` | string | ✅ Yes | group JID |

**Successful Response (200)**:
```json
{
  "message": "success",
  "data": {
    "JID": "120363XXXXXXXXXX@g.us",
    "OwnerJID": "5511999999999@s.whatsapp.net",
    "GroupName": {
      "Name": "Equipe de Vendas",
      "NameSetAt": "2025-01-15T10:30:00Z",
      "NameSetBy": "5511999999999@s.whatsapp.net"
    },
    "GroupTopic": {
      "Topic": "Discussões sobre vendas",
      "TopicID": "abc123",
      "TopicSetAt": "2025-01-15T10:35:00Z",
      "TopicSetBy": "5511999999999@s.whatsapp.net"
    },
    "GroupCreated": "2025-01-15T10:00:00Z",
    "Participants": [
      {
        "JID": "5511999999999@s.whatsapp.net",
        "IsAdmin": true,
        "IsSuperAdmin": true
      }
    ]
  }
}
```
**cURL example**:
```bash
curl -X POST http://localhost:4000/group/info \
  -H "Content-Type: application/json" \
  -H "apikey: SUA-CHAVE-API" \
  -d '{
    "groupJid": "120363XXXXXXXXXX@g.us"
  }'
```
---

## Invitation Link

Gets or regenerates the group invite link.

**Endpoint**: `POST /group/invitelink`

**Body**:
```json
{
  "groupJid": "120363XXXXXXXXXX@g.us",
  "reset": false
}
```
**Parameters**:

| Field | Type | Required | Description |
|-------|------|-------------|-----------|
| `groupJid` | string | ✅ Yes | group JID |
| `reset` | bool | ❌ No | If true, generates a new link (invalidates the previous one) |

**Note**: Only admins can get/reset invite links.

**Successful Response (200)**:
```json
{
  "message": "success",
  "data": "https://chat.whatsapp.com/ABCDEFGHIJKLMNOP"
}
```
**cURL example**:
```bash
# Get existing link
curl -X POST http://localhost:4000/group/invitelink \
  -H "Content-Type: application/json" \
  -H "apikey: SUA-CHAVE-API" \
  -d '{
    "groupJid": "120363XXXXXXXXXX@g.us",
    "reset": false
  }'

# Generate new link
curl -X POST http://localhost:4000/group/invitelink \
  -H "Content-Type: application/json" \
  -H "apikey: SUA-CHAVE-API" \
  -d '{
    "groupJid": "120363XXXXXXXXXX@g.us",
    "reset": true
  }'
```
---

## Create Group

Create a new WhatsApp group.

**Endpoint**: `POST /group/create`

**Body**:
```json
{
  "groupName": "Equipe de Vendas",
  "participants": [
    "5511999999999",
    "5511888888888",
    "5511777777777"
  ]
}
```
**Parameters**:

| Field | Type | Required | Description |
|-------|------|-------------|-----------|
| `groupName` | string | ✅ Yes | Group name |
| `participants` | array | ✅ Yes | Array of participant numbers (minimum 1) |

**Successful Response (200)**:
```json
{
  "message": "success",
  "data": {
    "jid": "120363XXXXXXXXXX@g.us",
    "name": "Equipe de Vendas",
    "owner": "5511999999999@s.whatsapp.net",
    "added": [
      "5511999999999@s.whatsapp.net",
      "5511888888888@s.whatsapp.net"
    ],
    "failed": [
      "5511777777777@s.whatsapp.net"
    ]
  }
}
```
**Response Fields**:
- `jid`: ID of the created group
- `name`: Group name
- `owner`: Creator (you)
- `added`: Participants added successfully
- `failed`: Participants who failed (invalid number, blocked, etc.)

**Note**: It is normal for some participants to fail (non-existent numbers, blocked, etc.).

**cURL example**:
```bash
curl -X POST http://localhost:4000/group/create \
  -H "Content-Type: application/json" \
  -H "apikey: SUA-CHAVE-API" \
  -d '{
    "groupName": "Meu Grupo",
    "participants": ["5511999999999", "5511888888888"]
  }'
```
---

## Manage Participants

Add, remove, or promote group members.

**Endpoint**: `POST /group/participant`

**Body**:
```json
{
  "groupJid": "120363XXXXXXXXXX@g.us",
  "action": "add",
  "participants": ["5511999999999", "5511888888888"]
}
```
**Parameters**:

| Field | Type | Required | Description |
|-------|------|-------------|-----------|
| `groupJid` | string | ✅ Yes | group JID |
| `action` | string | ✅ Yes | Action to be taken |
| `participants` | array | ✅ Yes | Array of numbers |

**Available Actions**:

| Action | Description | RequiresAdmin |
|-----------|-----------|--------------|
| `add` | Add participants | ✅ Yes |
| `remove` | Remove participants | ✅ Yes |
| `promote` | Promote to admin | ✅ Yes |
| `demote` | Remove admin | ✅ Yes |

**Successful Response (200)**:
```json
{
  "message": "success"
}
```
**Error Response (500)**:
```json
{
  "error": "error create group: 403 forbidden"
}
```
**cURL Examples**:
```bash
# Add participants
curl -X POST http://localhost:4000/group/participant \
  -H "Content-Type: application/json" \
  -H "apikey: SUA-CHAVE-API" \
  -d '{
    "groupJid": "120363XXXXXXXXXX@g.us",
    "action": "add",
    "participants": ["5511999999999"]
  }'

# Remove participants
curl -X POST http://localhost:4000/group/participant \
  -H "Content-Type: application/json" \
  -H "apikey: SUA-CHAVE-API" \
  -d '{
    "groupJid": "120363XXXXXXXXXX@g.us",
    "action": "remove",
    "participants": ["5511888888888"]
  }'

# Promote to admin
curl -X POST http://localhost:4000/group/participant \
  -H "Content-Type: application/json" \
  -H "apikey: SUA-CHAVE-API" \
  -d '{
    "groupJid": "120363XXXXXXXXXX@g.us",
    "action": "promote",
    "participants": ["5511999999999"]
  }'

# Remove admin (demote)
curl -X POST http://localhost:4000/group/participant \
  -H "Content-Type: application/json" \
  -H "apikey: SUA-CHAVE-API" \
  -d '{
    "groupJid": "120363XXXXXXXXXX@g.us",
    "action": "demote",
    "participants": ["5511999999999"]
  }'
```
---

## Group Settings

### Change Photo

Set the group photo.

**Endpoint**: `POST /group/photo`

**Body**:
```json
{
  "groupJid": "120363XXXXXXXXXX@g.us",
  "image": "https://exemplo.com/logo.jpg"
}
```
Or with base64:
```json
{
  "groupJid": "120363XXXXXXXXXX@g.us",
  "image": "data:image/jpeg;base64,/9j/4AAQSkZJRg..."
}
```
**Parameters**:

| Field | Type | Required | Description |
|-------|------|-------------|-----------|
| `groupJid` | string | ✅ Yes | group JID |
| `image` | string | ✅ Yes | Image URL or base64 |

**Accepted Formats**: 
- URL (http:// or https://)
- Base64 (data:image/jpeg;base64,... or data:image/png;base64,...)

**Note**: Only admins can change the photo.

**Successful Response (200)**:
```json
{
  "message": "success",
  "data": "abc123"
}
```
The `data` field contains the ID of the new photo.

**cURL example**:
```bash
# With URL
curl -X POST http://localhost:4000/group/photo \
  -H "Content-Type: application/json" \
  -H "apikey: SUA-CHAVE-API" \
  -d '{
    "groupJid": "120363XXXXXXXXXX@g.us",
    "image": "https://exemplo.com/logo.jpg"
  }'

# With base64
curl -X POST http://localhost:4000/group/photo \
  -H "Content-Type: application/json" \
  -H "apikey: SUA-CHAVE-API" \
  -d '{
    "groupJid": "120363XXXXXXXXXX@g.us",
    "image": "data:image/jpeg;base64,/9j/4AAQSkZJRg..."
  }'
```
---

### Change Name

Change the group name.

**Endpoint**: `POST /group/name`

**Body**:
```json
{
  "groupJid": "120363XXXXXXXXXX@g.us",
  "name": "Novo Nome do Grupo"
}
```
**Parameters**:

| Field | Type | Required | Description |
|-------|------|-------------|-----------|
| `groupJid` | string | ✅ Yes | group JID |
| `name` | string | ✅ Yes | New name (max 25 characters) |

**Note**: Only admins can change the name.

**Successful Response (200)**:
```json
{
  "message": "success"
}
```
**cURL example**:
```bash
curl -X POST http://localhost:4000/group/name \
  -H "Content-Type: application/json" \
  -H "apikey: SUA-CHAVE-API" \
  -d '{
    "groupJid": "120363XXXXXXXXXX@g.us",
    "name": "Equipe Marketing 2025"
  }'
```
---

### Change Description

Change the group description.

**Endpoint**: `POST /group/description`

**Body**:
```json
{
  "groupJid": "120363XXXXXXXXXX@g.us",
  "description": "Grupo para discussões sobre marketing e estratégias de vendas."
}
```
**Parameters**:

| Field | Type | Required | Description |
|-------|------|-------------|-----------|
| `groupJid` | string | ✅ Yes | group JID |
| `description` | string | ✅ Yes | New description (max 512 characters) |

**Note**: Only admins can change the description.

**Successful Response (200)**:
```json
{
  "message": "success"
}
```
**cURL example**:
```bash
curl -X POST http://localhost:4000/group/description \
  -H "Content-Type: application/json" \
  -H "apikey: SUA-CHAVE-API" \
  -d '{
    "groupJid": "120363XXXXXXXXXX@g.us",
    "description": "Grupo oficial da empresa - Apenas assuntos profissionais"
  }'
```
---

## My Groups (Admin)

List only groups where you are the **owner/creator**.

**Endpoint**: `GET /group/myall`

**Headers**:
```
apikey: SUA-CHAVE-API
```
**Successful Response (200)**:
```json
{
  "message": "success",
  "data": [
    {
      "JID": "120363XXXXXXXXXX@g.us",
      "OwnerJID": "5511999999999@s.whatsapp.net",
      "GroupName": {
        "Name": "Meu Grupo",
        "NameSetAt": "2025-01-15T10:30:00Z",
        "NameSetBy": "5511999999999@s.whatsapp.net"
      },
      "Participants": [...]
    }
  ]
}
```
**Difference**: 
- `/group/list` - All groups you join
- `/group/myall` - Only groups you created (owner)

**cURL example**:
```bash
curl -X GET http://localhost:4000/group/myall \
  -H "apikey: SUA-CHAVE-API"
```
---

## Enter via Link

Join a group via an invite link.

**Endpoint**: `POST /group/join`

**Body**:
```json
{
  "code": "ABCDEFGHIJKLMNOP"
}
```
Or with full URL:
```json
{
  "code": "https://chat.whatsapp.com/ABCDEFGHIJKLMNOP"
}
```
**Parameters**:

| Field | Type | Required | Description |
|-------|------|-------------|-----------|
| `code` | string | ✅ Yes | Link code or full URL |

**Note**: The code is the part after `https://chat.whatsapp.com/`.

**Successful Response (200)**:
```json
{
  "message": "success"
}
```
**Error Response (500)**:
```json
{
  "error": "error create group: 404 not found"
}
```
Common mistakes:
- `404 not found` - Invalid or expired link
- `403 forbidden` - You have been banned or removed
- `406 not acceptable` - Group full (256 participants)

**cURL example**:
```bash
# With code
curl -X POST http://localhost:4000/group/join \
  -H "Content-Type: application/json" \
  -H "apikey: SUA-CHAVE-API" \
  -d '{
    "code": "ABCDEFGHIJKLMNOP"
  }'

# With full URL
curl -X POST http://localhost:4000/group/join \
  -H "Content-Type: application/json" \
  -H "apikey: SUA-CHAVE-API" \
  -d '{
    "code": "https://chat.whatsapp.com/ABCDEFGHIJKLMNOP"
  }'
```
---

##Leave the Group

Leave a WhatsApp group.

**Endpoint**: `POST /group/leave`

**Body**:
```json
{
  "groupJid": "120363XXXXXXXXXX@g.us"
}
```
**Parameters**:

| Field | Type | Required | Description |
|-------|------|-------------|-----------|
| `groupJid` | string | ✅ Yes | group JID |

**Note**: If you are the only admin, the group will be empty of admins until someone else is promoted or the group is deleted.

**Successful Response (200)**:
```json
{
  "message": "success"
}
```
**cURL example**:
```bash
curl -X POST http://localhost:4000/group/leave \
  -H "Content-Type: application/json" \
  -H "apikey: SUA-CHAVE-API" \
  -d '{
    "groupJid": "120363XXXXXXXXXX@g.us"
  }'
```
---

## Complete Management Flow

### 1. Create and Configure Group
```bash
# 1. Create group
GROUP_JID=$(curl -X POST http://localhost:4000/group/create \
  -H "Content-Type: application/json" \
  -H "apikey: SUA-CHAVE-API" \
  -d '{
    "groupName": "Meu Grupo",
    "participants": ["5511999999999"]
  }' | jq -r '.data.jid')

# 2.Add photo
curl -X POST http://localhost:4000/group/photo \
  -H "Content-Type: application/json" \
  -H "apikey: SUA-CHAVE-API" \
  -d "{
    "groupJid": "$GROUP_JID",
    "image": "https://exemplo.com/logo.jpg"
  }"

# 3. Add description
curl -X POST http://localhost:4000/group/description \
  -H "Content-Type: application/json" \
  -H "apikey: SUA-CHAVE-API" \
  -d "{
    "groupJid": "$GROUP_JID",
    "description": "Grupo oficial da empresa"
  }"

# 4. Get invite link
curl -X POST http://localhost:4000/group/invitelink \
  -H "Content-Type: application/json" \
  -H "apikey: SUA-CHAVE-API" \
  -d "{
    "groupJid": "$GROUP_JID",
    "reset": false
  }"
```
### 2. Manage Participants
```bash
# Add new members
curl -X POST http://localhost:4000/group/participant \
  -H "Content-Type: application/json" \
  -H "apikey: SUA-CHAVE-API" \
  -d '{
    "groupJid": "120363XXXXXXXXXX@g.us",
    "action": "add",
    "participants": ["5511888888888", "5511777777777"]
  }'

# Promote to admin
curl -X POST http://localhost:4000/group/participant \
  -H "Content-Type: application/json" \
  -H "apikey: SUA-CHAVE-API" \
  -d '{
    "groupJid": "120363XXXXXXXXXX@g.us",
    "action": "promote",
    "participants": ["5511888888888"]
  }'
```
---

## Common Error Codes

| Code | Error | Solution |
|--------|------|---------|
| 400 | `groupJid is required` | Provide the group JID |
| 400 | `groupName is required` | Provide the group name |
| 400 | `participants are required` | Provide participant array |
| 400 | `action is required` | Specify the action (add/remove/promote/demote) |
| 500 | `invalid group jid` | Invalid group JID (must end with @g.us) |
| 500 | `403 forbidden` | No permission (not admin) |
| 500 | `404 not found` | Group does not exist or invalid link |

---

## Good Practices

### 1. Check Permissions
Always make sure you are admin before trying to change settings:
```bash
# 1. Get group info
INFO=$(curl -s -X POST http://localhost:4000/group/info \
  -H "Content-Type: application/json" \
  -H "apikey: SUA-CHAVE-API" \
  -d '{"groupJid": "120363XXXXXXXXXX@g.us"}')

# 2. Check if you are admin
echo $INFO | jq '.data.Participants[] | select(.IsAdmin == true)'
```
### 2. Validate Numbers
Validate numbers before adding to group:
```bash
# 1. Check if number exists
curl -X POST http://localhost:4000/user/check \
  -H "Content-Type: application/json" \
  -H "apikey: SUA-CHAVE-API" \
  -d '{"number": ["5511999999999"]}'

# 2. If IsInWhatsapp=true, add to group
curl -X POST http://localhost:4000/group/participant \
  -H "Content-Type: application/json" \
  -H "apikey: SUA-CHAVE-API" \
  -d '{
    "groupJid": "120363XXXXXXXXXX@g.us",
    "action": "add",
    "participants": ["5511999999999"]
  }'
```
### 3. WhatsApp Limits
Respect WhatsApp limits:
- **256 participants** per group
- **25 characters** for group name
- **512 characters** for description
- Do not add more than **20 participants at once**

### 4. Fault Handling
When creating a group, always check the `failed` field in the response:
- The `added` field contains successfully added participants
- The `failed` field contains those who failed (invalid number, on WhatsApp, etc.)
- If there are failures, you can try adding again after checking

---

## Next Steps

- [Messages API](./api-messages.md) - Send messages in groups
- [User API](./api-user.md) - Manage contacts
- [Chats API](./api-chats.md) - Manage conversations
- [API Overview](./api-overview.md)

---

**Documentation generated for Converso Whatsapp Api GO v1.0**