package main

import "testing"

func TestIndependentDrafts(t *testing.T) {
	oldPage, oldQuery, oldGame, oldNotes := page, query, gameProcess, runNotes
	defer func() { page, query, gameProcess, runNotes = oldPage, oldQuery, oldGame, oldNotes }()
	page = "Games"
	query = "abc.exe"
	goPage("Benchmarks")
	if query != "" {
		t.Fatal("process leaked to notes")
	}
	query = "scenario 2"
	goPage("Optimize")
	if query != "" {
		t.Fatal("notes leaked to search")
	}
	query = "privacy"
	goPage("Games")
	if query != "abc.exe" {
		t.Fatal(query)
	}
	goPage("Benchmarks")
	if query != "scenario 2" {
		t.Fatal(query)
	}
}

func TestEscapeDraftsAndFilters(t *testing.T) {
	p, q, d, e := page, query, detail, editing
	defer func() { page, query, detail, editing = p, q, d, e }()
	for _, s := range []string{"Games", "Benchmarks", "Drivers", "Optimize"} {
		page, query, detail, editing = s, "preserve this", "", false
		proc(0, 0x100, 27, 0)
		draft := s == "Games" || s == "Benchmarks"
		if (query != "") != draft {
			t.Errorf("%s inactive Escape left %q", s, query)
		}
		query, editing = "clear this", true
		proc(0, 0x100, 27, 0)
		if query != "" || editing {
			t.Errorf("%s active Escape did not exit and clear", s)
		}
	}
}
