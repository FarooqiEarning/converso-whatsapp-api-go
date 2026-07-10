# Communities API

Documentation of endpoints for managing WhatsApp Communities.

## 📋 Index

- [Create Community](#create-community)
- [Add Groups](#add-groups)
- [Remove Groups](#remove-groups)

---

## What are Communities?

**Communities** are a WhatsApp feature that allows you to group multiple related groups under a single structure. It's like a "group of groups".

**Features**:
- A community can contain **up to 50 groups**
- Each community has an **ad channel** (parent group)
- Community members see all linked groups
- Facilitates the organization of organizations, schools, condominiums, etc.

---

## Create Community

Create a new WhatsApp community.

**Endpoint**: `POST /community/create`

**Headers**:
```
Content-Type: application/json
apikey: SUA-CHAVE-API
```
**Body**:
```json
{
  "communityName": "Escola ABC"
}
```
**Parameters**:

| Field | Type | Mandatory | Description |
|-------|------|-------------|-----------|
| `communityName` | string | ✅ Yes | Community name |

**Successful Response (200)**:
```json
{
  "message": "success",
  "data": {
    "JID": "120363XXXXXXXXXX@g.us",
    "OwnerJID": "5511999999999@s.whatsapp.net",
    "GroupName": {
      "Name": "Escola ABC",
      "NameSetAt": "2025-11-11T10:30:00Z",
      "NameSetBy": "5511999999999@s.whatsapp.net"
    },
    "GroupCreated": "2025-11-11T10:30:00Z",
    "GroupParent": {
      "IsParent": true
    }
  }
}
```
**Response Fields**:
- `JID`: unique community ID (group format @g.us)
- `OwnerJID`: Community creator
- `GroupName`: Name and metadata
- `GroupParent.IsParent`: true (indicates that it is a community)

**cURL example**:
```bash
curl -X POST http://localhost:4000/community/create \
  -H "Content-Type: application/json" \
  -H "apikey: SUA-CHAVE-API" \
  -d '{
    "communityName": "Condomínio Residencial"
  }'
```
---

## Add Groups

Adds (links) existing groups to a community.

**Endpoint**: `POST /community/add`

**Body**:
```json
{
  "communityJid": "120363XXXXXXXXXX@g.us",
  "groupJid": [
    "120363YYYYYYYYYY@g.us",
    "120363ZZZZZZZZZZ@g.us"
  ]
}
```
**Parameters**:

| Field | Type | Mandatory | Description |
|-------|------|-------------|-----------|
| `communityJid` | string | ✅ Yes | Community JID |
| `groupJid` | array | ✅ Yes | Array of group JIDs to add |

**Note**: The groups must **already exist** and you must be **admin** of both (community and groups).

**Successful Response (200)**:
```json
{
  "message": "success",
  "data": {
    "success": [
      "120363YYYYYYYYYY@g.us",
      "120363ZZZZZZZZZZ@g.us"
    ],
    "failed": []
  }
}
```
**Response Fields**:
- `success`: Array of groups added successfully
- `failed`: Array of groups that failed (does not exist, without permission, etc)

**cURL example**:
```bash
curl -X POST http://localhost:4000/community/add \
  -H "Content-Type: application/json" \
  -H "apikey: SUA-CHAVE-API" \
  -d '{
    "communityJid": "120363XXXXXXXXXX@g.us",
    "groupJid": [
      "120363YYYYYYYYYY@g.us"
    ]
  }'
```
---

## Remove Groups

Removes (unlinks) groups from a community.

**Endpoint**: `POST /community/remove`

**Body**:
```json
{
  "communityJid": "120363XXXXXXXXXX@g.us",
  "groupJid": [
    "120363YYYYYYYYYY@g.us"
  ]
}
```
**Parameters**:

| Field | Type | Mandatory | Description |
|-------|------|-------------|-----------|
| `communityJid` | string | ✅ Yes | Community JID |
| `groupJid` | array | ✅ Yes | Array of group JIDs to remove |

**Note**: Removing a group from the community **does not delete the group**, just unlinks it.

**Successful Response (200)**:
```json
{
  "message": "success",
  "data": {
    "success": [
      "120363YYYYYYYYYY@g.us"
    ],
    "failed": []
  }
}
```
**cURL example**:
```bash
curl -X POST http://localhost:4000/community/remove \
  -H "Content-Type: application/json" \
  -H "apikey: SUA-CHAVE-API" \
  -d '{
    "communityJid": "120363XXXXXXXXXX@g.us",
    "groupJid": [
      "120363YYYYYYYYYY@g.us"
    ]
  }'
```
---

## Complete Management Flow

### 1. Create Community and Organize Groups

**Full flow**:

1. **Create the community** using `POST /community/create`
2. **Create the groups** that will be part of the community using `POST /group/create`
3. **Add the groups to the community** using `POST /community/add` with the JIDs obtained in the previous steps

Example:
- First, create a "Municipal School" community and save the returned `JID`
- Then, create two groups "1st Year A" and "2nd Year B" and save the JIDs
- Finally, add the groups to the community using JIDs

### 2. Reorganize Community

To reorganize a community (remove old groups and add new ones):

1. Use `POST /community/remove` to remove groups that are no longer part of
2. Use `POST /community/add` to add new groups

Example: If you need to replace the group "120363OLD1@g.us" with two new groups, first remove the old one and then add the new ones using the respective endpoints.

---

## Use Cases

### 1. School / University
```
Comunidade: "Universidade XYZ"
├── Grupo: Administração
├── Grupo: Engenharia - 1º Ano
├── Grupo: Engenharia - 2º Ano
├── Grupo: Medicina - 1º Ano
└── Grupo: Eventos
```
### 2. Condominium
```
Comunidade: "Condomínio Residencial"
├── Grupo: Síndico e Zeladores
├── Grupo: Bloco A
├── Grupo: Bloco B
├── Grupo: Churrasqueira (Reservas)
└── Grupo: Comunicados Gerais
```
### 3. Company
```
Comunidade: "Empresa LTDA"
├── Grupo: Diretoria
├── Grupo: TI
├── Grupo: Vendas
├── Grupo: Marketing
└── Grupo: RH
```
### 4. Church / Religious Institution
```
Comunidade: "Igreja Central"
├── Grupo: Liderança
├── Grupo: Jovens
├── Grupo: Mulheres
├── Grupo: Eventos
└── Grupo: Voluntários
```
---

## Permissions and Limitations

### Required Permissions

To manage communities, you need to be:
1. **Community Creator** (to add/remove groups)
2. **Admin** of the groups you want to link

### WhatsApp Limitations

| Limitation | Value |
|-----------|-------|
| Maximum groups per community | 50 |
| Maximum participants per group | 1024 |
| Maximum admins per group | Unlimited |

### Behavior

- **Unlink group**: Does not delete the group, just removes it from the community
- **Delete community**: Does not delete linked groups
- **Leave community**: You leave all linked groups

---

## Common Error Codes

| Code | Error | Solution |
|--------|------|---------|
| 400 | `community name is required` | Provide the community name |
| 400 | `community jid is required` | Provide the community JID |
| 400 | `group jid is required` | Provide array of group JIDs |
| 500 | `instance not found` | Instance not connected |
| 500 | `error parse community jid` | Invalid JID |
| 500 | `error link group` | Without permission or group does not exist |

---

## Good Practices

### 1. Plan the Structure

Before creating, define the organization:
```
Comunidade (Tema geral)
├── Grupo 1 (Categoria específica)
├── Grupo 2 (Categoria específica)
└── Grupo 3 (Categoria específica)
```
### 2. Clear Naming

Use descriptive names:
- ✅ "ABC School - 1st Year A"
- ✅ "XYZ Condominium - Block A"
- ❌ "Group 1"
- ❌ "ABC"

### 3. Ad Channel

The community itself serves as an advertising channel for all groups. Use it to:
- General announcements
- Important events
- Information that affects everyone

### 4. Organize by Hierarchy
```
Comunidade (Nível mais alto)
└── Grupos (Nível específico)
    └── Participantes (Nível individual)
```
### 5. Group Limit

Do not exceed 50 groups per community. If you need more:
- Create multiple communities
- Reorganize groups by themes
- Archive inactive groups

---

## Differences: Community vs Group

| Appearance | Community | Group |
|---------|-----------|-------|
| Function | Group related groups | Direct conversation |
| Member limit | 50 groups × 1024 = 51,200 | 1024 |
| Structure | Hierarchical (parents) | Flat (participants) |
| Messages | Ad channel | Full conversation |
| Admin | Community admin | Group admin |

---

## Next Steps

- [Groups API](./api-groups.md) - Create and manage groups
- [Messages API](./api-messages.md) - Send announcements
- [User API](./api-user.md) - Manage contacts
- [API Overview](./api-overview.md)

---

**Documentation generated for Converso Whatsapp Api GO v1.0**