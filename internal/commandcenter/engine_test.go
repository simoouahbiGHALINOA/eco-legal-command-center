package commandcenter

import (
	"bytes"
	"encoding/json"
	"errors"
	"net/http"
	"net/http/httptest"
	"testing"
	"time"
)

func testService() *Service {
	now := time.Date(2026, 12, 9, 12, 0, 0, 0, time.UTC)
	service := NewService()
	service.now = func() time.Time { return now }
	return service
}

func validIntake(id string, due time.Time, complexity int) MatterIntake {
	return MatterIntake{
		ID: id, Client: "Example Client", Type: "Commercial dispute",
		Jurisdiction: "CA", Assignee: "A. Lawyer", DueAt: due, Complexity: complexity,
	}
}

func TestIntakeValidatesUniqueMatterAndAssessesRisk(t *testing.T) {
	service := testService()
	now := service.now()
	matter, err := service.Intake(validIntake("M-1", now.Add(48*time.Hour), 2))
	if err != nil {
		t.Fatal(err)
	}
	if matter.RiskLevel != "high" || matter.Status != "open" || !matter.OpenedAt.Equal(now) {
		t.Fatalf("unexpected intake result: %+v", matter)
	}
	if _, err := service.Intake(validIntake("M-1", now.Add(10*24*time.Hour), 1)); !errors.Is(err, ErrMatterExists) {
		t.Fatalf("duplicate intake error = %v, want ErrMatterExists", err)
	}
}

func TestIntakeRejectsInvalidRequest(t *testing.T) {
	service := testService()
	now := service.now()
	cases := []MatterIntake{
		validIntake("", now.Add(time.Hour), 1),
		validIntake("M-1", now, 1),
		validIntake("M-2", now.Add(time.Hour), 6),
	}
	for _, request := range cases {
		if _, err := service.Intake(request); !errors.Is(err, ErrInvalidMatter) {
			t.Errorf("Intake(%+v) error = %v, want ErrInvalidMatter", request, err)
		}
	}
}

func TestDashboardSummarizesDeadlinesRiskAndWorkload(t *testing.T) {
	service := testService()
	now := service.now()
	for _, request := range []MatterIntake{
		validIntake("overdue", now.Add(-time.Hour), 3),
		validIntake("soon", now.Add(5*24*time.Hour), 2),
	} {
		// Backdated deadlines are allowed in stored matters and represent urgent work.
		request.DueAt = now.Add(8 * 24 * time.Hour)
		if request.ID == "overdue" {
			request.DueAt = now.Add(-time.Hour)
		} else {
			request.DueAt = now.Add(5 * 24 * time.Hour)
		}
		// Insert through the service clock so the deadline remains valid at intake.
		service.now = func() time.Time { return now.Add(-10 * 24 * time.Hour) }
		if _, err := service.Intake(request); err != nil {
			t.Fatal(err)
		}
		service.now = func() time.Time { return now }
	}
	dashboard := service.Dashboard()
	if dashboard.TotalMatters != 2 || dashboard.OpenMatters != 2 || dashboard.Overdue != 1 || dashboard.DueSoon != 1 {
		t.Fatalf("unexpected dashboard: %+v", dashboard)
	}
	if len(dashboard.Workload) != 1 || dashboard.Workload[0].Assignee != "A. Lawyer" || dashboard.Workload[0].Open != 2 {
		t.Fatalf("unexpected workload: %+v", dashboard.Workload)
	}
}

func TestCloseMatterUpdatesStateAndUnknownID(t *testing.T) {
	service := testService()
	if _, err := service.CloseMatter("missing"); !errors.Is(err, ErrMatterMissing) {
		t.Fatalf("CloseMatter() error = %v, want ErrMatterMissing", err)
	}
	matter, err := service.Intake(validIntake("M-1", service.now().Add(48*time.Hour), 1))
	if err != nil {
		t.Fatal(err)
	}
	closed, err := service.CloseMatter(matter.ID)
	if err != nil || closed.Status != "closed" || closed.ClosedAt.IsZero() {
		t.Fatalf("unexpected close result: %+v, %v", closed, err)
	}
	if dashboard := service.Dashboard(); dashboard.OpenMatters != 0 || dashboard.TotalMatters != 1 {
		t.Fatalf("closed matter counted as open: %+v", dashboard)
	}
}

func TestHTTPIntakeDashboardAndHealth(t *testing.T) {
	service := testService()
	handler := service.Handler()
	request := validIntake("M-HTTP", service.now().Add(5*24*time.Hour), 4)
	body, _ := json.Marshal(request)
	recorder := httptest.NewRecorder()
	handler.ServeHTTP(recorder, httptest.NewRequest(http.MethodPost, "/api/v1/matters", bytes.NewReader(body)))
	if recorder.Code != http.StatusCreated {
		t.Fatalf("POST matter status = %d, body %s", recorder.Code, recorder.Body)
	}
	recorder = httptest.NewRecorder()
	handler.ServeHTTP(recorder, httptest.NewRequest(http.MethodGet, "/api/v1/dashboard", nil))
	if recorder.Code != http.StatusOK || !bytes.Contains(recorder.Body.Bytes(), []byte(`"open_matters":1`)) {
		t.Fatalf("GET dashboard status/body = %d %s", recorder.Code, recorder.Body)
	}
	recorder = httptest.NewRecorder()
	handler.ServeHTTP(recorder, httptest.NewRequest(http.MethodGet, "/health", nil))
	if recorder.Code != http.StatusOK {
		t.Fatalf("GET health status = %d", recorder.Code)
	}
}
