package models

import (
        "time"
)

type NotificationStatus string

const (
        StatusPending    NotificationStatus = "pending"
        StatusProcessing NotificationStatus = "processing"
        StatusSent       NotificationStatus = "sent"
        StatusFailed     NotificationStatus = "failed"
        StatusCancelled  NotificationStatus = "cancelled"
)

type NotificationChannel string

const (
        ChannelEmail    NotificationChannel = "email"
        ChannelTelegram NotificationChannel = "telegram"
)

type Notification struct {
        ID          string              `json:"id"`
        Channel     NotificationChannel `json:"channel"`
        Recipient   string              `json:"recipient"`
        Subject     string              `json:"subject,omitempty"`
        Message     string              `json:"message"`
        ScheduledAt time.Time           `json:"scheduled_at"`
        Status      NotificationStatus  `json:"status"`
        RetryCount  int                 `json:"retry_count"`
        NextRetryAt *time.Time          `json:"next_retry_at,omitempty"`
        LastError   string              `json:"last_error,omitempty"`
        CreatedAt   time.Time           `json:"created_at"`
        UpdatedAt   time.Time           `json:"updated_at"`
        SentAt      *time.Time          `json:"sent_at,omitempty"`
}

type CreateNotificationRequest struct {
        Channel     NotificationChannel `json:"channel"`
        Recipient   string              `json:"recipient"`
        Subject     string              `json:"subject,omitempty"`
        Message     string              `json:"message"`
        ScheduledAt time.Time           `json:"scheduled_at"`
}
