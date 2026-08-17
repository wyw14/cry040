package http

import (
	"bytes"
	"encoding/json"
	"github.com/wyw14/cry040/internal/domain"
	"github.com/wyw14/cry040/internal/repository"
	"go.uber.org/zap"
	stdhttp "net/http"
	"net/http/httptest"
	"testing"
)

func TestFixturePublicationPipelineHTTP(t *testing.T) {
	repo := repository.NewRulesMemory()
	rule := domain.Rule{ID: "no-print", Language: "go", Severity: 3, Strategy: domain.Regex, Pattern: "print", State: domain.Approved, Fixtures: []domain.Fixture{{Source: "print print", Expected: 1}}}
	body, _ := json.Marshal(publishRules{SetID: "default", Rules: []domain.Rule{rule}})
	req := httptest.NewRequest(stdhttp.MethodPost, "/api/v1/rule-sets/publish", bytes.NewReader(body))
	req.Header.Set("Content-Type", "application/json")
	res := httptest.NewRecorder()
	RuleAPI(repo, zap.NewNop()).ServeHTTP(res, req)
	if res.Code != 422 {
		t.Fatalf("status=%d body=%s", res.Code, res.Body.String())
	}
	if got := repo.List(req.Context(), "default"); len(got) != 0 {
		t.Fatalf("invalid fixture reached repository: %+v", got)
	}
}
