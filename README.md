# DelayedNotifier - Scheduled Notification Service

A Go-based delayed notification service that uses RabbitMQ for message queuing and PostgreSQL for persistent storage. The service schedules notifications to be sent at specific times with automatic retry logic and exponential backoff.

## Features

- **HTTP API**: RESTful endpoints for managing notifications
  - `POST /api/notify` - Create a scheduled notification
  - `GET /api/notify/{id}` - Get notification status
  - `DELETE /api/notify/{id}` - Cancel a scheduled notification
  - `GET /api/notifications` - List all notifications

- **Message Queue**: RabbitMQ integration for reliable notification delivery
- **Persistent Storage**: PostgreSQL database for notification tracking
- **Retry Logic**: Automatic retry with exponential backoff for failed deliveries
- **Multi-Channel**: Support for Email and Telegram notifications
- **Web UI**: Simple HTML/JavaScript interface for managing notifications

## Architecture

```
┌─────────────┐       ┌──────────────┐       ┌─────────────┐
│   HTTP API  │──────▶│  PostgreSQL  │       │  RabbitMQ   │
│  (Gorilla)  │       │   Database   │       │    Queue    │
└─────────────┘       └──────────────┘       └─────────────┘
       │                                              │
       │                                              │
       ▼                                              ▼
┌─────────────┐                              ┌─────────────┐
│  Queue      │──────────────────────────────▶│   Worker    │
│  Producer   │                              │  Consumer   │
└─────────────┘                              └─────────────┘
                                                     │
                                                     ▼
                                             ┌─────────────┐
                                             │   SMTP /    │
                                             │  Telegram   │
                                             └─────────────┘
```

## Environment Variables

- `DATABASE_URL` - PostgreSQL connection string (required)
- `RABBITMQ_URL` - RabbitMQ connection URL (default: amqp://guest:guest@localhost:5672/)
- `PORT` - HTTP server port (default: 5000)
- `SMTP_HOST` - SMTP server host (default: smtp.gmail.com)
- `SMTP_PORT` - SMTP server port (default: 587)
- `SMTP_USER` - SMTP username (optional, for email delivery)
- `SMTP_PASSWORD` - SMTP password (optional, for email delivery)
- `FROM_EMAIL` - Sender email address (default: noreply@delayed-notifier.com)

## Notification Lifecycle

1. **Created** → Notification is received via POST /api/notify
2. **Queued** → Stored in PostgreSQL and published to RabbitMQ
3. **Scheduled** → Worker waits until scheduled_at time
4. **Processing** → Worker attempts to send the notification
5. **Sent** → Successfully delivered (final state)
6. **Failed** → Max retries exceeded (final state)
7. **Cancelled** → User cancelled via DELETE endpoint (final state)

## Retry Policy

- Max retries: 5
- Backoff strategy: Exponential (2^retry_count seconds)
- Retry delays: 2s, 4s, 8s, 16s, 32s

## API Examples

### Create Email Notification
```bash
curl -X POST http://localhost:5000/api/notify \
  -H "Content-Type: application/json" \
  -d '{
    "channel": "email",
    "recipient": "user@example.com",
    "subject": "Reminder",
    "message": "Don't forget about the meeting!",
    "scheduled_at": "2025-11-21T15:00:00Z"
  }'
```

### Get Notification Status
```bash
curl http://localhost:5000/api/notify/{notification_id}
```

### Cancel Notification
```bash
curl -X DELETE http://localhost:5000/api/notify/{notification_id}
```

## Development

1. Ensure PostgreSQL and RabbitMQ are running
2. Set required environment variables
3. Run the server:
   ```bash
   go run cmd/server/main.go
   ```

## Production Deployment

For production use:
1. Configure proper SMTP credentials for email delivery
2. Set up Redis for caching (future enhancement)
3. Configure monitoring and alerting
4. Use a process manager or container orchestration
5. Enable HTTPS with proper TLS certificates
