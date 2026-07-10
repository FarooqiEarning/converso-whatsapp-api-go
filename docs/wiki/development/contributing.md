# How to Contribute

Guide to contributing to Converso Whatsapp Api GO.

##Index

- [How to Contribute](#how-to-contribute)
- [Code of Conduct](#code-of-conduct)
- [Reporting Bugs](#reporting-bugs)
- [Suggesting Features](#suggesting-features)
- [Pull Requests](#pull-requests)
- [Code Patterns](#code-patterns)
- [Review Process](#review-process)

---

## How to Contribute

Contributions are welcome! You can contribute:

- 🐛 Reporting bugs
- 💡 Suggesting new features
- 📝 Improving documentation
- 🔧 Fixing bugs
- ✨ Implementing features

---

## Code of Conduct

- Be respectful and professional
- Accept constructive feedback
- Focus on what is best for the community
- Show empathy with other members

---

## Reporting Bugs

### Before Reporting

1. Check if the bug has already been reported in [Issues](https://github.com/FarooqiEarning/converso-whatsapp-api-go/converso-whatsapp-api-go/issues)
2. Test on the latest version
3. Collect information: logs, Go version, operating system

### Bug Report Template
```markdown
**Descrição do Bug**
Descrição clara e concisa do bug.

**Como Reproduzir**
1. Faça X
2. Execute Y
3. Veja erro Z

**Comportamento Esperado**
O que deveria acontecer.

**Comportamento Atual**
O que está acontecendo.

**Screenshots/Logs**
Se aplicável, adicione screenshots ou logs.

**Ambiente**
- OS: [ex: Ubuntu 22.04]
- Go Version: [ex: 1.24.0]
- Converso Whatsapp Api GO Version: [ex: v1.0.0]
- PostgreSQL Version: [ex: 15.2]

**Informações Adicionais**
Qualquer outro contexto sobre o problema.
```
---

## Suggesting Features

### Feature Request Template
```markdown
**Descrição da Feature**
Descrição clara da feature proposta.

**Problema que Resolve**
Qual problema esta feature resolve?

**Solução Proposta**
Como você imagina que esta feature funcionaria?

**Alternativas Consideradas**
Outras abordagens que você considerou?

**Informações Adicionais**
Mockups, exemplos, referências, etc.
```
---

## Pull Requests

### Process

1. **Fork** the repository
2. **Clone** your fork: `git clone https://git.evochat.com/SEU-USUARIO/converso-whatsapp-api-go.git`
3. **Create branch**: `git checkout -b feature/my-feature`
4. **Develop** and **commit** your changes
5. **Push**: `git push origin feature/my-feature`
6. **Open PR** in the original repository

### PR Checklist

- [ ] Code follows project standards
- [ ] Code has been formatted (`make fmt`)
- [ ] Lint passed without errors (`make lint`)
- [ ] Documentation has been updated (if necessary)
- [ ] Swagger was updated (`make swagger`) if endpoints changed
- [ ] Commit messages are descriptive

### Commit Pattern

Use [Conventional Commits](https://www.conventionalcommits.org/):
```bash
# Feature
git commit -m "feat: adiciona suporte para envio de áudio"

# Bug fix
git commit -m "fix: corrige erro ao deletar instância"

# Documentation
git commit -m "docs: atualiza guia de instalação"

# Refactoring
git commit -m "refactor: simplifica lógica de conexão"

# Cry (maintenance)
git commit -m "chore: atualiza dependências"

# Performance
git commit -m "perf: otimiza query de listagem de mensagens"
```
### Detailed Commit Messages
```bash
git commit -m "feat: adiciona endpoint de busca de mensagens

- Implementa GET /message/search
- Adiciona filtros por data, remetente e texto
- Inclui paginação (limit/offset)
- Atualiza documentação Swagger

Closes #42"
```
---

## CodeStandards

### Go Formatting
```bash
# Always format before committing
make fmt

# Or manually
go fmt ./...
goimports -w .
```
### Linting
```bash
# Run line
make lint

# Automatically corrects when possible
golangci-lint run --fix
```
### Code Structure

Follow the **Handler → Service → Repository** pattern:
```go
// pkg/mymodule/handler.go
package mymodule

type MyHandler struct {
    service MyService
}

func (h *MyHandler) Create(c *gin.Context) {
    // Validate input
    // Call service
    // Return reply
}

// pkg/mymodule/service.go
type MyService interface {
    Create(dto CreateDTO) (*Model, error)
}

type myService struct {
    repo MyRepository
}

func (s *myService) Create(dto CreateDTO) (*Model, error) {
    // Business logic
    // Call repository
    return model, nil
}

// pkg/mymodule/repository.go
type MyRepository interface {
    Save(model *Model) error
}

type myRepository struct {
    db *gorm.DB
}

func (r *myRepository) Save(model *Model) error {
    return r.db.Create(model).Error
}
```
### Swagger Documentation

Always document public endpoints:
```go
// GetInstance returns one instance per ID.
// 
// @Summary Fetch instance
// @Description Returns details of a WhatsApp instance
// @Tags instance
// @Accept json
// @Produce json
// @Param instanceName path string true "Instance name"
// @Success 200 {object} Instance
// @Failure 404 {object} ErrorResponse
// @Security ApiKeyAuth
// @Router /instance/{instanceName} [get]
func (h *InstanceHandler) GetInstance(c *gin.Context) {
    // ...
}
```
---

## Review Process

### What Reviewers Evaluate

- ✅ **Functionality**: Does the code do what it should?
- ✅ **Quality**: Clean, readable and maintainable code?
- ✅ **Performance**: Are there performance issues?
- ✅ **Security**: Are there vulnerabilities?
- ✅ **Tests**: Is there adequate coverage? (when tests exist)
- ✅ **Documentation**: Is it updated?

### Expected Timeline

- **First review**: 1-3 business days
- **Subsequent revisions**: 1-2 business days
- **Merge**: After approval of 1+ maintainer

### Responding to Feedback

- Be receptive to suggestions
- Ask questions if you don't understand
- Update code as per feedback
- Force push (`git push -f`) is OK during review

### After Merge

- Delete your branch: `git branch -d feature/minha-feature`
- Update your fork: `git pull upstream main`

---

## Useful Resources

- **Issues**: https://github.com/FarooqiEarning/converso-whatsapp-api-go/converso-whatsapp-api-go/issues
- **Pull Requests**: https://github.com/FarooqiEarning/converso-whatsapp-api-go/converso-whatsapp-api-go/merge_requests
- **Documentation**: https://github.com/FarooqiEarning/converso-whatsapp-api-go/converso-whatsapp-api-go/-/wikis
- **Go Style Guide**: https://google.github.io/styleguide/go/
- **Effective Go**: https://go.dev/doc/effective_go

---

**Thank you for contributing!** 🎉

**Maintained by**: EvoAI Services Team