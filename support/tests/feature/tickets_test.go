package feature_test

import (
	"regexp"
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

func TestServerTimingIsScopedToTheTicketList(t *testing.T) {
	client := tests.New(t)

	tickets := client.Get("/tickets").AssertOK().AssertHeaderPresent("X-Request-Id")
	if value := tickets.Header.Get("Server-Timing"); !regexp.MustCompile(`^tickets;dur=[0-9]+\.[0-9]{3}$`).MatchString(value) {
		t.Fatalf("Server-Timing = %q, want tickets;dur=<milliseconds>", value)
	}

	client.Get("/").AssertOK().AssertHeaderMissing("Server-Timing")
	client.Get("/up").AssertOK().AssertHeaderMissing("Server-Timing")
}
