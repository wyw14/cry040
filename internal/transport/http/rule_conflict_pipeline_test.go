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

func TestRuleConflictPipelineHTTP(t *testing.T) {
	rules := []domain.Rule{
		{ID: "todo-upper", Language: "Go", Severity: 2, Strategy: domain.Regex, Pattern: "TODO\\(", State: domain.Approved},
		{ID: "todo-lower", Language: "go", Severity: 2, Strategy: domain.Regex, Pattern: "TODO\\(", State: domain.Approved},
	}
	api := RuleAPI(repository.NewRulesMemory(), zap.NewNop())

	t.Run("preview", func(t *testing.T) {
		body, _ := json.Marshal(previewConflicts{Rules: rules})
		request := httptest.NewRequest(stdhttp.MethodPost, "/api/v1/rule-sets/conflicts/preview", bytes.NewReader(body))
		request.Header.Set("Content-Type", "application/json")
		response := httptest.NewRecorder()
		api.ServeHTTP(response, request)
		var payload struct {
			Conflicts []struct{ Left, Right string } `json:"conflicts"`
		}
		if err := json.Unmarshal(response.Body.Bytes(), &payload); err != nil || len(payload.Conflicts) != 1 {
			t.Fatalf("status=%d body=%s err=%v", response.Code, response.Body.String(), err)
		}
	})

	t.Run("publish", func(t *testing.T) {
		body, _ := json.Marshal(publishRules{SetID: "quality", Rules: rules})
		request := httptest.NewRequest(stdhttp.MethodPost, "/api/v1/rule-sets/publish", bytes.NewReader(body))
		request.Header.Set("Content-Type", "application/json")
		response := httptest.NewRecorder()
		api.ServeHTTP(response, request)
		if response.Code != stdhttp.StatusConflict {
			t.Fatalf("status=%d body=%s", response.Code, response.Body.String())
		}
	})
}
