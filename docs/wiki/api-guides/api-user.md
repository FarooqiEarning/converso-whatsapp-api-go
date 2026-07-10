#UserAPI

Complete documentation of endpoints to manage profile, contacts and privacy.

## 📋 Index

- [User Information](#user-information)
- [Verify User on WhatsApp](#verify-user-on-whatsapp)
- [User Avatar](#user-avatar)
- [List Contacts](#list-contacts)
- [Privacy](#privacy)
  - [Consult Privacy](#consult-privacy)
  - [Configure Privacy](#configure-privacy)
- [Contact Blocking](#contact-blocking)
  - [Block Contact](#block-contact)
  - [Unblock Contact](#unblock-contact)
  - [List Blocked](#list-blocked)
- [Profile](#profile)
  - [Change Profile Photo](#change-profile-photo)
  - [Change Name](#change-name)
  - [Change Status/Message](#change-statusmessage)

---

## User Information

Gets detailed information from one or more WhatsApp users.

**Endpoint**: `POST /user/info`

**Headers**:
```
Content-Type: application/json
apikey: SUA-CHAVE-API
```
**Body**:
```json
{
  "number": ["5511999999999", "5511888888888"]
}
```
**Parameters**:

| Field | Type | Required | Description |
|-------|------|-------------|-----------|
| `number` | array | ✅ Yes | Array of numbers to query |

**Successful Response (200)**:
```json
{
  "message": "success",
  "data": {
    "Users": {
      "5511999999999@s.whatsapp.net": {
        "VerifiedName": {
          "Certificate": {...},
          "Details": {
            "Serial": 123,
            "Issuer": "WhatsApp",
            "VerifiedName": "Empresa Verificada LTDA"
          }
        },
        "Status": "Olá! Estou usando WhatsApp.",
        "PictureID": "abc123",
        "Devices": ["5511999999999.0:1@s.whatsapp.net"],
        "LID": "lid_string"
      }
    }
  }
}
```
**Response Fields**:
- `VerifiedName`: Verified name (companies) or null
- `Status`: Message/user status
- `PictureID`: Profile photo ID
- `Devices`: List of connected devices
- `LID`: Location ID (if available)

**cURL example**:
```bash
curl -X POST http://localhost:4000/user/info \
  -H "Content-Type: application/json" \
  -H "apikey: SUA-CHAVE-API" \
  -d '{
    "number": ["5511999999999"]
  }'
```
---

## Verify User on WhatsApp

Checks if a number exists on WhatsApp and returns the correct JID for messages.

**Endpoint**: `POST /user/check`

**Body**:
```json
{
  "number": ["5511999999999", "11999999999", "+55 11 99999-9999"],
  "formatJid": false
}
```
**Parameters**:

| Field | Type | Required | Description |
|-------|------|-------------|-----------|
| `number` | array | ✅ Yes | Array of numbers in any format |
| `formatJid` | bool | ❌ No | Format number (default: false) |

**Important Note**: By default, `formatJid=false` for checking. The system automatically tries both formats if the first fails.

**Successful Response (200)**:
```json
{
  "message": "success",
  "data": {
    "Users": [
      {
        "Query": "5511999999999",
        "IsInWhatsapp": true,
        "JID": "5511999999999@s.whatsapp.net",
        "RemoteJID": "5511999999999@s.whatsapp.net",
        "LID": "lid_string",
        "VerifiedName": "Empresa LTDA"
      },
      {
        "Query": "5511888888888",
        "IsInWhatsapp": false,
        "JID": "",
        "RemoteJID": "5511888888888",
        "LID": null,
        "VerifiedName": ""
      }
    ]
  }
}
```
**Response Fields**:
- `Query`: Original number queried
- `IsInWhatsapp`: If it exists on WhatsApp
- `JID`: user JID (empty if it does not exist)
- `RemoteJID`: Recommended JID for sending messages
- `LID`: Location ID
- `VerifiedName`: Verified name (companies)

**cURL example**:
```bash
curl -X POST http://localhost:4000/user/check \
  -H "Content-Type: application/json" \
  -H "apikey: SUA-CHAVE-API" \
  -d '{
    "number": ["5511999999999", "11888888888"]
  }'
```
---

## User Avatar

Gets the URL of a user's profile photo.

**Endpoint**: `POST /user/avatar`

**Body**:
```json
{
  "number": "5511999999999",
  "preview": false
}
```
**Parameters**:

| Field | Type | Required | Description |
|-------|------|-------------|-----------|
| `number` | string | ✅ Yes | User number |
| `preview` | bool | ❌ No | If true, returns preview (lower resolution) |

**Successful Response (200)**:
```json
{
  "message": "success",
  "data": {
    "URL": "https://pps.whatsapp.net/v/...",
    "ID": "abc123",
    "Type": "image",
    "DirectPath": "/v/..."
  }
}
```
**Error Response (500)**:
```json
{
  "error": "no profile picture found"
}
```
**cURL example**:
```bash
curl -X POST http://localhost:4000/user/avatar \
  -H "Content-Type: application/json" \
  -H "apikey: SUA-CHAVE-API" \
  -d '{
    "number": "5511999999999",
    "preview": true
  }'
```
---

## List Contacts

Gets all contacts saved in WhatsApp account.

**Endpoint**: `GET /user/contacts`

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
      "Jid": "5511999999999@s.whatsapp.net",
      "Found": true,
      "FirstName": "João",
      "FullName": "João Silva",
      "PushName": "João",
      "BusinessName": ""
    },
    {
      "Jid": "5511888888888@s.whatsapp.net",
      "Found": true,
      "FirstName": "Maria",
      "FullName": "Maria Santos",
      "PushName": "Maria",
      "BusinessName": "Loja da Maria"
    }
  ]
}
```
**Response Fields**:
- `Jid`: JID of the contact
- `Found`: If it was found on WhatsApp
- `FirstName`: First name
- `FullName`: Full name
- `PushName`: Name displayed on WhatsApp
- `BusinessName`: Company name (if business account)

**cURL example**:
```bash
curl -X GET http://localhost:4000/user/contacts \
  -H "apikey: SUA-CHAVE-API"
```
---

##Privacy

### Consult Privacy

Get the current privacy settings for the account.

**Endpoint**: `GET /user/privacy`

**Headers**:
```
apikey: SUA-CHAVE-API
```
**Successful Response (200)**:
```json
{
  "message": "success",
  "data": {
    "GroupAdd": "all",
    "LastSeen": "contacts",
    "Status": "contacts",
    "Profile": "all",
    "ReadReceipts": "all",
    "CallAdd": "all",
    "Online": "all"
  }
}
```
**Possible Values**:
- `all` - All
- `contacts` - Contacts only
- `contact_blacklist` - My contacts except...
- `none` - Nobody
- `match_last_seen` - Same as "Last Seen"

**cURL example**:
```bash
curl -X GET http://localhost:4000/user/privacy \
  -H "apikey: SUA-CHAVE-API"
```
---

### Configure Privacy

Configure account privacy settings.

**Endpoint**: `POST /user/privacy`

**Body**:
```json
{
  "groupAdd": "contacts",
  "lastSeen": "contacts",
  "status": "contacts",
  "profile": "all",
  "readReceipts": "all",
  "callAdd": "all",
  "online": "all"
}
```
**Parameters**:

| Field | Type | Required | Description |
|-------|------|-------------|-----------|
| `groupAdd` | string | ✅ Yes | Who can add me to groups |
| `lastSeen` | string | ✅ Yes | Who sees my "last seen" |
| `status` | string | ✅ Yes | Who sees my message/status |
| `profile` | string | ✅ Yes | Who sees my profile picture |
| `readReceipts` | string | ✅ Yes | Read receipts |
| `callAdd` | string | ✅ Yes | Who can call me |
| `online` | string | ✅ Yes | Who sees when I'm online |

**Allowed Values**: `all`, `contacts`, `contact_blacklist`, `none`, `match_last_seen`

**Successful Response (200)**:
```json
{
  "message": "success",
  "data": {
    "GroupAdd": "contacts",
    "LastSeen": "contacts",
    "Status": "contacts",
    "Profile": "all",
    "ReadReceipts": "all",
    "CallAdd": "all",
    "Online": "all"
  }
}
```
**cURL example**:
```bash
curl -X POST http://localhost:4000/user/privacy \
  -H "Content-Type: application/json" \
  -H "apikey: SUA-CHAVE-API" \
  -d '{
    "groupAdd": "contacts",
    "lastSeen": "contacts",
    "status": "contacts",
    "profile": "all",
    "readReceipts": "all",
    "callAdd": "all",
    "online": "all"
  }'
```
---

## Contact Blocking

### Block Contact

Block a contact on WhatsApp.

**Endpoint**: `POST /user/block`

**Body**:
```json
{
  "number": "5511999999999"
}
```
**Parameters**:

| Field | Type | Required | Description |
|-------|------|-------------|-----------|
| `number` | string | ✅ Yes | Contact number to block |

**Successful Response (200)**:
```json
{
  "message": "success",
  "data": {
    "DHash": "abc123",
    "PrevDHash": "def456",
    "Modifications": [
      {
        "JID": "5511999999999@s.whatsapp.net",
        "Action": "block"
      }
    ]
  }
}
```
**cURL example**:
```bash
curl -X POST http://localhost:4000/user/block \
  -H "Content-Type: application/json" \
  -H "apikey: SUA-CHAVE-API" \
  -d '{
    "number": "5511999999999"
  }'
```
---

### Unblock Contact

Unblocks a previously blocked contact.

**Endpoint**: `POST /user/unblock`

**Body**:
```json
{
  "number": "5511999999999"
}
```
**Parameters**:

| Field | Type | Required | Description |
|-------|------|-------------|-----------|
| `number` | string | ✅ Yes | Contact number to unblock |

**Successful Response (200)**:
```json
{
  "message": "success",
  "data": {
    "DHash": "abc123",
    "PrevDHash": "def456",
    "Modifications": [
      {
        "JID": "5511999999999@s.whatsapp.net",
        "Action": "unblock"
      }
    ]
  }
}
```
**cURL example**:
```bash
curl -X POST http://localhost:4000/user/unblock \
  -H "Content-Type: application/json" \
  -H "apikey: SUA-CHAVE-API" \
  -d '{
    "number": "5511999999999"
  }'
```
---

### List Blocked

Gets the list of all blocked contacts.

**Endpoint**: `GET /user/blocklist`

**Headers**:
```
apikey: SUA-CHAVE-API
```
**Successful Response (200)**:
```json
{
  "message": "success",
  "data": {
    "DHash": "abc123",
    "Modifications": [
      {
        "JID": "5511999999999@s.whatsapp.net",
        "Action": "block"
      },
      {
        "JID": "5511888888888@s.whatsapp.net",
        "Action": "block"
      }
    ]
  }
}
```
**cURL example**:
```bash
curl -X GET http://localhost:4000/user/blocklist \
  -H "apikey: SUA-CHAVE-API"
```
---

## Profile

### Change Profile Photo

Sets the WhatsApp account profile photo.

**Endpoint**: `POST /user/profilePicture`

**Body**:
```json
{
  "image": "https://exemplo.com/foto.jpg"
}
```
**Parameters**:

| Field | Type | Required | Description |
|-------|------|-------------|-----------|
| `image` | string | ✅ Yes | ImageURL |

**Note**: The image must be accessible via HTTP/HTTPS. Accepted formats: JPG, PNG.

**Successful Response (200)**:
```json
{
  "message": "success",
  "data": {
    "image": "https://exemplo.com/foto.jpg"
  }
}
```
**cURL example**:
```bash
curl -X POST http://localhost:4000/user/profilePicture \
  -H "Content-Type: application/json" \
  -H "apikey: SUA-CHAVE-API" \
  -d '{
    "image": "https://exemplo.com/minha-foto.jpg"
  }'
```
---

### Change Name

Sets the WhatsApp account display name.

**Endpoint**: `POST /user/profileName`

**Body**:
```json
{
  "name": "João Silva"
}
```
**Parameters**:

| Field | Type | Required | Description |
|-------|------|-------------|-----------|
| `name` | string | ✅ Yes | New display name |

**Successful Response (200)**:
```json
{
  "message": "success",
  "data": {
    "name": "João Silva"
  }
}
```
**cURL example**:
```bash
curl -X POST http://localhost:4000/user/profileName \
  -H "Content-Type: application/json" \
  -H "apikey: SUA-CHAVE-API" \
  -d '{
    "name": "Meu Novo Nome"
  }'
```
---

### Change Status/Message

Defines the message (status) of the WhatsApp account.

**Endpoint**: `POST /user/profileStatus`

**Body**:
```json
{
  "status": "Disponível para atendimento 24h!"
}
```
**Parameters**:

| Field | Type | Required | Description |
|-------|------|-------------|-----------|
| `status` | string | ✅ Yes | New message/status |

**Successful Response (200)**:
```json
{
  "message": "success",
  "data": {
    "status": "Disponível para atendimento 24h!"
  }
}
```
**cURL example**:
```bash
curl -X POST http://localhost:4000/user/profileStatus \
  -H "Content-Type: application/json" \
  -H "apikey: SUA-CHAVE-API" \
  -d '{
    "status": "Olá! Como posso ajudar?"
  }'
```
---

## Common Use Cases

### Validate Numbers Before Sending

Always check that the number exists before trying to send a message:
```bash
# 1. Check number
curl -X POST http://localhost:4000/user/check \
  -H "Content-Type: application/json" \
  -H "apikey: SUA-CHAVE-API" \
  -d '{
    "number": ["5511999999999"]
  }'

# 2. If IsInWhatsapp=true, use RemoteJID to send
curl -X POST http://localhost:4000/send/text \
  -H "Content-Type: application/json" \
  -H "apikey: SUA-CHAVE-API" \
  -d '{
    "number": "5511999999999@s.whatsapp.net",
    "text": "Olá!",
    "formatJid": false
  }'
```
### Configure Maximum Privacy
```bash
curl -X POST http://localhost:4000/user/privacy \
  -H "Content-Type: application/json" \
  -H "apikey: SUA-CHAVE-API" \
  -d '{
    "groupAdd": "contacts",
    "lastSeen": "none",
    "status": "contacts",
    "profile": "contacts",
    "readReceipts": "all",
    "callAdd": "contacts",
    "online": "none"
  }'
```
### Customize Full Profile
```bash
# 1. Profile photo
curl -X POST http://localhost:4000/user/profilePicture \
  -H "Content-Type: application/json" \
  -H "apikey: SUA-CHAVE-API" \
  -d '{"image": "https://exemplo.com/logo.jpg"}'

# 2.Name
curl -X POST http://localhost:4000/user/profileName \
  -H "Content-Type: application/json" \
  -H "apikey: SUA-CHAVE-API" \
  -d '{"name": "Empresa LTDA"}'

# 3. Status
curl -X POST http://localhost:4000/user/profileStatus \
  -H "Content-Type: application/json" \
  -H "apikey: SUA-CHAVE-API" \
  -d '{"status": "Atendimento 24h - (11) 99999-9999"}'
```
---

## Common Error Codes

| Code | Error | Solution |
|--------|------|---------|
| 400 | `phone number is required` | Provide the `number` field |
| 400 | `image is required` | Please provide a valid image URL |
| 500 | `instance not found` | Instance not connected |
| 500 | `no profile picture found` | User does not have a profile photo |
| 500 | `invalid phone number` | Invalid number format |

---

## Good Practices

### 1. Check Cache
Avoid checking the same number multiple times. Implement a caching system in your application:
- Store the scan result for a few hours
- Before calling the API, check if you already have the result in cache
- This reduces unnecessary requests and improves performance

### 2. Responsible Privacy
Configure appropriate privacy for business accounts:
- `readReceipts: all` - Send read receipts
- `online:contacts` - Avoid showing online to everyone
- `groupAdd:contacts` - Avoid group spam

### 3. Image Validation
When changing your profile photo, make sure the image:
- It is publicly accessible (HTTP/HTTPS)
- Is it JPG or PNG
- It has an adequate size (recommended: 640x640px)

---

## Next Steps

- [Messages API](./api-messages.md) - Send and manage messages
- [Groups API](./api-groups.md) - Manage WhatsApp groups
- [Chats API](./api-chats.md) - Manage conversations
- [API Overview](./api-overview.md)

---

**Documentation generated for Converso Whatsapp Api GO v1.0**