package store

import (
	"errors"
	"testing"
)

func TestWriteReadJSONRoundTrip(t *testing.T) {
	st := New(t.TempDir())
	type doc struct {
		A int    `json:"a"`
		B string `json:"b"`
	}
	want := doc{A: 7, B: "x"}
	if err := st.WriteJSON("docs/doc.json", want); err != nil {
		t.Fatal(err)
	}
	var got doc
	if err := st.ReadJSON("docs/doc.json", &got); err != nil {
		t.Fatal(err)
	}
	if got != want {
		t.Fatalf("got %+v want %+v", got, want)
	}
}

func TestReadJSONMissingIsErrNotFound(t *testing.T) {
	st := New(t.TempDir())
	var v any
	if err := st.ReadJSON("missing.json", &v); !errors.Is(err, ErrNotFound) {
		t.Fatalf("expected ErrNotFound, got %v", err)
	}
}

func TestAppendAndReadLines(t *testing.T) {
	st := New(t.TempDir())
	if err := st.AppendLine("log/events.txt", "a"); err != nil {
		t.Fatal(err)
	}
	if err := st.AppendLine("log/events.txt", "b"); err != nil {
		t.Fatal(err)
	}
	lines, err := st.ReadLines("log/events.txt")
	if err != nil {
		t.Fatal(err)
	}
	if len(lines) != 2 || lines[0] != "a" || lines[1] != "b" {
		t.Fatalf("got %v", lines)
	}
}

func TestListFilesAndExists(t *testing.T) {
	st := New(t.TempDir())
	if err := st.WriteJSON("x/one.json", map[string]int{"n": 1}); err != nil {
		t.Fatal(err)
	}
	if err := st.WriteJSON("x/two.json", map[string]int{"n": 2}); err != nil {
		t.Fatal(err)
	}
	ids, err := st.ListFiles("x")
	if err != nil {
		t.Fatal(err)
	}
	if len(ids) != 2 || ids[0] != "one" || ids[1] != "two" {
		t.Fatalf("got %v", ids)
	}
	if !st.Exists("x/one.json") || st.Exists("x/nope.json") {
		t.Fatal("Exists must reflect the filesystem")
	}
}
