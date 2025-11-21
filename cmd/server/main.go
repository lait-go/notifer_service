package main

import (
        "log"
        "net/http"
        "os"
        "time"

        "delayed-notifier/internal/db"
        "delayed-notifier/internal/handlers"
        "delayed-notifier/internal/queue"
        "delayed-notifier/internal/worker"

        "github.com/gorilla/mux"
)

func main() {
        dbURL := os.Getenv("DATABASE_URL")
        if dbURL == "" {
                log.Fatal("DATABASE_URL environment variable is required")
        }

        rabbitmqURL := os.Getenv("RABBITMQ_URL")
        if rabbitmqURL == "" {
                rabbitmqURL = "amqp://guest:guest@localhost:5672/"
        }

        database, err := db.New(dbURL)
        if err != nil {
                log.Fatalf("Failed to connect to database: %v", err)
        }
        defer database.Close()
        log.Println("Connected to database successfully")

        var q *queue.RabbitMQ
        log.Println("Connecting to RabbitMQ...")
        for i := 1; i <= 30; i++ {
                q, err = queue.New(rabbitmqURL)
                if err == nil {
                        log.Println("Connected to RabbitMQ successfully")
                        break
                }
                log.Printf("Failed to connect to RabbitMQ (attempt %d/30): %v", i, err)
                if i < 30 {
                        time.Sleep(2 * time.Second)
                }
        }
        if err != nil {
                log.Fatalf("Failed to connect to RabbitMQ after 30 attempts: %v", err)
        }
        defer q.Close()

        w := worker.New(database)

        deliveries, err := q.Consume()
        if err != nil {
                log.Fatalf("Failed to start consuming: %v", err)
        }

        go w.ProcessMessages(deliveries)
        log.Println("Started worker to process messages")

        go w.SchedulePendingNotifications(5*time.Second, q)
        log.Println("Started scheduler")

        h := handlers.New(database, q)

        r := mux.NewRouter()

        r.HandleFunc("/api/notify", h.CreateNotification).Methods("POST")
        r.HandleFunc("/api/notify/{id}", h.GetNotification).Methods("GET")
        r.HandleFunc("/api/notify/{id}", h.DeleteNotification).Methods("DELETE")
        r.HandleFunc("/api/notifications", h.ListNotifications).Methods("GET")

        fs := http.FileServer(http.Dir("./web/static"))
        r.PathPrefix("/").Handler(fs)

        port := os.Getenv("PORT")
        if port == "" {
                port = "5000"
        }

        log.Printf("Server starting on http://0.0.0.0:%s", port)
        if err := http.ListenAndServe("0.0.0.0:"+port, r); err != nil {
                log.Fatalf("Server failed to start: %v", err)
        }
}
