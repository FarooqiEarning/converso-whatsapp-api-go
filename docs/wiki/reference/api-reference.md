# API reference

Quick reference of endpoints available in the Converso Whatsapp Api GO API.

## Authentication

All endpoints require authentication header:
```
apikey: SUA-CHAVE-API
```
## Base URL
```
http://localhost:4000
```
---

## Endpoints by Category

### Instances (16 endpoints)

**Management (requires GLOBAL_API_KEY):**
- `POST /instance/create` - Create new instance
- `GET /instance/all` - List all instances
- `GET /instance/info/:instanceId` - Instance details
- `DELETE /instance/delete/:instanceId` - Remove instance

**Operations (requires instance token):**
- `POST /instance/connect` - Start connection
- `GET /instance/status` - Connection status
- `GET /instance/qr` - Get QR Code
- `POST /instance/pair` - Pair with code
- `POST /instance/disconnect` - Disconnect
- `POST /instance/reconnect` - Reconnect
- `DELETE /instance/logout` - Log out

**Full documentation:** [Instances API](../api-guides/api-instances.md)

---

### Messaging (16 endpoints)

**Shipping:**
- `POST /send/text` - Text message
- `POST /send/media` - Media (image/video/audio/document)
- `POST /send/link` - Link with preview
- `POST /send/location` - Location
- `POST /send/contact` - Contact
- `POST /send/poll` - Poll
- `POST /send/sticker` - Sticker
- `POST /send/button` - Interactive buttons
- `POST /send/list` - List of options

**Operations:**
- `POST /message/react` - React to message
- `POST /message/markread` - Mark as read
- `POST /message/edit` - Edit message
- `POST /message/delete` - Delete message
- `POST /message/presence` - Presence status (typing/recording)
- `POST /message/downloadmedia` - Download media
- `POST /message/status` - Delivery/reading status

**Full documentation:** [Messages API](../api-guides/api-messages.md)

---

### Users (13 endpoints)

QUERY LENGTH LIMIT EXCEEDED. MAX ALLOWED QUERY: 500 CHARS

**Full documentation:** [User API](../api-guides/api-user.md)

---

### Groups (11 endpoints)

- `GET /group/list` - List groups
- `POST /group/create` - Create group
- `POST /group/info` - Group information
- `POST /group/participant` - Manage participants
- `POST /group/photo` - Update photo
- `POST /group/name` - Update name
- `POST /group/description` - Update description
- `POST /group/invitelink` - Generate invite link
- `POST /group/join` - Join via link
- `POST /group/leave` - Leave the group
- `GET /group/myall` - User groups

**Full documentation:** [Groups API](../api-guides/api-groups.md)

---

### Chats (7 endpoints)

- `POST /chat/pin` - Pin conversation
- `POST /chat/unpin` - Unpin conversation
- `POST /chat/archive` - Archive
- `POST /chat/unarchive` - Unarchive
- `POST /chat/mute` - Mute
- `POST /chat/unmute` - Reactivate notifications
- `POST /chat/history-sync` - Sync history

**Full documentation:** [Chats API](../api-guides/api-chats.md)

---

### Labels (6 endpoints)

- `POST /label/chat` - Add label to chat
- `POST /label/message` - Add label to message
- `POST /label/edit` - Edit label
- `GET /label/list` - List labels
- `POST /unlabel/chat` - Remove chat label
- `POST /unlabel/message` - Remove label from message

**Full documentation:** [Labels API](../api-guides/api-labels.md)

---

### Communities (3 endpoints)

- `POST /community/create` - Create community
- `POST /community/add` - Add group
- `POST /community/remove` - Remove group

**Full documentation:** [Community API](../api-guides/api-community.md)

---

### Newsletters (6 endpoints)

- `POST /newsletter/create` - Create newsletter/channel
- `GET /newsletter/list` - List newsletters
- `POST /newsletter/info` - Newsletter information
- `POST /newsletter/link` - Generate invitation link
- `POST /newsletter/subscribe` - Subscribe
- `POST /newsletter/messages` - List messages

**Full documentation:** [Newsletters API](../api-guides/api-newsletter.md)

---

### Calls (1 endpoint)

- `POST /call/reject` - Reject incoming call

**Full documentation:** [Call API](../api-guides/api-call.md)

---

## Additional Resources

### Interactive Documentation

- **Swagger UI**: http://localhost:4000/swagger/index.html (when server is running)
- Test endpoints directly in the browser
- View request/response payloads
- Complete documentation with examples

### API Guides

- [API Overview](../api-guides/api-overview.md)
- [Authentication](../core-concepts/authentication.md)
- [Events System](../advanced-features/events-system.md)

---

**Total available endpoints: 79**

**Documentation Converso Whatsapp Api GO v1.0**