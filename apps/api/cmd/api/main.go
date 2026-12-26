package main

import (
	"context"
	"encoding/json"
	"errors"
	"log"
	"net/http"
	"os"
	"strings"
	"time"

	"github.com/jackc/pgx/v5/pgxpool"
)

type Task struct {
	ID          int64     `json:"id"`
	TenantID    string    `json:"tenant_id,omitempty"`
	Title       string    `json:"title"`
	Description string    `json:"description"`
	Status      string    `json:"status"`
	CreatedAt   time.Time `json:"created_at,omitempty"`
}

type Server struct{ db *pgxpool.Pool }

func main() {
	ctx := context.Background()
	dbURL := os.Getenv("DATABASE_URL")
	if dbURL == "" {
		log.Fatal("DATABASE_URL is required")
	}
	db, err := pgxpool.New(ctx, dbURL)
	if err != nil { log.Fatal(err) }
	defer db.Close()

	s := &Server{db: db}
	mux := http.NewServeMux()
	mux.HandleFunc("GET /health", s.health)
	mux.HandleFunc("GET /api/v1/tasks", s.listTasks)
	mux.HandleFunc("POST /api/v1/tasks", s.createTask)

	port := os.Getenv("PORT")
	if port == "" { port = "8080" }
	log.Printf("API listening on :%s", port)
	log.Fatal(http.ListenAndServe(":"+port, withCORS(mux)))
}

func withCORS(next http.Handler) http.Handler {
	return http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		w.Header().Set("Access-Control-Allow-Origin", "*")
		w.Header().Set("Access-Control-Allow-Headers", "Content-Type, X-Tenant-ID")
		w.Header().Set("Access-Control-Allow-Methods", "GET, POST, OPTIONS")
		if r.Method == http.MethodOptions { w.WriteHeader(http.StatusNoContent); return }
		next.ServeHTTP(w, r)
	})
}

func (s *Server) tenant(r *http.Request) (string, error) {
	t := strings.TrimSpace(r.Header.Get("X-Tenant-ID"))
	if t == "" { return "", errors.New("X-Tenant-ID header is required for this demo") }
	return t, nil
}

func (s *Server) health(w http.ResponseWriter, r *http.Request) {
	ctx, cancel := context.WithTimeout(r.Context(), 2*time.Second)
	defer cancel()
	if err := s.db.Ping(ctx); err != nil {
		http.Error(w, "database unavailable", http.StatusServiceUnavailable); return
	}
	writeJSON(w, http.StatusOK, map[string]string{"status":"ok", "service":"workflow-api"})
}

func (s *Server) listTasks(w http.ResponseWriter, r *http.Request) {
	tenant, err := s.tenant(r)
	if err != nil { http.Error(w, err.Error(), http.StatusBadRequest); return }
	rows, err := s.db.Query(r.Context(),
		`SELECT id, tenant_id, title, description, status, created_at
		 FROM tasks WHERE tenant_id=$1 ORDER BY created_at DESC`, tenant)
	if err != nil { http.Error(w, "could not query tasks", http.StatusInternalServerError); return }
	defer rows.Close()
	tasks := []Task{}
	for rows.Next() {
		var t Task
		if err := rows.Scan(&t.ID, &t.TenantID, &t.Title, &t.Description, &t.Status, &t.CreatedAt); err != nil {
			http.Error(w, "could not read tasks", http.StatusInternalServerError); return
		}
		tasks = append(tasks, t)
	}
	writeJSON(w, http.StatusOK, tasks)
}

func (s *Server) createTask(w http.ResponseWriter, r *http.Request) {
	tenant, err := s.tenant(r)
	if err != nil { http.Error(w, err.Error(), http.StatusBadRequest); return }
	var input Task
	if err := json.NewDecoder(r.Body).Decode(&input); err != nil {
		http.Error(w, "invalid JSON body", http.StatusBadRequest); return
	}
	input.Title = strings.TrimSpace(input.Title)
	if input.Title == "" || len(input.Title) > 160 {
		http.Error(w, "title is required and must be at most 160 characters", http.StatusBadRequest); return
	}
	if input.Status == "" { input.Status = "todo" }
	if input.Status != "todo" && input.Status != "in_progress" && input.Status != "done" {
		http.Error(w, "status must be todo, in_progress, or done", http.StatusBadRequest); return
	}
	err = s.db.QueryRow(r.Context(),
		`INSERT INTO tasks (tenant_id, title, description, status)
		 VALUES ($1,$2,$3,$4)
		 RETURNING id, tenant_id, title, description, status, created_at`,
		tenant, input.Title, input.Description, input.Status,
	).Scan(&input.ID, &input.TenantID, &input.Title, &input.Description, &input.Status, &input.CreatedAt)
	if err != nil { http.Error(w, "could not create task", http.StatusInternalServerError); return }
	writeJSON(w, http.StatusCreated, input)
}

func writeJSON(w http.ResponseWriter, status int, v any) {
	w.Header().Set("Content-Type", "application/json")
	w.WriteHeader(status)
	_ = json.NewEncoder(w).Encode(v)
}
