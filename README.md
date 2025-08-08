# URL Shortener 🔗

A modern, full-stack URL shortener with analytics built using Go and TypeScript. Create, manage, and track short links with a beautiful, responsive interface.

![Go](https://img.shields.io/badge/Go-1.22-00ADD8?style=flat&logo=go)
![TypeScript](https://img.shields.io/badge/TypeScript-5.0-3178C6?style=flat&logo=typescript)
![React](https://img.shields.io/badge/React-18-61DAFB?style=flat&logo=react)
![Tailwind CSS](https://img.shields.io/badge/Tailwind-CSS-06B6D4?style=flat&logo=tailwindcss)

## ✨ Features

### Core Functionality
- 🔗 **URL Shortening** - Create short links with auto-generated or custom aliases
- 📊 **Analytics** - Track clicks, referrers, and detailed statistics
- ⏰ **Expiration** - Set optional expiration dates for links
- 🔍 **Search & Filter** - Find links quickly with real-time search
- ✏️ **CRUD Operations** - Create, edit, delete, and manage your links

### User Experience
- 🎨 **Dark/Light Mode** - Beautiful themes with system preference detection
- 📱 **Responsive Design** - Works perfectly on desktop, tablet, and mobile
- 📋 **Copy to Clipboard** - One-click copying of short URLs
- 🔢 **QR Code Generation** - Generate QR codes for easy sharing
- 🔔 **Toast Notifications** - Real-time feedback for all actions
- ⚡ **Fast & Smooth** - Optimized performance with React Query

### Technical Features
- 🛡️ **Rate Limiting** - Token bucket algorithm to prevent abuse
- 🔒 **Privacy-First** - IP addresses are hashed for security
- 📈 **Detailed Analytics** - Hourly click patterns and referrer tracking
- 🌐 **CORS Support** - Configurable origins for production deployment
- ⚙️ **Environment Config** - Easy configuration via environment variables

## 🚀 Tech Stack

### Backend
- **Go 1.22** - High-performance backend
- **Gin** - Fast HTTP web framework
- **GORM** - Object-relational mapping with SQLite
- **Go Validator** - Request validation
- **Token Bucket** - Rate limiting middleware

### Frontend
- **React 18** - Modern React with hooks
- **TypeScript** - Type-safe development
- **Vite** - Lightning-fast build tool
- **Tailwind CSS** - Utility-first styling
- **React Query** - Server state management
- **Inter Font** - Beautiful typography

## 📁 Project Structure

```
project/
├── backend/
│   ├── cmd/api/main.go          # Application entry point
│   ├── internal/
│   │   ├── handlers.go          # HTTP handlers
│   │   ├── middleware.go        # Rate limiting middleware
│   │   └── models.go           # Database models
│   ├── go.mod                  # Go dependencies
│   └── data.db                 # SQLite database (created on first run)
├── frontend/
│   ├── src/
│   │   ├── App.tsx            # Main React component
│   │   ├── api.ts             # API client functions
│   │   ├── main.tsx           # React entry point
│   │   └── components/Logo.tsx # Logo component
│   ├── public/                # Static assets
│   └── package.json           # Node dependencies
└── README.md                  # This file
```

## 🏃‍♂️ Quick Start

### Prerequisites
- Go 1.22 or higher
- Node.js 18 or higher
- npm or yarn

### Development Setup

1. **Clone the repository**
   ```bash
   git clone <your-repo-url>
   cd project
   ```

2. **Start the backend**
   ```bash
   cd backend
   go mod download
   go run ./cmd/api
   ```
   Backend runs on http://localhost:8080

3. **Start the frontend** (in a new terminal)
   ```bash
   cd frontend
   npm install
   npm run dev
   ```
   Frontend runs on http://localhost:5173

4. **Open your browser**
   Visit http://localhost:5173 to use the application

### Production Build

**Backend:**
```bash
cd backend
go build -o app ./cmd/api
./app
```

**Frontend:**
```bash
cd frontend
npm run build
# Serve the dist/ folder with your preferred static server
```

## 🌍 API Reference

### Base URL
- Development: `http://localhost:8080/api`
- Production: Configure via `SHORT_BASE_URL` environment variable

### Endpoints

| Method | Endpoint | Description |
|--------|----------|-------------|
| `POST` | `/api/shorten` | Create a new short link |
| `GET` | `/api/links` | List all links (with optional search) |
| `GET` | `/api/links/:code` | Get link details |
| `PATCH` | `/api/links/:code` | Update a link |
| `DELETE` | `/api/links/:code` | Delete a link |
| `GET` | `/api/links/:code/stats` | Get link analytics |
| `GET` | `/api/links/:code/clicks` | Get recent clicks |
| `GET` | `/:code` | Redirect to target URL |

### Example Requests

**Create a short link:**
```bash
curl -X POST http://localhost:8080/api/shorten \
  -H "Content-Type: application/json" \
  -d '{
    "target": "https://example.com",
    "code": "example",
    "expires_at": "2024-12-31T23:59:59Z"
  }'
```

**Get analytics:**
```bash
curl http://localhost:8080/api/links/example/stats
```

## ⚙️ Configuration

### Environment Variables

| Variable | Description | Default |
|----------|-------------|---------|
| `PORT` | Server port | `8080` |
| `SHORT_BASE_URL` | Base URL for short links | `http://localhost:8080` |
| `FRONTEND_ORIGINS` | Allowed CORS origins | `http://localhost:5173` |

### Example Configuration

```bash
# Development
export PORT=8080
export SHORT_BASE_URL=http://localhost:8080
export FRONTEND_ORIGINS=http://localhost:5173

# Production
export PORT=8080
export SHORT_BASE_URL=https://short.yourdomain.com
export FRONTEND_ORIGINS=https://yourdomain.com,https://www.yourdomain.com
```

## 🚀 Deployment

### Vercel (Frontend Only)

1. **Deploy backend** to Render, Fly.io, or any cloud provider
2. **Create `vercel.json`** in the project root:
   ```json
   {
     "rewrites": [
       { "source": "/api/:path*", "destination": "https://your-api-domain.com/api/:path*" }
     ]
   }
   ```
3. **Deploy to Vercel** with project root set to `frontend/`

### Docker (Full Stack)

```dockerfile
# Example Dockerfile for backend
FROM golang:1.22-alpine AS builder
WORKDIR /app
COPY backend/ .
RUN go build -o app ./cmd/api

FROM alpine:latest
RUN apk --no-cache add ca-certificates
WORKDIR /root/
COPY --from=builder /app/app .
CMD ["./app"]
```

## 📊 Features in Detail

### Analytics Dashboard
- **Click Tracking** - Every redirect is logged with timestamp and referrer
- **Hourly Patterns** - See when your links are most popular
- **Referrer Analysis** - Understand where your traffic comes from
- **Privacy-First** - IP addresses are hashed for anonymity

### Link Management
- **Bulk Operations** - Search and filter through large link collections
- **Custom Aliases** - Create memorable short codes
- **Expiration Control** - Set automatic link expiry
- **Real-time Updates** - Changes reflect immediately in the UI

### Security & Performance
- **Rate Limiting** - 10 requests per minute per IP
- **Input Validation** - All requests are validated and sanitized
- **Optimistic Updates** - UI updates instantly for better UX
- **Efficient Queries** - Optimized database operations

## 🤝 Contributing

1. Fork the repository
2. Create a feature branch (`git checkout -b feature/amazing-feature`)
3. Commit your changes (`git commit -m 'Add amazing feature'`)
4. Push to the branch (`git push origin feature/amazing-feature`)
5. Open a Pull Request

## 📝 License

This project is licensed under the MIT License - see the LICENSE file for details.

## 🙏 Acknowledgments

- Built with ❤️ using modern web technologies
- Icons and design inspiration from various open-source projects
- QR code generation powered by qr-server.com API

---

**Happy link shortening!** 🎉

