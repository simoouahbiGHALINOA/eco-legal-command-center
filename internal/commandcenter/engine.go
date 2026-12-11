package commandcenter

import (
	"encoding/json"
	"errors"
	"fmt"
	"io"
	"net/http"
	"sort"
	"strings"
	"sync"
	"time"

	"github.com/simoouahbiGHALINOA/eco-legal-command-center/internal/platform"
)

var (
	ErrInvalidMatter = errors.New("matter requires an id, client, type, jurisdiction, assignee, valid due date, and complexity from 1 to 5")
	ErrMatterExists  = errors.New("matter already exists")
	ErrMatterMissing = errors.New("matter not found")
)

type MatterIntake struct {
	ID           string    `json:"id"`
	Client       string    `json:"client"`
	Type         string    `json:"type"`
	Jurisdiction string    `json:"jurisdiction"`
	Assignee     string    `json:"assignee"`
	OpenedAt     time.Time `json:"opened_at,omitempty"`
	DueAt        time.Time `json:"due_at"`
	Complexity   int       `json:"complexity"`
}

type Matter struct {
	MatterIntake
	Status    string    `json:"status"`
	RiskLevel string    `json:"risk_level"`
	ClosedAt  time.Time `json:"closed_at,omitempty"`
}

type Dashboard struct {
	TotalMatters int            `json:"total_matters"`
	OpenMatters  int            `json:"open_matters"`
	Overdue      int            `json:"overdue"`
	DueSoon      int            `json:"due_soon"`
	RiskCounts   map[string]int `json:"risk_counts"`
	Workload     []Workload     `json:"workload"`
}

type Workload struct {
	Assignee string `json:"assignee"`
	Open     int    `json:"open_matters"`
}

type Service struct {
	mu      sync.RWMutex
	matters map[string]Matter
	now     func() time.Time
}

func NewService() *Service {
	return &Service{matters: make(map[string]Matter), now: time.Now}
}

func (s *Service) Intake(request MatterIntake) (Matter, error) {
	request.ID = strings.TrimSpace(request.ID)
	request.Client = strings.TrimSpace(request.Client)
	request.Type = strings.TrimSpace(request.Type)
	request.Jurisdiction = strings.TrimSpace(request.Jurisdiction)
	request.Assignee = strings.TrimSpace(request.Assignee)
	now := s.now().UTC()
	if request.ID == "" || request.Client == "" || request.Type == "" ||
		request.Jurisdiction == "" || request.Assignee == "" ||
		request.Complexity < 1 || request.Complexity > 5 ||
		request.DueAt.IsZero() || !request.DueAt.After(now) {
		return Matter{}, ErrInvalidMatter
	}
	request.OpenedAt = now

	s.mu.Lock()
	defer s.mu.Unlock()
	if _, exists := s.matters[request.ID]; exists {
		return Matter{}, ErrMatterExists
	}
	matter := Matter{MatterIntake: request, Status: "open"}
	matter.RiskLevel = assessRisk(matter, now)
	s.matters[matter.ID] = matter
	return matter, nil
}

func (s *Service) ListMatters() []Matter {
	now := s.now().UTC()
	s.mu.RLock()
	matters := make([]Matter, 0, len(s.matters))
	for _, matter := range s.matters {
		matter.RiskLevel = assessRisk(matter, now)
		matters = append(matters, matter)
	}
	s.mu.RUnlock()
	sort.Slice(matters, func(i, j int) bool {
		if matters[i].DueAt.Equal(matters[j].DueAt) {
			return matters[i].ID < matters[j].ID
		}
		return matters[i].DueAt.Before(matters[j].DueAt)
	})
	return matters
}

func (s *Service) CloseMatter(id string) (Matter, error) {
	s.mu.Lock()
	defer s.mu.Unlock()
	matter, exists := s.matters[id]
	if !exists {
		return Matter{}, ErrMatterMissing
	}
	if matter.Status != "closed" {
		matter.Status = "closed"
		matter.ClosedAt = s.now().UTC()
		s.matters[id] = matter
	}
	return matter, nil
}

