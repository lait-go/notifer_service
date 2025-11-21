# DelayedNotifier - Scheduled Notification Service

## Overview
DelayedNotifier is a Go-based delayed notification service that allows scheduling notifications to be sent at specific times. It uses RabbitMQ for message queuing, PostgreSQL for persistent storage, and supports multiple delivery channels (Email and Telegram).

## Recent Changes
**2025-11-21**: Initial implementation
- Created complete Go backend with HTTP API
- Integrated RabbitMQ for message queuing
- Set up PostgreSQL database with notification schema
- Implemented background worker with retry logic
- Created simple HTML/JavaScript UI for managing notifications
- Fixed NULL value scanning issues in database queries

## Project Structure
```
/
├── cmd/
│   └── server/          # Main application entry point
│       └── main.go
├── internal/
│   ├── models/          # Data models and types
│   │   └── notification.go
│   ├── db/              # Database operations
│   │   └── database.go
│   ├── handlers/        # HTTP request handlers
│   │   └── handlers.go
│   ├── queue/           # RabbitMQ integration
│   │   └── rabbitmq.go
│   └── worker/          # Background job processing
│       └── worker.go
├── web/
│   └── static/          # Frontend UI
│       └── index.html
├── bin/                 # Compiled binaries
├── start.sh             # Startup script
└── README.md            # Documentation
```

## Technology Stack
- **Language**: Go 1.24
- **Message Queue**: RabbitMQ 4.0.9
- **Database**: PostgreSQL (Neon-backed via Replit)
- **HTTP Router**: Gorilla Mux
- **Frontend**: HTML5 + Vanilla JavaScript

## API Endpoints
- `POST /api/notify` - Create a scheduled notification
- `GET /api/notify/{id}` - Get notification status
- `DELETE /api/notify/{id}` - Cancel a scheduled notification
- `GET /api/notifications` - List all notifications

## Notification Workflow
1. User creates a notification via API or UI
2. Notification is stored in PostgreSQL
3. Notification is published to RabbitMQ queue
4. Background worker processes the queue
5. Worker waits until scheduled time
6. Worker sends notification through the specified channel
7. If sending fails, worker retries with exponential backoff
8. Status is updated in database (sent, failed, or cancelled)

## Notification States
- **pending**: Notification created and waiting for scheduled time
- **processing**: Worker is currently sending the notification
- **sent**: Successfully delivered
- **failed**: Max retries exceeded
- **cancelled**: User cancelled the notification

## Environment Variables
- `DATABASE_URL` - PostgreSQL connection string (auto-configured)
- `RABBITMQ_URL` - RabbitMQ connection URL (default: amqp://guest:guest@localhost:5672/)
- `PORT` - HTTP server port (default: 5000)
- `SMTP_HOST` - SMTP server host (default: smtp.gmail.com)
- `SMTP_PORT` - SMTP server port (default: 587)
- `SMTP_USER` - SMTP username (optional, for email delivery)
- `SMTP_PASSWORD` - SMTP password (optional, for email delivery)
- `FROM_EMAIL` - Sender email address (default: noreply@delayed-notifier.com)

## Retry Policy
- **Max retries**: 5
- **Backoff strategy**: Exponential (2^retry_count seconds)
- **Retry delays**: 2s, 4s, 8s, 16s, 32s

## Deployment Channels
### Email (Implemented)
- Uses SMTP for delivery
- Requires SMTP credentials for production use
- Falls back to simulation mode if credentials not configured

### Telegram (Planned)
- Placeholder implementation
- Future enhancement to support Telegram bot integration

## Development Notes
- RabbitMQ starts automatically via start.sh script
- Application retries RabbitMQ connection up to 30 times with 2-second intervals
- Database schema is auto-created on startup
- Worker processes messages in background goroutine
- Scheduler checks for pending notifications every 10 seconds

## Known Limitations
- Email delivery requires external SMTP server configuration
- Telegram channel is not yet implemented
- No Redis caching layer (planned for future)
- No webhook support for delivery callbacks
- No notification templates or variable substitution

## Future Enhancements
- Add Redis caching for fast status lookups
- Implement Telegram notification channel
- Add webhook support for delivery callbacks
- Create analytics dashboard with delivery statistics
- Support notification templates and personalization
- Add priority queue support
- Implement batch notification processing
- Add notification history and audit logging
