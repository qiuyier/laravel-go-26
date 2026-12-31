package feature_test

import (
	"errors"
	"testing"

	"go.laravel.com/laraveltest"

	"app/services"
	"app/tests"
	"app/ticketing"
)

func TestShowsPreviewTicket(t *testing.T) {
	client := tests.New(t)

	client.Get("/tickets/"+ticketing.SampleTicketID).AssertOK().
		AssertInertia("Tickets/Show").
		AssertProp("ticket.id", ticketing.SampleTicketID).
		AssertProp("ticket.title", "无法下载账单")
}

func TestMissingPreviewTicketReturnsNotFound(t *testing.T) {
	client := tests.New(t, laraveltest.Env(map[string]string{"APP_DEBUG": "false"}))

	client.Get("/tickets/SUP-9999").AssertNotFound()
	client.GetJSON("/tickets/SUP-9999").AssertNotFound().
		AssertJSONPath("message", "Not Found").
		AssertNothingReported()
}

func TestUnexpectedPreviewTicketErrorIsReported(t *testing.T) {
	client := tests.New(t, laraveltest.Env(map[string]string{"APP_DEBUG": "false"}))
	cause := errors.New("preview storage unavailable")
	services.From(client.Context()).FindPreviewTicket = func(string) (ticketing.PreviewTicket, error) {
		return ticketing.PreviewTicket{}, cause
	}

	client.GetJSON("/tickets/"+ticketing.SampleTicketID).AssertInternalServerError().
		AssertJSONPath("message", "Server Error").
		AssertDontSee(cause.Error()).
		AssertReported(cause)
}
