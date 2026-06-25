package httpapi

import (
	"strings"
	"testing"
)

func TestParseWordImportJSON(t *testing.T) {
	records, err := ParseWordImport(strings.NewReader(`{"words":[{"text":"negotiate","translation":"вести переговоры","level":"B2"}]}`), "words.json", "business")
	if err != nil {
		t.Fatalf("ParseWordImport returned error: %v", err)
	}
	if len(records) != 1 {
		t.Fatalf("got %d records, want 1", len(records))
	}
	got := records[0]
	if got.Word != "negotiate" {
		t.Fatalf("word = %q, want negotiate", got.Word)
	}
	if got.Topic != "business" {
		t.Fatalf("topic = %q, want business", got.Topic)
	}
	if got.Level != "B2" {
		t.Fatalf("level = %q, want B2", got.Level)
	}
}

func TestParseWordImportPipeDelimited(t *testing.T) {
	records, err := ParseWordImport(strings.NewReader("reschedule | перенести | arrange for later | We need to reschedule. | useful note | B1 | planning\n"), "words.txt", "fallback")
	if err != nil {
		t.Fatalf("ParseWordImport returned error: %v", err)
	}
	if len(records) != 1 {
		t.Fatalf("got %d records, want 1", len(records))
	}
	got := records[0]
	if got.Word != "reschedule" || got.Translation != "перенести" || got.Topic != "planning" {
		t.Fatalf("unexpected record: %#v", got)
	}
}
