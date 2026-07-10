# Messaging API

Complete documentation of endpoints for sending and managing WhatsApp messages.

## 📋 Index

### Send Messages
- [Send Text](#send-text)
- [Send Link with Preview](#send-link-with-preview)
- [Send Media](#send-media)
- [Send Poll](#send-poll)
- [Send Sticker](#send-sticker)
- [Send Location](#send-location)
- [Send Contact](#send-contact)
- [Send Buttons](api-interactive.md#send-buttons) ➡️ **See [Interactive Messaging API](api-interactive.md)**
- [Send List](api-interactive.md#send-list) ➡️ **See [Interactive Messaging API](api-interactive.md)**
- [Send Carousel](api-interactive.md#send-carousel) ➡️ **See [Interactive Messaging API](api-interactive.md)**

### Manage Messages
- [React to Message](#react-to-message)
- [Mark as Read](#mark-as-read)
- [Edit Message](#edit-message)
- [Delete Message](#delete-message)
- [Chat Presence](#chat-presence)
- [Media Download](#media-download)
- [Message Status](#message-status)

---

## Send Messages

### Send Text

Send a simple text message.

**Endpoint**: `POST /send/text`

**Headers**:
```
Content-Type: application/json
apikey: SUA-CHAVE-API
```
**Body**:
```json
{
  "number": "5511999999999",
  "text": "Olá! Como posso ajudar?",
  "id": "msg-custom-123",
  "delay": 1000,
  "mentionedJid": "5511888888888@s.whatsapp.net",
  "mentionAll": false,
  "formatJid": true,
  "quoted": {
    "messageId": "BAE5...",
    "participant": "5511999999999@s.whatsapp.net"
  }
}
```
**Parameters**:

| Field | Type | Mandatory | Description |
|-------|------|-------------|-----------|
| `number` | string | ✅ Yes | Recipient number (format: DDI + DDD + number) |
| `text` | string | ✅ Yes | Message text |
| `id` | string | ❌ No | Custom ID (if empty, will be generated automatically) |
| `delay` | int32 | ❌ No | Delay in milliseconds before sending |
| `mentionedJid` | string | ❌ No | User JID to mention |
| `mentionAll` | bool | ❌ No | Mention all participants (groups only) |
| `formatJid` | bool | ❌ No | Automatically format number (default: true) |
| `quoted` | object | ❌ No | Message to be quoted |

**Successful Response (200)**:
```json
{
  "message": "success",
  "data": {
    "Info": {
      "ID": "3EB0C5A277F7F9B6C599",
      "ServerID": 12345,
      "Timestamp": "2025-11-11T10:30:00Z",
      "Type": "ExtendedTextMessage"
    }
  }
}
```
**Error Response (400)**:
```json
{
  "error": "phone number is required"
}
```
**cURL example**:
```bash
curl -X POST http://localhost:4000/send/text \
  -H "Content-Type: application/json" \
  -H "apikey: SUA-CHAVE-API" \
  -d '{
    "number": "5511999999999",
    "text": "Olá! Esta é uma mensagem de teste."
  }'
```
---

### Send Link with Preview

Send a message with a link preview (title, description, image).

**Endpoint**: `POST /send/link`

**Body**:
```json
{
  "number": "5511999999999",
  "text": "Confira este artigo: https://example.com/artigo",
  "title": "Título do Link",
  "url": "https://example.com/artigo",
  "description": "Descrição do conteúdo",
  "imgUrl": "https://example.com/imagem.jpg"
}
```
**Parameters**:

| Field | Type | Mandatory | Description |
|-------|------|-------------|-----------|
| `number` | string | ✅ Yes | Recipient number |
| `text` | string | ✅ Yes | Text with URL |
| `title` | string | ❌ No | Preview title (automatically extracted if empty) |
| `url` | string | ❌ No | Link URL |
| `description` | string | ❌ No | Description (automatically extracted if empty) |
| `imgUrl` | string | ❌ No | Preview image URL |

**Note**: If `title`, `description` or `imgUrl` are not provided, the system will attempt to automatically extract Open Graph metadata from the URL.

**Successful Response (200)**:
```json
{
  "message": "success",
  "data": {
    "Info": {
      "ID": "3EB0C5A277F7F9B6C599",
      "Type": "ExtendedTextMessage"
    }
  }
}
```
**cURL example**:
```bash
curl -X POST http://localhost:4000/send/link \
  -H "Content-Type: application/json" \
  -H "apikey: SUA-CHAVE-API" \
  -d '{
    "number": "5511999999999",
    "text": "Veja esta notícia: https://g1.globo.com/tecnologia"
  }'
```
---

### Send Media

Send image, video, audio or document. Supports sending via **URL** or **local file** (multipart/form-data).

**Endpoint**: `POST /send/media`

#### Option 1: Send by URL

**Body (JSON)**:
```json
{
  "number": "5511999999999",
  "url": "https://example.com/imagem.jpg",
  "type": "image",
  "caption": "Confira esta imagem!",
  "filename": "foto.jpg"
}
```
#### Option 2: Send File (multipart/form-data)

**Body (form-data)**:
```
number: 5511999999999
type: image
caption: Confira esta imagem!
filename: foto.jpg
file: [arquivo binário]
delay: 0
```
**Parameters**:

| Field | Type | Required | Description |
|-------|------|-------------|-----------|
| `number` | string | ✅ Yes | Recipient number |
| `type` | string | ✅ Yes | Type: `image`, `video`, `audio`, `document` |
| `url` | string | ✅ Yes (URL) | Media URL (if not uploading file) |
| `file` | binary | ✅ Yes (file) | Binary file (if not send URL) |
| `caption` | string | ❌ No | Media Caption |
| `filename` | string | ❌ No | File name |

**Accepted Media Types**:

| Type | Accepted Formats | Observations |
|------|------------------|-------------|
| `image` | JPG, PNG, WebP | WebP converted to JPEG |
| `video` | MP4 | MP4 only |
| `audio` | Any | Converted to Opus (PTT) automatically |
| `document` | Any | Any file type |

**Audio**: The system automatically converts any audio format to **Opus** (WhatsApp PTT format). You can use a local converter (ffmpeg) or external API (configurable via `API_AUDIO_CONVERTER`).

**Successful Response (200)**:
```json
{
  "message": "success",
  "data": {
    "Info": {
      "ID": "3EB0C5A277F7F9B6C599",
      "Type": "ImageMessage"
    }
  }
}
```
**Error Response (400)**:
```json
{
  "error": "Invalid file format: 'image/gif'. Only 'image/jpeg', 'image/png' and 'image/webp' are accepted"
}
```
**Example cURL (URL)**:
```bash
curl -X POST http://localhost:4000/send/media \
  -H "Content-Type: application/json" \
  -H "apikey: SUA-CHAVE-API" \
  -d '{
    "number": "5511999999999",
    "url": "https://exemplo.com/produto.jpg",
    "type": "image",
    "caption": "Novo produto disponível!"
  }'
```
**cURL Example (File)**:
```bash
curl -X POST http://localhost:4000/send/media \
  -H "apikey: SUA-CHAVE-API" \
  -F "number=5511999999999" \
  -F "type=image" \
  -F "caption=Foto enviada" \
  -F "file=@/caminho/para/imagem.jpg"
```
---

### Send Poll

Create a poll (poll) with multiple options.

**Endpoint**: `POST /send/poll`

**Body**:
```json
{
  "number": "5511999999999",
  "question": "Qual seu horário preferido?",
  "maxAnswer": 1,
  "options": [
    "Manhã (8h-12h)",
    "Tarde (13h-18h)",
    "Noite (19h-22h)"
  ]
}
```
**Parameters**:

| Field | Type | Required | Description |
|-------|------|-------------|-----------|
| `number` | string | ✅ Yes | Recipient number |
| `question` | string | ✅ Yes | Poll Question |
| `options` | array | ✅ Yes | Options (minimum 2) |
| `maxAnswer` | int | ❌ No | Maximum number of responses allowed |

**Successful Response (200)**:
```json
{
  "message": "success",
  "data": {
    "Info": {
      "ID": "3EB0C5A277F7F9B6C599",
      "Type": "PollCreationMessage"
    }
  }
}
```
**Error Response (400)**:
```json
{
  "error": "minimum 2 options are required"
}
```
**cURL example**:
```bash
curl -X POST http://localhost:4000/send/poll \
  -H "Content-Type: application/json" \
  -H "apikey: SUA-CHAVE-API" \
  -d '{
    "number": "5511999999999",
    "question": "Qual plano você prefere?",
    "maxAnswer": 1,
    "options": ["Básico", "Intermediário", "Premium"]
  }'
```
---

### Send Sticker

Send a sticker via URL.

**Endpoint**: `POST /send/sticker`

**Body**:
```json
{
  "number": "5511999999999",
  "sticker": "https://example.com/sticker.webp"
}
```
**Parameters**:

| Field | Type | Required | Description |
|-------|------|-------------|-----------|
| `number` | string | ✅ Yes | Recipient number |
| `sticker` | string | ✅ Yes | Image URL (automatically converted to WebP) |

**Note**: The system automatically converts the image to WebP format (WhatsApp sticker format).

**Successful Response (200)**:
```json
{
  "message": "success",
  "data": {
    "Info": {
      "ID": "3EB0C5A277F7F9B6C599",
      "Type": "StickerMessage"
    }
  }
}
```
**cURL example**:
```bash
curl -X POST http://localhost:4000/send/sticker \
  -H "Content-Type: application/json" \
  -H "apikey: SUA-CHAVE-API" \
  -d '{
    "number": "5511999999999",
    "sticker": "https://exemplo.com/figurinha.png"
  }'
```
---

### Send Location

Sends a geographic location.

**Endpoint**: `POST /send/location`

**Body**:
```json
{
  "number": "5511999999999",
  "name": "Escritório Central",
  "address": "Av. Paulista, 1000 - São Paulo, SP",
  "latitude": -23.5505199,
  "longitude": -46.6333094
}
```
**Parameters**:

| Field | Type | Required | Description |
|-------|------|-------------|-----------|
| `number` | string | ✅ Yes | Recipient number |
| `latitude` | float64 | ✅ Yes | Location Latitude |
| `longitude` | float64 | ✅ Yes | Location longitude |
| `name` | string | ✅ Yes | Location name |
| `address` | string | ✅ Yes | Location address |

**Successful Response (200)**:
```json
{
  "message": "success",
  "data": {
    "Info": {
      "ID": "3EB0C5A277F7F9B6C599",
      "Type": "LocationMessage"
    }
  }
}
```
**cURL example**:
```bash
curl -X POST http://localhost:4000/send/location \
  -H "Content-Type: application/json" \
  -H "apikey: SUA-CHAVE-API" \
  -d '{
    "number": "5511999999999",
    "name": "Teatro Municipal",
    "address": "Praça Ramos de Azevedo, São Paulo",
    "latitude": -23.5454614,
    "longitude": -46.6369813
  }'
```
---

### Send Contact

Sends a contact card (VCard).

**Endpoint**: `POST /send/contact`

**Body**:
```json
{
  "number": "5511999999999",
  "vcard": {
    "fullName": "João Silva",
    "phone": "5511888888888",
    "organization": "Empresa LTDA"
  }
}
```
**Parameters**:

| Field | Type | Required | Description |
|-------|------|-------------|-----------|
| `number` | string | ✅ Yes | Recipient number |
| `vcard.fullName` | string | ✅ Yes | Contact's full name |
| `vcard.phone` | string | ✅ Yes | Contact phone |
| `vcard.organization` | string | ❌ No | Company/organization |

**Successful Response (200)**:
```json
{
  "message": "success",
  "data": {
    "Info": {
      "ID": "3EB0C5A277F7F9B6C599",
      "Type": "ContactMessage"
    }
  }
}
```
**cURL example**:
```bash
curl -X POST http://localhost:4000/send/contact \
  -H "Content-Type: application/json" \
  -H "apikey: SUA-CHAVE-API" \
  -d '{
    "number": "5511999999999",
    "vcard": {
      "fullName": "Maria Santos",
      "phone": "5511777777777",
      "organization": "Vendas LTDA"
    }
  }'
```
---

### Send Buttons

> ⚠️ **DEPRECIATED ENDPOINT**
> 
> This endpoint **no longer works**. WhatsApp has discontinued support for interactive buttons for accounts that are not official Business API.
> 
> **Alternatives**:
> - Use **Polls** to collect responses
> - Use **text messages** with instructions
> - For advanced solutions, migrate to official WhatsApp Business API

~~Send message with interactive buttons. Supports different types of buttons.~~

**Endpoint**: ~~`POST /send/button`~~

**Body**:
```json
{
  "number": "5511999999999",
  "title": "Escolha uma opção",
  "description": "Selecione o que deseja fazer",
  "footer": "Powered by Converso Whatsapp Api GO",
  "buttons": [
    {
      "type": "reply",
      "displayText": "Ver Produtos",
      "id": "btn_produtos"
    },
    {
      "type": "url",
      "displayText": "Site Oficial",
      "url": "https://exemplo.com"
    },
    {
      "type": "call",
      "displayText": "Ligar",
      "phoneNumber": "5511999999999"
    }
  ]
}
```
**Parameters**:

| Field | Type | Required | Description |
|-------|------|-------------|-----------|
| `number` | string | ✅ Yes | Recipient number |
| `title` | string | ✅ Yes | Message title |
| `description` | string | ✅ Yes | Message description/body |
| `footer` | string | ✅ Yes | Message footer |
| `buttons` | array | ✅ Yes | Button array (max 3 for reply type) |

**Types of Buttons**:

| Type | Required Fields | Description | Limitations |
|------|--------|-----------|------------|
| `reply` | `displayText`, `id` | Quick Reply Button | Max 3, cannot mix with other types |
| `copy` | `displayText`, `copyCode` | Copy text | - |
| `url` | `displayText`, `url` | Open URL | - |
| `call` | `displayText`, `phoneNumber` | Call number | - |
| `pix` | `name`, `key`, `keyType`, `currency` | PIX payment (Brazil) | Cannot combine with others |

**PIX button**:
```json
{
  "type": "pix",
  "name": "Loja Exemplo",
  "key": "exemplo@pix.com",
  "keyType": "email",
  "currency": "BRL"
}
```
PIX key types: `phone`, `email`, `cpf`, `cnpj`, `random` (EVP).

**Successful Response (200)**:
```json
{
  "message": "success",
  "data": {
    "Info": {
      "ID": "3EB0C5A277F7F9B6C599",
      "Type": "ButtonMessage"
    }
  }
}
```
**Error Response (400)**:
```json
{
  "error": "máximo de 3 botões do tipo 'reply' permitidos"
}
```
**cURL example**:
```bash
curl -X POST http://localhost:4000/send/button \
  -H "Content-Type: application/json" \
  -H "apikey: SUA-CHAVE-API" \
  -d '{
    "number": "5511999999999",
    "title": "Atendimento",
    "description": "Como podemos ajudar?",
    "footer": "Suporte 24h",
    "buttons": [
      {"type": "reply", "displayText": "Falar com Vendas", "id": "vendas"},
      {"type": "reply", "displayText": "Suporte Técnico", "id": "suporte"}
    ]
  }'
```
---

### Send List

> ⚠️ **DEPRECIATED ENDPOINT**
> 
> This endpoint **no longer works**. WhatsApp has discontinued support for interactive lists for accounts that are not official Business API.
> 
> **Alternatives**:
> - Use **Polls** to select options
> - Use **text messages** with numbering
> - For advanced solutions, migrate to official WhatsApp Business API

~~Send message with interactive list menu.~~

**Endpoint**: ~~`POST /send/list`~~

**Body**:
```json
{
  "number": "5511999999999",
  "title": "Nossos Serviços",
  "description": "Selecione um serviço",
  "buttonText": "Ver Opções",
  "footerText": "Atendimento 24h",
  "sections": [
    {
      "title": "Planos",
      "rows": [
        {
          "title": "Plano Básico",
          "description": "R$ 29,90/mês",
          "rowId": "plano_basico"
        },
        {
          "title": "Plano Premium",
          "description": "R$ 59,90/mês",
          "rowId": "plano_premium"
        }
      ]
    },
    {
      "title": "Suporte",
      "rows": [
        {
          "title": "Falar com Atendente",
          "description": "Chat ao vivo",
          "rowId": "atendente"
        }
      ]
    }
  ]
}
```
**Parameters**:

| Field | Type | Required | Description |
|-------|------|-------------|-----------|
| `number` | string | ✅ Yes | Recipient number |
| `title` | string | ✅ Yes | Message title |
| `description` | string | ✅ Yes | Description/body |
| `buttonText` | string | ✅ Yes | Text of the button that opens the list |
| `footerText` | string | ✅ Yes | Message footer |
| `sections` | array | ✅ Yes | List Sections |

**Section Structure**:

| Field | Type | Required | Description |
|-------|------|-------------|-----------|
| `title` | string | ✅ Yes | Section title |
| `rows` | array | ✅ Yes | Section lines |

**Row Structure**:

| Field | Type | Required | Description |
|-------|------|-------------|-----------|
| `title` | string | ✅ Yes | Option title |
| `description` | string | ❌ No | Option description |
| `rowId` | string | ✅ Yes | Option unique ID |

**Successful Response (200)**:
```json
{
  "message": "success",
  "data": {
    "Info": {
      "ID": "3EB0C5A277F7F9B6C599",
      "Type": "ListMessage"
    }
  }
}
```
**cURL example**:
```bash
curl -X POST http://localhost:4000/send/list \
  -H "Content-Type: application/json" \
  -H "apikey: SUA-CHAVE-API" \
  -d '{
    "number": "5511999999999",
    "title": "Menu Principal",
    "description": "Escolha uma categoria",
    "buttonText": "Ver Menu",
    "footerText": "Delivery 24h",
    "sections": [
      {
        "title": "Pratos",
        "rows": [
          {"title": "Pizza", "description": "A partir de R$ 35", "rowId": "pizza"},
          {"title": "Hambúrguer", "description": "A partir de R$ 25", "rowId": "burger"}
        ]
      }
    ]
  }'
```
---

## Manage Messages

### React to Message

Add or remove a reaction (emoji) in a message.

**Endpoint**: `POST /message/react`

**Body**:
```json
{
  "number": "5511999999999",
  "reaction": "👍",
  "id": "3EB0C5A277F7F9B6C599",
  "fromMe": false,
  "participant": "5511888888888@s.whatsapp.net"
}
```
**Parameters**:

| Field | Type | Mandatory | Description |
|-------|------|-------------|-----------|
| `number` | string | ✅ Yes | Chat number (individual or group) |
| `reaction` | string | ✅ Yes | Reaction emoji (or "remove" to remove) |
| `id` | string | ✅ Yes | Message ID to react |
| `fromMe` | bool | ✅ Yes | If the message was sent by you (true/false) |
| `participant` | string | ❌ No | Author JID (required in groups when fromMe=false) |

**Note**: To remove a reaction, use `"reaction": "remove"`.

**Successful Response (200)**:
```json
{
  "message": "success",
  "data": {
    "Info": {
      "ID": "3EB0C5A277F7F9B6C599",
      "Type": "ReactionMessage"
    }
  }
}
```
**cURL example**:
```bash
# Add reaction
curl -X POST http://localhost:4000/message/react \
  -H "Content-Type: application/json" \
  -H "apikey: SUA-CHAVE-API" \
  -d '{
    "number": "5511999999999",
    "reaction": "❤️",
    "id": "3EB0C5A277F7F9B6C599",
    "fromMe": false
  }'

# Remove reaction
curl -X POST http://localhost:4000/message/react \
  -H "Content-Type: application/json" \
  -H "apikey: SUA-CHAVE-API" \
  -d '{
    "number": "5511999999999",
    "reaction": "remove",
    "id": "3EB0C5A277F7F9B6C599",
    "fromMe": false
  }'
```
---

### Mark as Read

Mark message(s) as read.

**Endpoint**: `POST /message/markread`

**Body**:
```json
{
  "number": "5511999999999",
  "id": [
    "3EB0C5A277F7F9B6C599",
    "3EB0C5A277F7F9B6C600"
  ]
}
```
**Parameters**:

| Field | Type | Mandatory | Description |
|-------|------|-------------|-----------|
| `number` | string | ✅ Yes | Chat number |
| `id` | array | ✅ Yes | Array of message IDs to mark as read |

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
curl -X POST http://localhost:4000/message/markread \
  -H "Content-Type: application/json" \
  -H "apikey: SUA-CHAVE-API" \
  -d '{
    "number": "5511999999999",
    "id": ["3EB0C5A277F7F9B6C599"]
  }'
```
---

### Edit Message

Edit the content of a sent message.

**Endpoint**: `POST /message/edit`

**Body**:
```json
{
  "chat": "5511999999999@s.whatsapp.net",
  "messageId": "3EB0C5A277F7F9B6C599",
  "message": "Texto editado da mensagem"
}
```
**Parameters**:

| Field | Type | Mandatory | Description |
|-------|------|-------------|-----------|
| `chat` | string | ✅ Yes | Chat JID |
| `messageId` | string | ✅ Yes | Message ID to edit |
| `message` | string | ✅ Yes | New message text |

**Note**: You can only edit text messages sent by you (fromMe=true).

**Successful Response (200)**:
```json
{
  "message": "success",
  "data": {
    "messageId": "3EB0C5A277F7F9B6C599",
    "timestamp": "2025-11-11T10:30:00Z"
  }
}
```
**cURL example**:
```bash
curl -X POST http://localhost:4000/message/edit \
  -H "Content-Type: application/json" \
  -H "apikey: SUA-CHAVE-API" \
  -d '{
    "chat": "5511999999999@s.whatsapp.net",
    "messageId": "3EB0C5A277F7F9B6C599",
    "message": "Mensagem corrigida"
  }'
```
---

### Delete Message

Deletes a message for everyone (revoke).

**Endpoint**: `POST /message/delete`

**Body**:
```json
{
  "chat": "5511999999999@s.whatsapp.net",
  "messageId": "3EB0C5A277F7F9B6C599"
}
```
**Parameters**:

| Field | Type | Required | Description |
|-------|------|-------------|-----------|
| `chat` | string | ✅ Yes | Chat JID |
| `messageId` | string | ✅ Yes | Message ID to delete |

**Note**: It is only possible to delete messages sent by you. WhatsApp has a time limit for deleting messages (usually up to 1 hour).

**Successful Response (200)**:
```json
{
  "message": "success",
  "data": {
    "messageId": "3EB0C5A277F7F9B6C599",
    "timestamp": "2025-11-11T10:30:00Z"
  }
}
```
**cURL example**:
```bash
curl -X POST http://localhost:4000/message/delete \
  -H "Content-Type: application/json" \
  -H "apikey: SUA-CHAVE-API" \
  -d '{
    "chat": "5511999999999@s.whatsapp.net",
    "messageId": "3EB0C5A277F7F9B6C599"
  }'
```
---

### Chat Presence

Sets the chat presence status (typing, recording audio, online).

**Endpoint**: `POST /message/presence`

**Body**:
```json
{
  "number": "5511999999999",
  "state": "composing",
  "isAudio": false
}
```
**Parameters**:

| Field | Type | Required | Description |
|-------|------|-------------|-----------|
| `number` | string | ✅ Yes | Chat number |
| `state` | string | ✅ Yes | Status: `composing`, `paused`, `recording`, `available`, `unavailable` |
| `isAudio` | bool | ❌ No | If true, shows "recording audio" (only with state=composing) |

**Available States**:
- `composing` - Typing...
- `paused` - Stop typing
- `recording` - Recording audio (use isAudio=true)
- `available` - Online
- `unavailable` - Offline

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
# Show "typing..."
curl -X POST http://localhost:4000/message/presence \
  -H "Content-Type: application/json" \
  -H "apikey: SUA-CHAVE-API" \
  -d '{
    "number": "5511999999999",
    "state": "composing",
    "isAudio": false
  }'

# Show "recording audio..."
curl -X POST http://localhost:4000/message/presence \
  -H "Content-Type: application/json" \
  -H "apikey: SUA-CHAVE-API" \
  -d '{
    "number": "5511999999999",
    "state": "composing",
    "isAudio": true
  }'

# Stop typing
curl -X POST http://localhost:4000/message/presence \
  -H "Content-Type: application/json" \
  -H "apikey: SUA-CHAVE-API" \
  -d '{
    "number": "5511999999999",
    "state": "paused"
  }'
```
---

### Media Download

Downloads media from a received message and returns it in base64.

**Endpoint**: `POST /message/downloadimage`

**Body**:
```json
{
  "message": {
    "imageMessage": {
      "url": "...",
      "mimetype": "image/jpeg",
      "fileSha256": "...",
      "fileLength": "..."
    }
  }
}
```
**Parameters**:

| Field | Type | Required | Description |
|-------|------|-------------|-----------|
| `message` | object | ✅ Yes | Complete message object (from webhook) |

**Supported Media Types**:
- `imageMessage` - Images
- `videoMessage` - Videos
- `audioMessage` - Audios
- `documentMessage` - Documents
- `stickerMessage` - Stickers (converted to PNG)

**Note**: The `message` object must be the same as the one received via webhook/event. Contains all the information necessary for download (URL, encryption keys, etc.).

**Successful Response (200)**:
```json
{
  "message": "success",
  "data": {
    "base64": "data:image/jpeg;base64,/9j/4AAQSkZJRg...",
    "timestamp": "2025-11-11T10:30:00Z"
  }
}
```
**cURL example**:
```bash
curl -X POST http://localhost:4000/message/downloadimage \
  -H "Content-Type: application/json" \
  -H "apikey: SUA-CHAVE-API" \
  -d '{
    "message": {
      "imageMessage": {
        "url": "https://mmg.whatsapp.net/...",
        "mimetype": "image/jpeg",
        "fileSha256": "...",
        "fileLength": 123456
      }
    }
  }'
```
---

### Message Status

Query the delivery/reading status of a message in the database.

**Endpoint**: `POST /message/status`

**Body**:
```json
{
  "id": "3EB0C5A277F7F9B6C599"
}
```
**Parameters**:

| Field | Type | Required | Description |
|-------|------|-------------|-----------|
| `id` | string | ✅ Yes | Message ID |

**Note**: Requires `DATABASE_SAVE_MESSAGES=true` to work. The system needs to be saving messages in the bank.

**Successful Response (200)**:
```json
{
  "message": "success",
  "data": {
    "result": {
      "id": "3EB0C5A277F7F9B6C599",
      "remoteJid": "5511999999999@s.whatsapp.net",
      "fromMe": true,
      "messageType": "conversation",
      "status": "READ",
      "timestamp": "2025-11-11T10:30:00Z"
    },
    "timestamp": "2025-11-11T10:31:00Z"
  }
}
```
**Possible Status**:
- `PENDING` - Sending
- `SENT` - Sent
- `DELIVERED` - Delivered
- `READ` - Read

**cURL example**:
```bash
curl -X POST http://localhost:4000/message/status \
  -H "Content-Type: application/json" \
  -H "apikey: SUA-CHAVE-API" \
  -d '{
    "id": "3EB0C5A277F7F9B6C599"
  }'
```
---

## Additional Resources

### Quote Messages (Quoted)

To quote/reply to a message, add the `quoted` object to any sending endpoint:
```json
{
  "number": "5511999999999",
  "text": "Respondendo sua mensagem",
  "quoted": {
    "messageId": "3EB0C5A277F7F9B6C599",
    "participant": "5511999999999@s.whatsapp.net"
  }
}
```
### Mentions in Groups

To mention users in groups, use `mentionedJid` or `mentionAll`:
```json
{
  "number": "120363XXXXXXXXXX@g.us",
  "text": "Olá @usuario, tudo bem?",
  "mentionedJid": "5511888888888@s.whatsapp.net"
}
```
Or mention them all:
```json
{
  "number": "120363XXXXXXXXXX@g.us",
  "text": "@todos Reunião às 15h!",
  "mentionAll": true
}
```
### Delay and Presence

Simulate typing before sending:
```json
{
  "number": "5511999999999",
  "text": "Mensagem com delay",
  "delay": 3000
}
```
This will show "typing..." for 3 seconds before sending the message.

### Number Verification

By default, the system checks whether the number exists on WhatsApp before sending (configurable via `CHECK_USER_EXISTS`). If disabled, messages may fail silently.

### Number Formatting

The `formatJid` parameter (default: true) automatically normalizes the number:
- Remove special characters
- Add suffix @s.whatsapp.net
- Validates format

To send to already formatted JIDs (groups, etc), use `formatJid: false`.

---

## Common Error Codes

| Code | Error | Solution |
|--------|------|---------|
| 400 | `phone number is required` | Provide the `number` field |
| 400 | `message body is required` | Provide the `text` field or content |
| 400 | `minimum 2 options are required` | Polls need at least 2 options |
| 400 | `Invalid file format` | Unsupported file format |
| 500 | `instance not found` | Instance does not exist or is not connected |
| 500 | `client disconnected` | Instance disconnected, reconnect |
| 500 | `number X is not registered on WhatsApp` | Number does not exist on WhatsApp |

---

## Good Practices

### 1. Use Delay on Multiple Messages
When sending multiple messages in a row, use the `delay` parameter to make it look more natural:
- First message: `"delay": 1000` (1 second)
- Second message: `"delay": 2000` (2 seconds)
- Third message: `"delay": 1500` (1.5 seconds)

This simulates the time it would take a person to type each message.

### 2. Check Connection Status
Before sending bulk messages, make sure your instance is connected:
```bash
curl "http://localhost:4000/instance/status" \
  -H "apikey: TOKEN-DA-INSTANCIA"
```
### 3. Error Handling
Always handle HTTP 4xx (validation) and 5xx (server) errors:
- **400**: Validation error (missing required fields, invalid format)
- **500**: Server error (instance disconnected, invalid number, etc.)

Always check the response status code and the `error` field in the returned JSON.

### 4. Use Webhooks
To receive messages, configure webhooks instead of polling:
```env
WEBHOOK_URL=https://seu-servidor.com/webhook
```
### 5. Manage Media
For audio, configure external converter for best performance:
```env
API_AUDIO_CONVERTER=https://seu-conversor.com/convert
API_AUDIO_CONVERTER_KEY=sua-chave
```
---

## Next Steps

- [User API](./api-user.md) - Manage profile and contacts
- [Groups API](./api-groups.md) - Create and manage groups
- [Events System](../advanced-features/events-system.md) - Receive webhooks
- [Full API Reference](../api-guides/api-overview.md)

---

**Documentation generated for Converso Whatsapp Api GO v1.0**