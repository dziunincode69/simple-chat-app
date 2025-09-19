# ChatApp - Real-time Chat Application

A modern, responsive real-time chat application built with Go (Gin), MongoDB, JWT authentication, and React + TypeScript + Tailwind CSS.

## Features

- **Real-time Messaging**: WebSocket-powered instant messaging
- **User Authentication**: JWT-based authentication with secure password hashing
- **Responsive Design**: Mobile-first responsive UI with smooth animations
- **Modern Tech Stack**: Go, React, TypeScript, Tailwind CSS, MongoDB
- **Beautiful UI**: Modern design with anime.js animations and smooth transitions
- **Type Safety**: Full TypeScript support for both frontend and backend

## Tech Stack

### Backend
- **Language**: Go 1.21+
- **Framework**: Gin
- **Database**: MongoDB with official driver
- **Authentication**: JWT (HS256)
- **Real-time**: Gorilla WebSocket
- **Security**: bcrypt for password hashing, CORS middleware

### Frontend
- **Framework**: React 18 + TypeScript
- **Build Tool**: Vite
- **Styling**: Tailwind CSS
- **State Management**: Zustand
- **Animations**: anime.js
- **Routing**: React Router

## Prerequisites

- Go 1.21 or higher
- Node.js 18 or higher
- MongoDB 4.4 or higher
- Git

## Installation

### 1. Clone the repository
```bash
git clone <repository-url>
cd chatapp
```

### 2. Backend Setup

```bash
# Install Go dependencies
go mod download

# Create .env file from example
cp .env.example .env

# Configure your environment variables in .env
# MONGO_URI=mongodb://localhost:27017
# JWT_SECRET=your-super-secret-jwt-key
```

### 3. Frontend Setup

```bash
cd frontend
npm install

# Create .env file from example
cp .env.example .env

# Configure your environment variables in .env
# VITE_API_BASE=http://localhost:8080/api
# VITE_WS_URL=ws://localhost:8080/ws
```

## Running the Application

### Start Backend Server
```bash
# From the root directory
go run main.go
```

The backend server will start on `http://localhost:8080`

### Start Frontend Development Server
```bash
cd frontend
npm run dev
```

The frontend will be available at `http://localhost:5173`

## API Endpoints

### Authentication
- `POST /api/auth/register` - Register new user
- `POST /api/auth/login` - Login user
- `GET /api/me` - Get current user (protected)

### Chat
- `GET /api/messages` - Get message history (protected)

### WebSocket
- `GET /ws` - WebSocket endpoint for real-time messaging

## WebSocket Protocol

### Client to Server Messages
```json
{
  "type": "JOIN",
  "payload": { "room": "public" },
  "timestamp": 1234567890
}

{
  "type": "MESSAGE",
  "payload": { "content": "Hello!", "room": "public" },
  "room": "public",
  "timestamp": 1234567890
}

{
  "type": "TYPING",
  "payload": { "room": "public", "isTyping": true },
  "room": "public",
  "timestamp": 1234567890
}
```

### Server to Client Messages
```json
{
  "type": "MESSAGE",
  "payload": {
    "id": "message-id",
    "senderId": "user-id",
    "senderName": "username",
    "content": "Hello!",
    "room": "public",
    "createdAt": "2024-01-01T12:00:00Z"
  },
  "room": "public",
  "timestamp": 1234567890
}

{
  "type": "USER_JOINED",
  "payload": {
    "user": { "id": "user-id", "username": "username", "email": "user@example.com" },
    "online": 5
  },
  "room": "public",
  "timestamp": 1234567890
}
```

## Environment Variables

### Backend (.env)
```bash
PORT=8080
MONGO_URI=mongodb://localhost:27017
MONGO_DB=chatapp
JWT_SECRET=your-super-secret-jwt-key-here
JWT_EXPIRES_IN=24h
CORS_ORIGIN=http://localhost:5173
```

### Frontend (.env)
```bash
VITE_API_BASE=http://localhost:8080/api
VITE_WS_URL=ws://localhost:8080/ws
```

## Project Structure

```
chatapp/
├── main.go                    # Backend entry point
├── go.mod                     # Go module file
├── .env.example              # Backend environment example
├── internal/                 # Backend internal packages
│   ├── auth/                 # Authentication service
│   ├── handlers/             # HTTP handlers
│   ├── middleware/           # HTTP middleware
│   ├── models/               # Data models
│   └── websocket/            # WebSocket implementation
├── frontend/                 # Frontend application
│   ├── src/
│   │   ├── components/       # React components
│   │   ├── pages/           # Page components
│   │   ├── services/        # API and WebSocket services
│   │   ├── stores/          # Zustand stores
│   │   ├── types/           # TypeScript type definitions
│   │   └── utils/           # Utility functions
│   ├── package.json
│   ├── vite.config.ts
│   └── .env.example
└── README.md
```

## Development

### Backend Development
- Run `go run main.go` for development
- Use `go test ./...` to run tests
- MongoDB indexes are created automatically on startup

### Frontend Development
- Run `npm run dev` for development server
- Run `npm run build` to build for production
- Run `npm run lint` to run ESLint

## Production Deployment

### Backend
1. Build the Go application: `go build -o chatapp main.go`
2. Set production environment variables
3. Run the binary: `./chatapp`

### Frontend
1. Build the frontend: `npm run build`
2. Serve the `dist` folder with a web server
3. Configure proper CORS settings

## Security Features

- Password hashing with bcrypt
- JWT token authentication
- CORS configuration
- Input validation
- Rate limiting on auth endpoints
- Secure WebSocket connections

## Contributing

1. Fork the repository
2. Create your feature branch (`git checkout -b feature/amazing-feature`)
3. Commit your changes (`git commit -m 'Add some amazing feature'`)
4. Push to the branch (`git push origin feature/amazing-feature`)
5. Open a Pull Request

## License

This project is licensed under the MIT License.

## Acknowledgments

- Built with modern web technologies
- Inspired by contemporary chat applications
- Designed for performance and user experience
# simple-chat-app
