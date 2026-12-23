package handlers

import (
	"testing"

	"github.com/lc-Master/impresion-etiquetas/internal/domain"
)

func TestUpdatePrintSettingsSchemaValidate(t *testing.T) {
	validReq := updatePrintSettingsRequest{
		ToleranceMode:  domain.ToleranceModeAmountUSD,
		ToleranceValue: 0.05,
		CronTime:       "07:00",
	}
	if issues := updatePrintSettingsSchema.Validate(&validReq); len(issues) > 0 {
		t.Fatalf("expected valid settings, got issues: %v", issues)
	}

	validZeroReq := updatePrintSettingsRequest{
		ToleranceMode:  domain.ToleranceModePercent,
		ToleranceValue: 0,
		CronTime:       "",
	}
	if issues := updatePrintSettingsSchema.Validate(&validZeroReq); len(issues) > 0 {
		t.Fatalf("expected valid zero tolerance, got issues: %v", issues)
	}

	invalidModeReq := updatePrintSettingsRequest{
		ToleranceMode:  "invalid",
		ToleranceValue: 1,
		CronTime:       "07:00",
	}
	if issues := updatePrintSettingsSchema.Validate(&invalidModeReq); len(issues) == 0 {
		t.Fatalf("expected validation error for invalid tolerance_mode")
	}

	negativeValReq := updatePrintSettingsRequest{
		ToleranceMode:  domain.ToleranceModeAmountBS,
		ToleranceValue: -1,
		CronTime:       "07:00",
	}
	if issues := updatePrintSettingsSchema.Validate(&negativeValReq); len(issues) == 0 {
		t.Fatalf("expected validation error for negative tolerance_value")
	}
}

func TestValidateOnDemandSchemaValidate(t *testing.T) {
	validReq := validateOnDemandRequest{Code: "7591440409131"}
	if issues := validateOnDemandSchema.Validate(&validReq); len(issues) > 0 {
		t.Fatalf("expected valid code, got issues: %v", issues)
	}

	emptyReq := validateOnDemandRequest{Code: "   "}
	if issues := validateOnDemandSchema.Validate(&emptyReq); len(issues) == 0 {
		t.Fatalf("expected validation error for empty code")
	}
}

func TestAuthSchemasValidate(t *testing.T) {
	lr := loginRequest{Username: "admin@locatel.com", Password: "secret"}
	if issues := loginSchema.Validate(&lr); len(issues) > 0 {
		t.Fatalf("expected valid login, got issues: %v", issues)
	}

	sq := saveSecurityQuestionsRequest{
		Questions: []domain.SecurityQuestionInput{
			{Question: "Pregunta uno?", Answer: "Uno"},
			{Question: "Pregunta dos?", Answer: "Dos"},
			{Question: "Pregunta tres?", Answer: "Tres"},
		},
	}
	if issues := saveSecurityQuestionsSchema.Validate(&sq); len(issues) > 0 {
		t.Fatalf("expected valid security questions, got issues: %v", issues)
	}

	rq := recoveryQuestionsRequest{Username: "admin@locatel.com"}
	if issues := recoveryQuestionsSchema.Validate(&rq); len(issues) > 0 {
		t.Fatalf("expected valid recovery questions request, got issues: %v", issues)
	}

	rr := recoveryResetRequest{
		Username:        "admin@locatel.com",
		Answers:         []string{"resp1", "resp2", "resp3"},
		NewPassword:     "nueva123",
		ConfirmPassword: "nueva123",
	}
	if issues := recoveryResetSchema.Validate(&rr); len(issues) > 0 {
		t.Fatalf("expected valid recovery reset, got issues: %v", issues)
	}
}
