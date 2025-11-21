package worker

import (
        "encoding/json"
        "fmt"
        "log"
        "math"
        "net/smtp"
        "os"
        "time"

        "delayed-notifier/internal/db"
        "delayed-notifier/internal/models"

        amqp "github.com/rabbitmq/amqp091-go"
)

type Worker struct {
        db         *db.Database
        smtpHost   string
        smtpPort   string
        smtpUser   string
        smtpPass   string
        fromEmail  string
        maxRetries int
}

func New(database *db.Database) *Worker {
        return &Worker{
                db:         database,
                smtpHost:   getEnv("SMTP_HOST", "smtp.gmail.com"),
                smtpPort:   getEnv("SMTP_PORT", "587"),
                smtpUser:   getEnv("SMTP_USER", ""),
                smtpPass:   getEnv("SMTP_PASSWORD", ""),
                fromEmail:  getEnv("FROM_EMAIL", "noreply@delayed-notifier.com"),
                maxRetries: 5,
        }
}

func getEnv(key, defaultValue string) string {
        if value := os.Getenv(key); value != "" {
                return value
        }
        return defaultValue
}

func (w *Worker) ProcessMessages(deliveries <-chan amqp.Delivery) {
        for d := range deliveries {
                var n models.Notification
                if err := json.Unmarshal(d.Body, &n); err != nil {
                        log.Printf("Error unmarshaling notification: %v", err)
                        d.Nack(false, false)
                        continue
                }

                log.Printf("Processing notification %s (channel: %s, recipient: %s)", n.ID, n.Channel, n.Recipient)

                current, err := w.db.GetNotification(n.ID)
                if err != nil {
                        log.Printf("Error fetching current notification state for %s: %v (requeuing)", n.ID, err)
                        d.Nack(false, true)
                        continue
                }

                if current == nil {
                        log.Printf("Notification %s not found (deleted or cancelled), skipping", n.ID)
                        d.Ack(false)
                        continue
                }

                if current.Status != models.StatusPending && current.Status != models.StatusProcessing {
                        log.Printf("Notification %s not processable, skipping (status: %s)", n.ID, current.Status)
                        d.Ack(false)
                        continue
                }

                n = *current

                if current.Status == models.StatusPending {
                        if err := w.db.UpdateNotificationStatus(n.ID, models.StatusProcessing, "", nil); err != nil {
                                log.Printf("Error updating notification status: %v", err)
                        }
                }

                err = w.sendNotification(&n)
                
                if err != nil {
                        log.Printf("Error sending notification %s: %v", n.ID, err)
                        if dbErr := w.handleFailure(&n, err); dbErr != nil {
                                log.Printf("Error persisting failure state for %s: %v (requeuing)", n.ID, dbErr)
                                d.Nack(false, true)
                                continue
                        }
                        d.Ack(false)
                } else {
                        log.Printf("Successfully sent notification %s", n.ID)
                        sentAt := time.Now()
                        if err := w.db.UpdateNotificationStatus(n.ID, models.StatusSent, "", &sentAt); err != nil {
                                log.Printf("Error updating notification status: %v (requeuing)", err)
                                d.Nack(false, true)
                                continue
                        }
                        d.Ack(false)
                }
        }
}

func (w *Worker) sendNotification(n *models.Notification) error {
        switch n.Channel {
        case models.ChannelEmail:
                return w.sendEmail(n)
        case models.ChannelTelegram:
                return w.sendTelegram(n)
        default:
                return fmt.Errorf("unsupported channel: %s", n.Channel)
        }
}

func (w *Worker) sendEmail(n *models.Notification) error {
        if w.smtpUser == "" || w.smtpPass == "" {
                log.Printf("SMTP credentials not configured, simulating email send to %s", n.Recipient)
                return nil
        }

        auth := smtp.PlainAuth("", w.smtpUser, w.smtpPass, w.smtpHost)

        subject := n.Subject
        if subject == "" {
                subject = "Notification"
        }

        msg := fmt.Sprintf("From: %s\r\n", w.fromEmail) +
                fmt.Sprintf("To: %s\r\n", n.Recipient) +
                fmt.Sprintf("Subject: %s\r\n", subject) +
                "\r\n" +
                n.Message

        addr := fmt.Sprintf("%s:%s", w.smtpHost, w.smtpPort)
        err := smtp.SendMail(addr, auth, w.fromEmail, []string{n.Recipient}, []byte(msg))
        if err != nil {
                return fmt.Errorf("failed to send email: %w", err)
        }

        return nil
}

func (w *Worker) sendTelegram(n *models.Notification) error {
        log.Printf("Telegram channel not yet implemented, simulating send to %s", n.Recipient)
        return nil
}

func (w *Worker) handleFailure(n *models.Notification, sendErr error) error {
        n.RetryCount++

        if n.RetryCount >= w.maxRetries {
                log.Printf("Max retries reached for notification %s", n.ID)
                if err := w.db.UpdateNotificationStatus(n.ID, models.StatusFailed, sendErr.Error(), nil); err != nil {
                        return fmt.Errorf("failed to mark as failed: %w", err)
                }
                return nil
        }

        backoffDuration := time.Duration(math.Pow(2, float64(n.RetryCount))) * time.Second
        nextRetryAt := time.Now().Add(backoffDuration)
        
        log.Printf("Will retry notification %s at %v (attempt %d/%d, backoff: %v)", 
                n.ID, nextRetryAt.Format(time.RFC3339), n.RetryCount, w.maxRetries, backoffDuration)

        if err := w.db.UpdateRetryInfo(n.ID, n.RetryCount, &nextRetryAt, sendErr.Error()); err != nil {
                return fmt.Errorf("failed to update retry info: %w", err)
        }
        
        return nil
}

func (w *Worker) SchedulePendingNotifications(tickInterval time.Duration, queue interface{ PublishNotification(*models.Notification) error }) {
        ticker := time.NewTicker(tickInterval)
        defer ticker.Stop()

        log.Printf("Started scheduler checking every %v", tickInterval)
        
        recoveryTimeout := 5 * time.Minute

        for range ticker.C {
                recovered, err := w.db.RecoverStuckNotifications(recoveryTimeout)
                if err != nil {
                        log.Printf("Error recovering stuck notifications: %v", err)
                } else if recovered > 0 {
                        log.Printf("Recovered %d stuck notifications (processing > %v)", recovered, recoveryTimeout)
                }
                
                notifications, err := w.db.GetAndLockPendingNotifications(100)
                if err != nil {
                        log.Printf("Error getting pending notifications: %v", err)
                        continue
                }

                if len(notifications) > 0 {
                        log.Printf("Found %d pending notifications ready to send", len(notifications))
                        for _, n := range notifications {
                                if err := queue.PublishNotification(n); err != nil {
                                        log.Printf("Error publishing notification %s to queue: %v", n.ID, err)
                                        
                                        if n.RetryCount > 0 && n.NextRetryAt != nil {
                                                if err := w.db.UpdateRetryInfo(n.ID, n.RetryCount, n.NextRetryAt, err.Error()); err != nil {
                                                        log.Printf("Error preserving retry info for %s: %v", n.ID, err)
                                                }
                                        } else {
                                                if err := w.db.UpdateNotificationStatus(n.ID, models.StatusPending, err.Error(), nil); err != nil {
                                                        log.Printf("Error resetting notification %s to pending: %v", n.ID, err)
                                                }
                                        }
                                } else {
                                        log.Printf("Published notification %s to queue", n.ID)
                                }
                        }
                }
        }
}
