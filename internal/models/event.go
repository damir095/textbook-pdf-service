package models

const (
	DocumentUploaded   = "document_uploaded"
	PageRecognized     = "page_recognized"
	DocumentRecognized = "document_recognized"
	DocumentCleaned    = "document_cleaned"
	DocumentFailed     = "document_failed"
)

type Event struct {
	ForceOCR bool
	Kind     string
	ID       string
	Path     string
	Total    int32
	Page     int32
	Source   string
	Text     string
	Error    string
}

func (e Event) Progress() (string, int32) {
	switch e.Kind {
	case PageRecognized:
		return "recognizing", e.Page
	case DocumentRecognized:
		return "cleaning", e.Total
	case DocumentCleaned:
		return "done", e.Total
	case DocumentFailed:
		return "failed", 0
	default:
		return "", 0
	}
}
