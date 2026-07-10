# Debugging and Troubleshooting

Guide to resolve common problems in Converso Whatsapp Api GO.

## Index

- [Logs and Debug Mode](#logs-e-debug-mode)
- [Common Problems](#common-problems)
- [Debugging with IDE](#debugging-with-ide)
- [Performance Profiling](#performance-profiling)
- [Database Analysis](#database-analysis)
- [Network Debugging](#network-debugging)
- [Useful Tools](#useful-tools)

---

## Logs and Debug Mode

### Enable Debug Mode
```env
# .env
WADEBUG=DEBUG
LOGTYPE=console  # ou 'file'
```
### View Logs
```bash
# Console logs
make dev

# Logs on file
tail -f logs/converso-whatsapp-api-go.log

# Docker
docker-compose logs -f converso-whatsapp-api-go

# Filter error logs
docker-compose logs converso-whatsapp-api-go | grep ERROR
```
### Log Levels

- **DEBUG**: Execution details (development)
- **INFO**: General information (production)
- **WARN**: Warnings (production)
- **ERROR**: Errors (always)

---

## Common Problems

### 1. Error: "port 4000 already in use"

**Cause**: Another application using port 4000.

**Solution**:
```bash
# Check process using port
lsof -i :4000

# Or
netstat -tuln | grep 4000

# Kill process
kill -9 <PID>

# Or change port in .env
SERVER_PORT=4001
```
### 2. Error: "connection refused" (PostgreSQL)

**Cause**: PostgreSQL is not running or inaccessible.

**Solution**:
```bash
# Check if PostgreSQL is running
sudo systemctl status postgresql

# Or via Docker
docker ps | grep postgres

# Start PostgreSQL
sudo systemctl start postgresql

# Or via Docker
docker start postgres

# Test connection
psql -h localhost -U postgres -d evogo_auth
```
### 3. Error: "database does not exist"

**Cause**: Databases `evogo_auth` or `evogo_users` not created.

**Solution**:
```bash
# Create databases
sudo -u postgres psql << EOF
CREATE DATABASE evogo_auth;
CREATE DATABASE evogo_users;
EOF

# Or via Docker
docker exec -i postgres psql -U postgres << EOF
CREATE DATABASE evogo_auth;
CREATE DATABASE evogo_users;
EOF
```
### 4. Error: "invalid API key"

**Cause**: Incorrect or not configured API key.

**Solution**:
```bash
# Check .env
cat .env | grep GLOBAL_API_KEY

# Test with correct API key
curl -H "apikey: SUA-CHAVE" http://localhost:4000/server/ok
```
### 5. QR Code Does Not Appear

**Cause**: Instance already connected or creation error.

**Solution**:
```bash
# Check logs
docker-compose logs -f converso-whatsapp-api-go | grep QR

# Delete and recreate instance
curl -X DELETE http://localhost:4000/instance/delete/NOME \
  -H "apikey: SUA-CHAVE"

curl -X POST http://localhost:4000/instance/create \
  -H "Content-Type: application/json" \
  -H "apikey: SUA-CHAVE" \
  -d '{"instanceName": "NOME"}'
```
### 6. Webhook does not work

**Cause**: Invalid URL or unavailable endpoint.

**Solution**:
```bash
# Test webhook manually
curl -X POST https://seu-webhook.com/endpoint \
  -H "Content-Type: application/json" \
  -d '{"test": true}'

# Check logs
docker-compose logs converso-whatsapp-api-go | grep webhook

# Check configuration
curl http://localhost:4000/instance/connectionState/NOME \
  -H "apikey: SUA-CHAVE"
```
### 7. Message not sent

**Cause**: Instance disconnected, invalid number, or network error.

**Solution**:
```bash
# Check connection
curl http://localhost:4000/instance/connectionState/NOME \
  -H "apikey: SUA-CHAVE"

# Check logs
docker-compose logs -f converso-whatsapp-api-go

# Check number format
# Correct: 5511999999999 (ID + DDD + number)
# Wrong: 11999999999, +55 11 99999-9999
```
---

## Debugging with IDE

### VSCode

1. Open `Run and Debug` (Ctrl+Shift+D)
2. Select "Launch Converso Whatsapp Api GO"
3. Add breakpoints (F9)
4. Start debug (F5)

**launch.json**:
```json
{
  "version": "0.2.0",
  "configurations": [
    {
      "name": "Debug Converso Whatsapp Api GO",
      "type": "go",
      "request": "launch",
      "mode": "debug",
      "program": "${workspaceFolder}/cmd/converso-whatsapp-api-go",
      "args": ["-dev"],
      "showLog": true
    }
  ]
}
```
###GoLand

1. **Run → Debug 'Converso Whatsapp Api GO'**
2. Add breakpoints (Ctrl+F8)
3. Debug with F5

---

## Performance Profiling

### CPU Profiling
```bash
# Run with pprof
go run cmd/converso-whatsapp-api-go/main.go -dev &
PID=$!

# Generate CPU profile (30 seconds)
curl http://localhost:4000/debug/pprof/profile?seconds=30 > cpu.prof

# To analyze
go tool pprof cpu.prof

# Commands in pprof:
# top10 - Top 10 functions
# list <func> - Function code
# web - Graphical visualization (requires graphviz)
```
### Memory Profiling
```bash
# Heap snapshot
curl http://localhost:4000/debug/pprof/heap > heap.prof

# To analyze
go tool pprof heap.prof

# View in browser
go tool pprof -http=:8081 heap.prof
```
### Goroutine Leaks
```bash
# View active goroutines
curl http://localhost:4000/debug/pprof/goroutine?debug=1

# Goroutine profile
curl http://localhost:4000/debug/pprof/goroutine > goroutine.prof
go tool pprof goroutine.prof
```
---

## Database Analysis

### Slow Queries
```sql
-- Habilitar log de queries lentas (PostgreSQL)
ALTER DATABASE evogo_users SET log_min_duration_statement = 1000;

-- Ver queries lentas
SELECT query, calls, total_time, mean_time
FROM pg_stat_statements
ORDER BY mean_time DESC
LIMIT 10;
```
### View Active Connections
```sql
-- PostgreSQL
SELECT count(*) FROM pg_stat_activity;

SELECT datname, usename, state, query
FROM pg_stat_activity
WHERE datname IN ('evogo_auth', 'evogo_users');
```
### Missing Indexes
```sql
-- Verificar scans sequenciais (ruim)
SELECT schemaname, tablename, seq_scan, seq_tup_read
FROM pg_stat_user_tables
WHERE seq_scan > 0
ORDER BY seq_tup_read DESC
LIMIT 10;
```
---

## Network Debugging

### Test Connectivity
```bash
# Test if the door is open
nc -zv localhost 4000

# Test endpoint
curl -v http://localhost:4000/server/ok

# With proxy
curl -x http://proxy:8080 http://localhost:4000/server/ok
```
### Capture HTTP Traffic
```bash
# tcpdump
sudo tcpdump -i any -A 'port 4000'

# Wireshark
# Filter: tcp.port == 4000
```
---

## Useful Tools

### 1. delve (Go Debugger)
```bash
# Install
go install github.com/go-delve/delve/cmd/dlv@latest

# Debug
dlv debug cmd/converso-whatsapp-api-go/main.go -- -dev

# Commands:
# break main.main - Breakpoint
# continue - Continue
# next - Next line
# print var - Print variable
```
### 2. Postman/Insomnia

Import Swagger collection:
- URL: http://localhost:4000/swagger/doc.json

### 3. pgAdmin/DBeaver

Connect to PostgreSQL:
- Host: localhost
- Port: 5432
- Database: evogo_users
- Username: postgres

### 4. Docker Stats
```bash
# View resource usage
docker stats converso-whatsapp-api-go

# Inspect container
docker inspect converso-whatsapp-api-go
```
---

## Troubleshooting Checklist

When something doesn't work:

1. ✅ Check logs: `docker-compose logs -f`
2. ✅ Check .env: correct variables?
3. ✅ Check PostgreSQL: is it running?
4. ✅ Check port: 4000 free?
5. ✅ Check API key: is it correct?
6. ✅ Test health check: `/server/ok`
7. ✅ Check Swagger: updated documentation?
8. ✅ Check Go version: 1.24+?

---

## Additional Resources

- **Go Debugging**: https://go.dev/doc/gdb
- **GORM Debugging**: https://gorm.io/docs/logger.html
- **Gin Debugging**: https://gin-gonic.com/docs/examples/

---

**Maintained by**: EvoAI Services Team