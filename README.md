# Every IPv4 Address

A dumb site that lists all 4,294,967,296 IPv4 addresses.

Inspired by [everyuuid.com](https://everyuuid.com/).

## Local Development

```bash
go run .
```

Visit http://localhost:8080

### With Redis (optional)

```bash
export REDIS_URL="redis://localhost:6379"
go run .
```

## Deploy to Fly.io

1. Install [flyctl](https://fly.io/docs/hands-on/install-flyctl/)

2. Create the app:
```bash
fly launch --no-deploy
```

3. Create a Redis instance:
```bash
fly redis create
```

4. Attach Redis to your app (this sets REDIS_URL automatically):
```bash
fly redis attach <redis-name>
```

5. Deploy:
```bash
fly deploy
```

## Architecture

- `/` - Index page with 256 first-octet links
- `/{octet}` - Page showing all groups for that first octet (e.g., `/192`)
- `/{octet}/{second}.{third}.{fourth}` - Deep link to specific IP (e.g., `/192/168.1.1`)
- `/api/ips` - API endpoint that generates IPs (cached in Redis)
