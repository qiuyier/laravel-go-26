package ticketing

import (
	"errors"
	"fmt"
)

const SampleTicketID = "SUP-1001"

var ErrTicketNotFound = errors.New("ticket not found")

type PreviewTicket struct {
	ID    string `json:"id"`
	Title string `json:"title"`
}

func FindPreviewTicket(id string) (PreviewTicket, error) {
	if id != SampleTicketID {
		return PreviewTicket{}, fmt.Errorf("ticket %q: %w", id, ErrTicketNotFound)
	}

	return PreviewTicket{
		ID:    SampleTicketID,
		Title: "无法下载账单",
	}, nil
}
