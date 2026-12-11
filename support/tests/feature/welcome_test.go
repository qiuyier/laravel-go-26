package feature_test

import (
	"testing"

	laravel "go.laravel.com"

	"app/tests"
)

func TestTheWelcomePageRenders(t *testing.T) {
	client := tests.New(t)

	client.Get("/").AssertOK().AssertInertia("Welcome").AssertProp("laravelVersion", laravel.Version)
}

func TestTheTicketListRenders(t *testing.T) {
	client := tests.New(t)

	client.Get("/tickets").AssertOK().AssertInertia("Tickets/Index").AssertProp("heading", "工单列表")
}
