package db

import (
        "database/sql"
        "fmt"
        "log"
        "time"

        "delayed-notifier/internal/models"

        _ "github.com/lib/pq"
)

type Database struct {
        db *sql.DB
}

func New(connString string) (*Database, error) {
        db, err := sql.Open("postgres", connString)
        if err != nil {
                return nil, fmt.Errorf("failed to open database: %w", err)
        }

        if err := db.Ping(); err != nil {
                return nil, fmt.Errorf("failed to ping database: %w", err)
        }

        database := &Database{db: db}
        if err := database.InitSchema(); err != nil {
                return nil, fmt.Errorf("failed to initialize schema: %w", err)
        }

        return database, nil
}

func (d *Database) InitSchema() error {
        query := `
        CREATE TABLE IF NOT EXISTS notifications (
                id TEXT PRIMARY KEY,
                channel TEXT NOT NULL,
                recipient TEXT NOT NULL,
                subject TEXT,
                message TEXT NOT NULL,
                scheduled_at TIMESTAMP NOT NULL,
                status TEXT NOT NULL,
                retry_count INTEGER DEFAULT 0,
                next_retry_at TIMESTAMP,
                last_error TEXT,
                created_at TIMESTAMP NOT NULL,
                updated_at TIMESTAMP NOT NULL,
                sent_at TIMESTAMP
        );
        CREATE INDEX IF NOT EXISTS idx_scheduled_at ON notifications(scheduled_at);
        CREATE INDEX IF NOT EXISTS idx_status ON notifications(status);
        CREATE INDEX IF NOT EXISTS idx_next_retry ON notifications(next_retry_at) WHERE next_retry_at IS NOT NULL;
        `
        _, err := d.db.Exec(query)
        return err
}

func (d *Database) CreateNotification(n *models.Notification) error {
        query := `
                INSERT INTO notifications (id, channel, recipient, subject, message, scheduled_at, status, retry_count, created_at, updated_at)
                VALUES ($1, $2, $3, $4, $5, $6, $7, $8, $9, $10)
        `
        _, err := d.db.Exec(query, n.ID, n.Channel, n.Recipient, n.Subject, n.Message, n.ScheduledAt, n.Status, n.RetryCount, n.CreatedAt, n.UpdatedAt)
        return err
}

func (d *Database) GetNotification(id string) (*models.Notification, error) {
        query := `
                SELECT id, channel, recipient, subject, message, scheduled_at, status, retry_count, next_retry_at, last_error, created_at, updated_at, sent_at
                FROM notifications WHERE id = $1
        `
        n := &models.Notification{}
        var lastError sql.NullString
        var sentAt, nextRetryAt sql.NullTime
        err := d.db.QueryRow(query, id).Scan(
                &n.ID, &n.Channel, &n.Recipient, &n.Subject, &n.Message, &n.ScheduledAt,
                &n.Status, &n.RetryCount, &nextRetryAt, &lastError, &n.CreatedAt, &n.UpdatedAt, &sentAt,
        )
        if err == sql.ErrNoRows {
                return nil, nil
        }
        if err != nil {
                return nil, err
        }
        if lastError.Valid {
                n.LastError = lastError.String
        }
        if sentAt.Valid {
                n.SentAt = &sentAt.Time
        }
        if nextRetryAt.Valid {
                n.NextRetryAt = &nextRetryAt.Time
        }
        return n, nil
}

func (d *Database) UpdateNotificationStatus(id string, status models.NotificationStatus, lastError string, sentAt *time.Time) error {
        query := `
                UPDATE notifications 
                SET status = $1, last_error = $2, updated_at = $3, sent_at = $4, next_retry_at = NULL
                WHERE id = $5
        `
        _, err := d.db.Exec(query, status, lastError, time.Now(), sentAt, id)
        return err
}

func (d *Database) UpdateRetryInfo(id string, retryCount int, nextRetryAt *time.Time, lastError string) error {
        query := `
                UPDATE notifications 
                SET retry_count = $1, next_retry_at = $2, last_error = $3, status = $4, updated_at = $5
                WHERE id = $6
        `
        _, err := d.db.Exec(query, retryCount, nextRetryAt, lastError, models.StatusPending, time.Now(), id)
        return err
}

func (d *Database) IncrementRetryCount(id string) error {
        query := `UPDATE notifications SET retry_count = retry_count + 1, updated_at = $1 WHERE id = $2`
        _, err := d.db.Exec(query, time.Now(), id)
        return err
}

