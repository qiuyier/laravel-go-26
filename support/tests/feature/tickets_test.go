package feature_test

import (
	"testing"

	"go.laravel.com/laraveltest"

	"app/tests"
)

func TestTicketRoutingPreviewUsesFallbackTeam(t *testing.T) {
	client := tests.New(t, laraveltest.Env(map[string]string{"SUPPORT_DEFAULT_TEAM": ""}))

	client.Get("/tickets").AssertOK().AssertInertia("Tickets/Index").
		AssertProp("heading", "工单列表").
		AssertProp("billingTeam", "billing").
		AssertProp("otherTeam", "general")
}

func TestTicketRoutingPreviewUsesConfiguredTeam(t *testing.T) {
	client := tests.New(t, laraveltest.Env(map[string]string{"SUPPORT_DEFAULT_TEAM": "triage"}))

	client.Get("/tickets").AssertOK().AssertInertia("Tickets/Index").
		AssertProp("billingTeam", "billing").
		AssertProp("otherTeam", "triage")
}
