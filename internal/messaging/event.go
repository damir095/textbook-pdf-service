package messaging

import (
	"encoding/json"
	"fmt"

	"textbook/internal/models"
)

const (
	Uploaded    = "documents.uploaded"
	Recognition = "recognition.events"
	Cleaned     = "documents.cleaned"
	Failed      = "documents.failed"
)

type wireEvent struct {
	ForceOCR bool   `json:"force_ocr,omitempty"`
	Kind     string `json:"type"`
	ID       string `json:"document_id"`
	Path     string `json:"path,omitempty"`
	Total    int32  `json:"pages_total,omitempty"`
	Page     int32  `json:"page_no,omitempty"`
	Source   string `json:"source,omitempty"`
	Text     string `json:"text,omitempty"`
	Error    string `json:"error,omitempty"`
}

func Encode(event models.Event) (string, []byte, error) {
	var topic string
	switch event.Kind {
	case models.DocumentUploaded:
		topic = Uploaded
	case models.PageRecognized, models.DocumentRecognized:
		topic = Recognition
	case models.DocumentCleaned:
		topic = Cleaned
	case models.DocumentFailed:
		topic = Failed
	default:
		return "", nil, fmt.Errorf("unknown event: %q", event.Kind)
	}
	data, err := json.Marshal(wireEvent(event))
	return topic, data, err
}

func Decode(data []byte) (models.Event, error) {
	var event wireEvent
	err := json.Unmarshal(data, &event)
	return models.Event(event), err
}
