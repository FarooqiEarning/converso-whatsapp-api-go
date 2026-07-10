# Newsletters API

Documentation of endpoints to manage WhatsApp Newsletters (Channels).

## 📋 Index

- [Create Newsletter](#create-newsletter)
- [List Subscribed Newsletters](#list-subscribed-newsletters)
- [Newsletter information](#newsletter-information)
- [Get Newsletter by Link](#get-newsletter-by-link)
- [Subscribe to Newsletter](#subscribe-to-newsletter)
- [List Messages](#list-messages)

---

## What are Newsletters?

**Newsletters** (also called **Channels**) are a WhatsApp feature for one-way message transmission. Similar to a broadcast channel.

**Features**:
- **One-way transmission**: Only admins post, followers only read
- **No follower limit**: Unlike groups (1024) or broadcast lists (256)
- **Privacy**: Followers do not see who else follows the channel
- **Reactions**: Followers can react to messages
- **Public or private content**: Configurable

---

## Create Newsletter

Create a new channel (newsletter) on WhatsApp.

**Endpoint**: `POST /newsletter/create`

**Headers**:
```
Content-Type: application/json
apikey: SUA-CHAVE-API
```
**Body**:
```json
{
  "name": "Notícias da Empresa",
  "description": "Canal oficial de comunicados e novidades"
}
```
**Parameters**:

| Field | Type | Required | Description |
|-------|------|-------------|-----------|
| `name` | string | ✅ Yes | Channel name |
| `description` | string | ❌ No | Channel description |

**Successful Response (200)**:
```json
{
  "message": "success",
  "data": {
    "ID": "120363XXXXXXXXXX@newsletter",
    "Name": "Notícias da Empresa",
    "Description": "Canal oficial de comunicados e novidades",
    "SubscriberCount": 0,
    "CreationTime": 1699000000,
    "Settings": {
      "ReactionCodes": ["👍", "❤️", "😂", "😮", "😢", "🙏"]
    },
    "ThreadMetadata": {
      "CreationTime": 1699000000
    }
  }
}
```
**Response Fields**:
- `ID`: unique JID of the channel (@newsletter format)
- `Name`: Channel name
- `Description`: Description
- `SubscriberCount`: Number of followers
- `Settings.ReactionCodes`: Allowed reactions

**cURL example**:
```bash
curl -X POST http://localhost:4000/newsletter/create \
  -H "Content-Type: application/json" \
  -H "apikey: SUA-CHAVE-API" \
  -d '{
    "name": "Canal de Ofertas",
    "description": "Promoções e ofertas exclusivas"
  }'
```
---

##List Subscribed Newsletters

Lists all the channels you are following.

**Endpoint**: `GET /newsletter/list`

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
      "ID": "120363XXXXXXXXXX@newsletter",
      "Name": "Canal de Ofertas",
      "Description": "Promoções exclusivas",
      "SubscriberCount": 1523,
      "Role": "SUBSCRIBER",
      "Settings": {
        "ReactionCodes": ["👍", "❤️", "😂"]
      }
    },
    {
      "ID": "120363YYYYYYYYYY@newsletter",
      "Name": "Notícias Tech",
      "Description": "Últimas novidades em tecnologia",
      "SubscriberCount": 5420,
      "Role": "OWNER",
      "Settings": {
        "ReactionCodes": ["👍", "❤️"]
      }
    }
  ]
}
```
**Possible Roles**:
- `OWNER`: You are the creator/owner of the channel
- `ADMIN`: You are an administrator
- `SUBSCRIBER`: You are just a follower

**cURL example**:
```bash
curl -X GET http://localhost:4000/newsletter/list \
  -H "apikey: SUA-CHAVE-API"
```
---

## Newsletter Information

Gets detailed information for a specific channel.

**Endpoint**: `POST /newsletter/info`

**Body**:
```json
{
  "jid": "120363XXXXXXXXXX@newsletter"
}
```
**Parameters**:

| Field | Type | Required | Description |
|-------|------|-------------|-----------|
| `jid` | string (JID) | ✅ Yes | Channel JID |

**Successful Response (200)**:
```json
{
  "message": "success",
  "data": {
    "ID": "120363XXXXXXXXXX@newsletter",
    "State": "ACTIVE",
    "Name": "Canal de Ofertas",
    "Description": "Promoções exclusivas",
    "SubscriberCount": 1523,
    "VerificationState": "VERIFIED",
    "Role": "SUBSCRIBER",
    "Settings": {
      "ReactionCodes": ["👍", "❤️", "😂", "😮", "😢", "🙏"]
    },
    "ThreadMetadata": {
      "CreationTime": 1699000000
    },
    "ViewerMetadata": {
      "MuteState": "UNMUTED",
      "ViewerRole": "SUBSCRIBER"
    }
  }
}
```
**Additional Fields**:
- `State`: ACTIVE, SUSPENDED, GEOSUSPENDED
- `VerificationState`: VERIFIED (verified channel) or not
- `ViewerMetadata.MuteState`: MUTED or UNMUTED

**cURL example**:
```bash
curl -X POST http://localhost:4000/newsletter/info \
  -H "Content-Type: application/json" \
  -H "apikey: SUA-CHAVE-API" \
  -d '{
    "jid": "120363XXXXXXXXXX@newsletter"
  }'
```
---

## Get Newsletter via Link

Gets information from a channel via the invite link.

**Endpoint**: `POST /newsletter/link`

**Body**:
```json
{
  "key": "ABC123XYZ"
}
```
**Parameters**:

| Field | Type | Required | Description |
|-------|------|-------------|-----------|
| `key` | string | ✅ Yes | Invitation Link Code |

**Note**: The `key` is the part after `https://whatsapp.com/channel/` in the channel link.

**Example Link**:
```
https://whatsapp.com/channel/ABC123XYZ
                              ↑
                          Este é o key
```
**Successful Response (200)**:
```json
{
  "message": "success",
  "data": {
    "ID": "120363XXXXXXXXXX@newsletter",
    "Name": "Canal Público",
    "Description": "Nosso canal oficial",
    "SubscriberCount": 2547,
    "VerificationState": "VERIFIED",
    "Settings": {
      "ReactionCodes": ["👍", "❤️"]
    }
  }
}
```
**cURL example**:
```bash
curl -X POST http://localhost:4000/newsletter/link \
  -H "Content-Type: application/json" \
  -H "apikey: SUA-CHAVE-API" \
  -d '{
    "key": "ABC123XYZ"
  }'
```
---

## Subscribe to Newsletter

Subscribe (follow) the WhatsApp channel.

**Endpoint**: `POST /newsletter/subscribe`

**Body**:
```json
{
  "jid": "120363XXXXXXXXXX@newsletter"
}
```
**Parameters**:

| Field | Type | Required | Description |
|-------|------|-------------|-----------|
| `jid` | string (JID) | ✅ Yes | Channel JID |

**Note**: To obtain the JID, first use `/newsletter/link` with the invitation code.

**Successful Response (200)**:
```json
{
  "message": "success"
}
```
**cURL example**:
```bash
curl -X POST http://localhost:4000/newsletter/subscribe \
  -H "Content-Type: application/json" \
  -H "apikey: SUA-CHAVE-API" \
  -d '{
    "jid": "120363XXXXXXXXXX@newsletter"
  }'
```
---

## List Messages

Get messages from a channel.

**Endpoint**: `POST /newsletter/messages`

**Body**:
```json
{
  "jid": "120363XXXXXXXXXX@newsletter",
  "count": 20,
  "before_id": 0
}
```
**Parameters**:

| Field | Type | Required | Description |
|-------|------|-------------|-----------|
| `jid` | string (JID) | ✅ Yes | Channel JID |
| `count` | int | ❌ No | Number of messages (default: 20, max: 100) |
| `before_id` | int | ❌ No | Message ID for pagination (0 = most recent) |

**Pagination**: Use the `ServerID` of the last message as `before_id` to search for older messages.

**Successful Response (200)**:
```json
{
  "message": "success",
  "data": [
    {
      "MessageServerID": 12345,
      "ViewsCount": 1234,
      "Message": {
        "conversation": "Bem-vindos ao nosso canal!"
      },
      "ReactionCounts": {
        "👍": 45,
        "❤️": 89
      }
    },
    {
      "MessageServerID": 12344,
      "ViewsCount": 2156,
      "Message": {
        "imageMessage": {
          "url": "https://...",
          "caption": "Promoção imperdível!"
        }
      },
      "ReactionCounts": {
        "👍": 124,
        "😮": 23
      }
    }
  ]
}
```
**Response Fields**:
- `MessageServerID`: unique ID of the message
- `ViewsCount`: Number of views
- `Message`: Message content (text, image, etc.)
- `ReactionCounts`: Count of each reaction

**cURL example**:
```bash
# Search last 20 messages
curl -X POST http://localhost:4000/newsletter/messages \
  -H "Content-Type: application/json" \
  -H "apikey: SUA-CHAVE-API" \
  -d '{
    "jid": "120363XXXXXXXXXX@newsletter",
    "count": 20
  }'

# Search 20 previous messages (pagination)
curl -X POST http://localhost:4000/newsletter/messages \
  -H "Content-Type: application/json" \
  -H "apikey: SUA-CHAVE-API" \
  -d '{
    "jid": "120363XXXXXXXXXX@newsletter",
    "count": 20,
    "before_id": 12340
  }'
```
---

## Complete Flows

### 1. Create and Configure Channel
```bash
# 1. Create channel
NEWSLETTER_JID=$(curl -s -X POST http://localhost:4000/newsletter/create \
  -H "Content-Type: application/json" \
  -H "apikey: SUA-CHAVE-API" \
  -d '{
    "name": "Ofertas Especiais",
    "description": "Promoções exclusivas para você"
  }' | jq -r '.data.ID')

echo "Canal criado: $NEWSLETTER_JID"

# 2. Get information
curl -X POST http://localhost:4000/newsletter/info \
  -H "Content-Type: application/json" \
  -H "apikey: SUA-CHAVE-API" \
  -d "{"jid": "$NEWSLETTER_JID"}"
```
### 2. Sign up via Link

To subscribe to a channel using an invite link:

1. **Get channel information**:
   - Use `POST /newsletter/link` with the invitation `key`
   - Response includes name, description, follower count and channel JID

2. **Sign up**:
   - Use `POST /newsletter/subscribe` with the obtained JID
   - If it returns status 200, the registration was successful

### 3. Read Recent Messages

To search for messages published in a channel:

1. Use `POST /newsletter/messages` with:
   - `jid`: JID of the channel
   - `count`: How many messages to fetch (ex: 20)
   - `before_id`: ID of the previous message (use 0 for the most recent)

2. The response includes for each message:
   - `MessageServerID`: message ID
   - `ViewsCount`: Number of views
   - `Message`: Message content
   - `ReactionCounts`: Emoji reaction counters

---

## Use Cases

### 1. Company/Brand

- **Launches**: Announce new products
- **Promotions**: Publicize exclusive offers
- **News**: Corporate announcements
- **Blog**: Share articles

### 2. Influencer / Content Creator

- **Exclusive content**: Posts for followers
- **Behind the Scenes**: Behind-the-scenes photos and videos
- **Announcements**: New videos, lives, events

### 3. Media / Journalism

- **News**: Breaking news
- **Analysis**: Opinion articles
- **Entertainment**: Exclusive content

### 4. Education

- **Tips**: Educational content
- **Classes**: Links to live classes
- **Materials**: Share PDFs, links

---

## Send Messages on the Channel

To send messages on your channel, use the normal **Messaging API**, passing the channel JID:
```bash
curl -X POST http://localhost:4000/send/text \
  -H "Content-Type: application/json" \
  -H "apikey: SUA-CHAVE-API" \
  -d '{
    "number": "120363XXXXXXXXXX@newsletter",
    "text": "🔥 Promoção Relâmpago! 50% OFF em todos os produtos!"
  }'
```
Works with all message types:
-Text
- Image
- Video
-Document
- Location
-Poll

---

## Limitations and Observations

### Permissions

- **Create channel**: Any user
- **Post**: OWNER and ADMIN only
- **View messages**: All followers
- **React**: All followers (if allowed)

### WhatsApp Limitations

| Appearance | Limitation |
|---------|-----------|
| Number of followers | Unlimited |
| Messages per day | Undocumented |
| DescriptionSize | ~255 characters |
| Reactions | Up to 7 configurable emojis |

### Differences: Newsletter vs Group vs List

| Appearance | Newsletter | Group | Broadcast List |
|---------|-----------|-------|---------------------|
| Followers | Unlimited | 1024 | 256 |
| Communication | Unidirectional | Bidirectional | Unidirectional |
| Privacy | Anonymous | Everyone sees everyone | Anonymous |
| Reactions | Yes | Yes | No |
| Answers | No | Yes | Yes (private) |

---

## Common Error Codes

| Code | Error | Solution |
|--------|------|---------|
| 400 | `name is required` | Provide channel name |
| 400 | `jid is required` | Provide the channel JID |
| 400 | `key is required` | Provide link code |
| 500 | `instance not found` | Instance not connected |
| 500 | `error create newsletter` | Failed to create (try different name) |
| 500 | `error list newsletter` | Failed to scan for channels |

---

## Good Practices

### 1. Clear Name and Description
```json
{
  "name": "Tech News Daily",
  "description": "Últimas notícias de tecnologia todos os dias às 9h"
}
```
### 2. Post Consistency

- Set frequency (daily, weekly)
- Maintain regular schedules
- Notify if there are breaks

### 3. Quality Content

- Concise texts
- High quality images
- Relevant information
- Avoid spam

### 4. Engagement

- Use polls
- Allow relevant reactions
- Answer questions (on other channels)

### 5. Disclosure

Share the channel link:
```
https://whatsapp.com/channel/ABC123XYZ
```
---

## Next Steps

- [Messages API](./api-messages.md) - Send content to the channel
- [Groups API](./api-groups.md) - Compare with groups
- [Community API](./api-community.md) - Organize multiple channels
- [API Overview](./api-overview.md)

---

**Documentation generated for Converso Whatsapp Api GO v1.0**