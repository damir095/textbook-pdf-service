package messaging

import (
	"encoding/json"
	"testing"

	"textbook/internal/models"
)

func TestEventContract(t *testing.T) {
	tests := []struct{ kind, topic string }{
		{models.DocumentUploaded, Uploaded},
		{models.PageRecognized, Recognition},
		{models.DocumentRecognized, Recognition},
		{models.DocumentCleaned, Cleaned},
		{models.DocumentFailed, Failed},
	}
	for _, test := range tests {
		event := models.Event{Kind: test.kind, ID: "id", Page: 2, Text: "строка"}
		topic, data, err := Encode(event)
		if err != nil || topic != test.topic {
			t.Fatal(topic, err)
		}
		var payload map[string]any
		if err := json.Unmarshal(data, &payload); err != nil {
			t.Fatal(err)
		}
		if len(payload) != 4 || payload["type"] != test.kind || payload["document_id"] != "id" ||
			payload["page_no"] != float64(event.Page) || payload["text"] != event.Text {
			t.Fatal(payload)
		}
		got, err := Decode(data)
		if err != nil || got != event {
			t.Fatal(got, err)
		}
	}
	if _, _, err := Encode(models.Event{}); err == nil {
		t.Fatal("unknown event was accepted")
	}
}
