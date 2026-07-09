# 🚀 Quick Command Guide

Most commonly used commands in the daily development of Converso Whatsapp Api GO.

## 📋 Essential Commands

### Development

```bash
# See all available commands
make help

# Run in development mode
make dev

# Run with hot reload (automatically reloads on save)
make watch
```

### Build and Installation

```bash
# Compile the application
make build

# Compile for all platforms (Linux, Windows, macOS)
make build-all

# Install in GOPATH
make install
```

### Testing

```bash
# Run all tests
make test

# Run tests with coverage report
make test-coverage

# Run tests with race condition checking
make test-race

# Run benchmarks
make bench
```

### Code Quality

```bash
# Format code
make fmt

# Run linter
make lint

# Run go vet
make vet

# Run all checks (fmt + vet + lint + test)
make check
```

### Docker

```bash
# Build Docker image
make docker-build

# Run Docker container
make docker-run

# Start all services with docker-compose
make docker-compose-up

# Stop all services
make docker-compose-down

# View docker-compose logs
make docker-compose-logs
```

### Database

```bash
# Run migrations
make migrate-up

# Revert migrations
make migrate-down
```

### Documentation

```bash
# Generate Swagger documentation
make swagger

# Open local documentation
make docs
```

### Dependencies

```bash
# Install dependencies
make deps

# Update dependencies
make deps-update

# Clean unused dependencies
make deps-clean
```

### Cleaning

```bash
# Remove build files
make clean

# Full clean (including Go cache)
make clean-all
```

## 🎯 Common Workflows

### Initial Setup

```bash
# 1. Clone the repository
git clone https://github.com/FarooqiEarning/converso-whatsapp-api-go.git
cd converso-whatsapp-api-go

# 2. Complete environment setup
make setup

# 3. Configure the .env file
cp .env.example .env
# Edit .env with your settings

# 4. Run in development mode
make dev
```

### Daily Development

```bash
# Run with hot reload
make watch

# In another terminal, run tests in watch mode
# (requires: go install github.com/cespare/reflex@latest)
reflex -r '\.go$' -s -- make test
```

### Before Committing

```bash
# Run all checks
make check

# If everything passes, commit and push
git add .
git commit -m "feat: your feature"
git push
```

### Preparing for Deploy

```bash
# 1. Run all tests
make test

# 2. Build Docker image
make docker-build

# 3. Test locally
make docker-run

# 4. If everything is OK, tag and push
docker tag converso-whatsapp-api-go:latest your-registry/converso-whatsapp-api-go:v1.0.0
docker push your-registry/converso-whatsapp-api-go:v1.0.0
```

### Debug and Profiling

```bash
# Check application status
make status

# View real-time logs
make logs

# CPU Profile (application must be running)
make profile-cpu

# Memory Profile (application must be running)
make profile-mem

# View version information
make version
```

## 🔧 Optional Tools

Install these tools to enable additional features:

```bash
# Hot reload
go install github.com/cosmtrek/air@latest

# Linter
go install github.com/golangci/golangci-lint/cmd/golangci-lint@latest

# Swagger generator
go install github.com/swaggo/swag/cmd/swag@latest

# Watch mode for testing
go install github.com/cespare/reflex@latest
```

## 💡 Tips

1. **Use `make help`** whenever you forget a command
2. **Use `make watch`** during development for automatic hot reload
3. **Use `make check`** before committing
4. **Use `make setup`** on a new machine to configure everything at once
5. **Configure your IDE** to run `make fmt` when saving files

## 📚 Complete Documentation

For complete API documentation and detailed guides:

- **[Official Documentation](./docs/wiki/README.md)** - Guides, tutorials, and reference
- **[Swagger API](http://localhost:4000/swagger/index.html)** - Interactive documentation (when server is running)

## ❓ Common Issues

### "make: command not found"
- **macOS**: `xcode-select --install`
- **Ubuntu/Debian**: `sudo apt-get install build-essential`
- **Windows**: Use WSL or install Make for Windows

### "air: command not found" when using `make watch`
```bash
go install github.com/cosmtrek/air@latest
```

### "golangci-lint: command not found" when using `make lint`
```bash
go install github.com/golangci/golangci-lint/cmd/golangci-lint@latest
```

### Port 4000 already in use
```bash
# Change the port in .env
SERVER_PORT=8080
```

---

**Final Tip**: Run `make help` to see the complete and updated list of commands!
