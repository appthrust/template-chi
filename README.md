# Chi API Template

Minimal AppThrust template for Chi API.

## Local development

```bash
go run .
```

## Docker

```bash
docker build -t chi-api .
docker run --rm -p 8080:8080 chi-api
```

Health check:

```bash
curl http://localhost:8080/healthz
```