func (d *Database) DeleteNotification(id string) error {
        query := `DELETE FROM notifications WHERE id = $1`
        _, err := d.db.Exec(query, id)
        return err
}

func (d *Database) GetAndLockPendingNotifications(limit int) ([]*models.Notification, error) {
        tx, err := d.db.Begin()
        if err != nil {
                return nil, fmt.Errorf("failed to begin transaction: %w", err)
        }
        defer tx.Rollback()

        query := `
                UPDATE notifications
                SET status = $1, updated_at = $2
                WHERE id IN (
                        SELECT id FROM notifications
                        WHERE status = $3 
                        AND (
                                (retry_count = 0 AND scheduled_at <= $4)
                                OR (retry_count > 0 AND next_retry_at IS NOT NULL AND next_retry_at <= $4)
                        )
                        ORDER BY scheduled_at ASC, created_at ASC
                        LIMIT $5
                        FOR UPDATE SKIP LOCKED
                )
                RETURNING id, channel, recipient, subject, message, scheduled_at, status, retry_count, next_retry_at, last_error, created_at, updated_at, sent_at
        `
        
        rows, err := tx.Query(query, models.StatusProcessing, time.Now(), models.StatusPending, time.Now(), limit)
        if err != nil {
                return nil, err
        }
        defer rows.Close()

        var notifications []*models.Notification
        for rows.Next() {
                n := &models.Notification{}
                var lastError sql.NullString
                var sentAt, nextRetryAt sql.NullTime
                err := rows.Scan(
                        &n.ID, &n.Channel, &n.Recipient, &n.Subject, &n.Message, &n.ScheduledAt,
                        &n.Status, &n.RetryCount, &nextRetryAt, &lastError, &n.CreatedAt, &n.UpdatedAt, &sentAt,
                )
                if err != nil {
                        log.Printf("Error scanning notification: %v", err)
                        continue
                }
                if lastError.Valid {
                        n.LastError = lastError.String
                }
                if sentAt.Valid {
                        n.SentAt = &sentAt.Time
                }
                if nextRetryAt.Valid {
                        n.NextRetryAt = &nextRetryAt.Time
                }
                notifications = append(notifications, n)
        }

        if err := tx.Commit(); err != nil {
                return nil, fmt.Errorf("failed to commit transaction: %w", err)
        }

        return notifications, nil
}

func (d *Database) GetAllNotifications(limit int) ([]*models.Notification, error) {
        query := `
                SELECT id, channel, recipient, subject, message, scheduled_at, status, retry_count, next_retry_at, last_error, created_at, updated_at, sent_at
                FROM notifications 
                ORDER BY created_at DESC
                LIMIT $1
        `
        rows, err := d.db.Query(query, limit)
        if err != nil {
                return nil, err
        }
        defer rows.Close()

        var notifications []*models.Notification
        for rows.Next() {
                n := &models.Notification{}
                var lastError sql.NullString
                var sentAt, nextRetryAt sql.NullTime
                err := rows.Scan(
                        &n.ID, &n.Channel, &n.Recipient, &n.Subject, &n.Message, &n.ScheduledAt,
                        &n.Status, &n.RetryCount, &nextRetryAt, &lastError, &n.CreatedAt, &n.UpdatedAt, &sentAt,
                )
                if err != nil {
                        log.Printf("Error scanning notification: %v", err)
                        continue
                }
                if lastError.Valid {
                        n.LastError = lastError.String
                }
                if sentAt.Valid {
                        n.SentAt = &sentAt.Time
                }
                if nextRetryAt.Valid {
                        n.NextRetryAt = &nextRetryAt.Time
                }
                notifications = append(notifications, n)
        }
        return notifications, nil
}

func (d *Database) RecoverStuckNotifications(stuckTimeout time.Duration) (int, error) {
        query := `
                UPDATE notifications
                SET status = $1, updated_at = $2
                WHERE status = $3
                AND updated_at < $4
        `
        cutoff := time.Now().Add(-stuckTimeout)
        result, err := d.db.Exec(query, models.StatusPending, time.Now(), models.StatusProcessing, cutoff)
        if err != nil {
                return 0, err
        }
        
        rowsAffected, err := result.RowsAffected()
        if err != nil {
                return 0, err
        }
        
        return int(rowsAffected), nil
}

func (d *Database) Close() error {
        return d.db.Close()
}
