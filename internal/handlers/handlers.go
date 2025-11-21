package handlers

import (
        "encoding/json"
        "log"
        "net/http"
        "time"

        "delayed-notifier/internal/db"
        "delayed-notifier/internal/models"
        "delayed-notifier/internal/queue"

        "github.com/google/uuid"
        "github.com/gorilla/mux"
)

type Handler struct {
        db    *db.Database
        queue *queue.RabbitMQ
}

func New(database *db.Database, q *queue.RabbitMQ) *Handler {
        return &Handler{
                db:    database,
                queue: q,
        }
}

func (h *Handler) CreateNotification(w http.ResponseWriter, r *http.Request) {
        var req models.CreateNotificationRequest
        if err := json.NewDecoder(r.Body).Decode(&req); err != nil {
                http.Error(w, "Invalid request body", http.StatusBadRequest)
                return
        }

        if req.Recipient == "" || req.Message == "" {
                http.Error(w, "Recipient and message are required", http.StatusBadRequest)
                return
        }

        if req.Channel == "" {
                req.Channel = models.ChannelEmail
        }

        if req.ScheduledAt.IsZero() {
                http.Error(w, "scheduled_at is required", http.StatusBadRequest)
                return
        }

        notification := &models.Notification{
                ID:          uuid.New().String(),
                Channel:     req.Channel,
                Recipient:   req.Recipient,
                Subject:     req.Subject,
                Message:     req.Message,
                ScheduledAt: req.ScheduledAt,
                Status:      models.StatusPending,
                RetryCount:  0,
                CreatedAt:   time.Now(),
                UpdatedAt:   time.Now(),
        }

        if err := h.db.CreateNotification(notification); err != nil {
                log.Printf("Error creating notification: %v", err)
                http.Error(w, "Failed to create notification", http.StatusInternalServerError)
                return
        }

        log.Printf("Created notification %s, will be processed by scheduler", notification.ID)

        w.Header().Set("Content-Type", "application/json")
        w.WriteHeader(http.StatusCreated)
        json.NewEncoder(w).Encode(notification)
}

func (h *Handler) GetNotification(w http.ResponseWriter, r *http.Request) {
        vars := mux.Vars(r)
        id := vars["id"]

        notification, err := h.db.GetNotification(id)
        if err != nil {
                log.Printf("Error getting notification: %v", err)
                http.Error(w, "Failed to get notification", http.StatusInternalServerError)
                return
        }

        if notification == nil {
                http.Error(w, "Notification not found", http.StatusNotFound)
                return
        }

        w.Header().Set("Content-Type", "application/json")
        json.NewEncoder(w).Encode(notification)
}

func (h *Handler) DeleteNotification(w http.ResponseWriter, r *http.Request) {
        vars := mux.Vars(r)
        id := vars["id"]

        notification, err := h.db.GetNotification(id)
        if err != nil {
                log.Printf("Error getting notification: %v", err)
                http.Error(w, "Failed to get notification", http.StatusInternalServerError)
                return
        }

        if notification == nil {
                http.Error(w, "Notification not found", http.StatusNotFound)
                return
        }

        if notification.Status == models.StatusSent || notification.Status == models.StatusCancelled {
                http.Error(w, "Cannot delete sent or cancelled notification", http.StatusBadRequest)
                return
        }

        if err := h.db.UpdateNotificationStatus(id, models.StatusCancelled, "", nil); err != nil {
                log.Printf("Error updating notification status: %v", err)
                http.Error(w, "Failed to cancel notification", http.StatusInternalServerError)
                return
        }

        w.WriteHeader(http.StatusNoContent)
}

func (h *Handler) ListNotifications(w http.ResponseWriter, r *http.Request) {
        notifications, err := h.db.GetAllNotifications(100)
        if err != nil {
                log.Printf("Error getting notifications: %v", err)
                http.Error(w, "Failed to get notifications", http.StatusInternalServerError)
                return
        }

        w.Header().Set("Content-Type", "application/json")
        json.NewEncoder(w).Encode(notifications)
}
