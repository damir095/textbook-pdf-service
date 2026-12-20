package models

import "testing"

func TestProgress(t *testing.T) {
	for _, c := range []struct {
		kind, state string
		ready       int32
	}{{"page_recognized", "recognizing", 1}, {"document_recognized", "cleaning", 4}, {"document_cleaned", "done", 4}, {"document_failed", "failed", 0}, {"other", "", 0}} {
		state, n := (Event{Kind: c.kind, Page: 1, Total: 4}).Progress()
		if state != c.state || n != c.ready {
			t.Fatal(c, state, n)
		}
	}
}
