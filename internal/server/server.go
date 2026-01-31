package server

import (
	"encoding/json"
	"ingestor/internal/domain"
	"ingestor/internal/monitor"
	"net/http"
)

type Server struct {
	inputChan chan<- domain.Event
}

func NewServer(inputChan chan<- domain.Event) *Server {
	return &Server{
		inputChan: inputChan,
	}
}

func (s *Server) IngestHandler(w http.ResponseWriter, r *http.Request) {
	monitor.IncEventsReceived(1)

	if r.Method != http.MethodPost {
		http.Error(w, "Method not allowed", http.StatusMethodNotAllowed)
		return
	}

	var event domain.Event
	if err := json.NewDecoder(r.Body).Decode(&event); err != nil {
		http.Error(w, "Invalid JSON", http.StatusBadRequest)
		return
	}

	if err := event.Validate(); err != nil {
		http.Error(w, err.Error(), http.StatusBadRequest)
		return
	}

	// Non-blocking send to implement backpressure
	select {
	case s.inputChan <- event:
		monitor.IncEventsAccepted(1)
		w.WriteHeader(http.StatusAccepted)
	default:
		monitor.IncEventsDropped(1)
		http.Error(w, "Rate limit exceeded", http.StatusTooManyRequests)
	}
}

func (s *Server) StatsHandler(w http.ResponseWriter, r *http.Request) {
	stats := monitor.GetStats()
	w.Header().Set("Content-Type", "application/json")
	json.NewEncoder(w).Encode(stats)
}