func (s *Service) Dashboard() Dashboard {
	now := s.now().UTC()
	dashboard := Dashboard{RiskCounts: map[string]int{"high": 0, "medium": 0, "low": 0}}
	workloads := make(map[string]int)
	for _, matter := range s.ListMatters() {
		dashboard.TotalMatters++
		dashboard.RiskCounts[matter.RiskLevel]++
		if matter.Status == "closed" {
			continue
		}
		dashboard.OpenMatters++
		workloads[matter.Assignee]++
		if matter.DueAt.Before(now) {
			dashboard.Overdue++
		} else if matter.DueAt.Sub(now) <= 7*24*time.Hour {
			dashboard.DueSoon++
		}
	}
	for assignee, count := range workloads {
		dashboard.Workload = append(dashboard.Workload, Workload{Assignee: assignee, Open: count})
	}
	sort.Slice(dashboard.Workload, func(i, j int) bool {
		if dashboard.Workload[i].Open == dashboard.Workload[j].Open {
			return dashboard.Workload[i].Assignee < dashboard.Workload[j].Assignee
		}
		return dashboard.Workload[i].Open > dashboard.Workload[j].Open
	})
	return dashboard
}

func assessRisk(matter Matter, now time.Time) string {
	if matter.Status == "closed" {
		return "low"
	}
	untilDue := matter.DueAt.Sub(now)
	if untilDue <= 72*time.Hour || matter.Complexity == 5 {
		return "high"
	}
	if untilDue <= 7*24*time.Hour || matter.Complexity >= 4 {
		return "medium"
	}
	return "low"
}

func (s *Service) Handler() http.Handler {
	mux := http.NewServeMux()
	mux.HandleFunc("GET /health", func(w http.ResponseWriter, _ *http.Request) {
		writeJSON(w, http.StatusOK, map[string]string{"status": "ok", "service": "legal-command-center"})
	})
	mux.HandleFunc("GET /api/v1/matters", func(w http.ResponseWriter, _ *http.Request) {
		writeJSON(w, http.StatusOK, s.ListMatters())
	})
	mux.HandleFunc("POST /api/v1/matters", func(w http.ResponseWriter, r *http.Request) {
		var request MatterIntake
		if err := decodeJSON(w, r, &request); err != nil {
			writeError(w, http.StatusBadRequest, err.Error())
			return
		}
		matter, err := s.Intake(request)
		if errors.Is(err, ErrMatterExists) {
			writeError(w, http.StatusConflict, err.Error())
			return
		}
		if err != nil {
			writeError(w, http.StatusUnprocessableEntity, err.Error())
			return
		}
		writeJSON(w, http.StatusCreated, matter)
	})
	mux.HandleFunc("POST /api/v1/matters/{id}/close", func(w http.ResponseWriter, r *http.Request) {
		matter, err := s.CloseMatter(r.PathValue("id"))
		if errors.Is(err, ErrMatterMissing) {
			writeError(w, http.StatusNotFound, err.Error())
			return
		}
		writeJSON(w, http.StatusOK, matter)
	})
	mux.HandleFunc("GET /api/v1/dashboard", func(w http.ResponseWriter, _ *http.Request) {
		writeJSON(w, http.StatusOK, s.Dashboard())
	})
	return platform.Wrap(mux, "eco-legal-command-center")
}

func decodeJSON(w http.ResponseWriter, r *http.Request, destination any) error {
	r.Body = http.MaxBytesReader(w, r.Body, 1<<20)
	decoder := json.NewDecoder(r.Body)
	decoder.DisallowUnknownFields()
	if err := decoder.Decode(destination); err != nil {
		return fmt.Errorf("invalid JSON: %w", err)
	}
	var extra any
	if err := decoder.Decode(&extra); !errors.Is(err, io.EOF) {
		if err == nil {
			return errors.New("invalid JSON: multiple values")
		}
		return fmt.Errorf("invalid JSON: %w", err)
	}
	return nil
}

func writeJSON(w http.ResponseWriter, status int, value any) {
	w.Header().Set("Content-Type", "application/json; charset=utf-8")
	w.WriteHeader(status)
	_ = json.NewEncoder(w).Encode(value)
}

func writeError(w http.ResponseWriter, status int, message string) {
	writeJSON(w, status, map[string]string{"error": message})
}
