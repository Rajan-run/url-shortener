# URL Shortener

A simple URL shortener I built while learning Go and backend development. Turns long URLs into short ones, tracks clicks, and handles a decent amount of traffic.

## What it does

- Shortens URLs (obviously!)
- Redirects users when they click the short links
- Shows basic stats like click count
- Doesn't break when lots of people use it at once
- Works with web browsers (CORS enabled)

## Built with

- **Go** - First time using it for a real project
- **Gin** - Makes HTTP stuff way easier than net/http
- **PostgreSQL** - Because I wanted to learn a "real" database
- **Redis** - For caching and rate limiting
- **GORM** - ORM that actually makes sense

## How to use it

The API is pretty straightforward:

**Shorten a URL:**
```bash
curl -X POST http://localhost:8080/api/v1/shorten \
  -H "Content-Type: application/json" \
  -d '{"url": "https://www.example.com"}'
```

**Visit a short URL:**
Just go to `http://localhost:8080/abc123` in your browser

**Check stats:**
```bash
curl http://localhost:8080/api/v1/stats/abc123
```

## Running it locally

You'll need PostgreSQL and Redis running. I use the default settings:

1. **Get the code:**
```bash
git clone <repo-url>
cd url-shortener
go mod tidy
```

2. **Set up PostgreSQL:**
```sql
CREATE DATABASE urlshortener;
-- Update the password in config/config.go
```

3. **Start Redis:**
```bash
redis-server
```

4. **Run it:**
```bash
go run main.go
```

It'll start on port 8080. Check `http://localhost:8080/health` to see if it's working.

## Project structure

Nothing fancy, just organized it the way that made sense to me:

```
├── main.go              # Starts everything up
├── config/              # Database connections
├── handlers/            # The actual business logic
├── middleware/          # CORS, rate limiting, etc.
├── models/              # Database models
├── routes/              # URL routing
└── utils/               # Helper functions
```

## Rate limiting

I added some basic rate limiting so people can't spam it:
- Creating URLs: 10 per minute
- Clicking links: 100 per minute  
- Getting stats: 30 per minute

These seemed reasonable for a demo project.

## What I learned

- Go is actually pretty nice once you get used to it
- GORM makes database stuff much easier
- Redis is blazing fast for simple key-value operations
- Middleware is a clean way to handle cross-cutting concerns
- Proper error handling matters more than I thought

## Things I'd improve

- Add proper logging (just using basic prints now)
- Better error messages
- Maybe add user accounts
- Custom short codes instead of random ones
- Analytics beyond just click count
- Docker setup for easier deployment

## Running in production

Haven't deployed this anywhere yet, but you'd probably want:
- Environment variables for config
- Proper logging setup
- Maybe a reverse proxy
- SSL certificates
- Monitoring

## Notes

This was mainly a learning project to understand Go and backend concepts. The code probably isn't perfect, but it works and I learned a ton building it.

