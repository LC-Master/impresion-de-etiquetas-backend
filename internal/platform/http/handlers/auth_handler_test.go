package handlers

import (
	"testing"

	"github.com/lc-Master/impresion-etiquetas/internal/domain"
)

func TestZogAuthSchemasSpanishMessages(t *testing.T) {
	req := loginRequest{Username: "ab", Password: "12"}
	issues := loginSchema.Validate(&req)
	if len(issues) == 0 {
		t.Fatalf("expected validation issues for short username and password")
	}
	msg, fields := formatZogIssues(issues)
	if msg == "" || fields["username"] == "" || fields["password"] == "" {
		t.Fatalf("expected Spanish field errors, got msg=%q fields=%v", msg, fields)
	}

	validName := loginRequest{Username: "carlos", Password: "secret"}
	if issues := loginSchema.Validate(&validName); len(issues) > 0 {
		t.Fatalf("plain name username without email should pass, got: %v", issues)
	}

	secReq := saveSecurityQuestionsRequest{
		Questions: []domain.SecurityQuestionInput{
			{Question: "¿Mascota?", Answer: "Firulais"},
		},
	}
	if issues := saveSecurityQuestionsSchema.Validate(&secReq); len(issues) == 0 {
		t.Fatalf("expected error when fewer than 3 security questions provided")
	}
}
