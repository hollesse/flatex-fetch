package portal

import (
	"fmt"
	"net/http"
	"net/http/httptest"
	"sync"
	"testing"
	"time"
)

func TestNextDesktopSegmentFor(t *testing.T) {
	cases := map[string]string{
		"flatex.at": "next-desktop.at",
		"flatex.de": "next-desktop",
	}
	for domain, want := range cases {
		if got := nextDesktopSegmentFor(domain); got != want {
			t.Errorf("nextDesktopSegmentFor(%q) = %q, want %q", domain, got, want)
		}
	}
}

func TestDescribeCommandsHidesArguments(t *testing.T) {
	got := summarizeCommands([]ajaxCommand{
		{Command: "replacePortions", DeltasToApply: []string{"dialog", "<div>x</div>"}},
		{Command: "execute", Script: `Dialog.show("/x?tokenId=secret")`},
		{Command: "updateUrl"},
	})
	want := "replacePortions[dialog] | execute[Dialog.show] | updateUrl"
	if got != want {
		t.Errorf("summarizeCommands = %q, want %q", got, want)
	}
	if summarizeCommands(nil) != "no commands" {
		t.Error("empty response not described")
	}
}

// TestNextListDocumentsSplitsFullWindows models flatex.de's live behavior:
// a date range renders at most the newest nextWindowCap entries, and
// scrolling adds nothing. One document per day over 250 days must all be
// listed, each with the window it can be replayed from.
func TestNextListDocumentsSplitsFullWindows(t *testing.T) {
	start := time.Date(2021, 1, 1, 0, 0, 0, 0, time.UTC)
	const total = 250
	var mu sync.Mutex
	var from, to time.Time
	window := func() string {
		var dated []time.Time
		for i := 0; i < total; i++ {
			d := start.AddDate(0, 0, i)
			if !d.Before(from) && !d.After(to) {
				dated = append(dated, d)
			}
		}
		if len(dated) > nextWindowCap { // newest first, capped
			dated = dated[len(dated)-nextWindowCap:]
		}
		html := ""
		for i := len(dated) - 1; i >= 0; i-- {
			html += nextDateHeaderHTML(dated[i].Format("02.01.2006")) + nextEntryHTML(i, "Dok", false)
		}
		return html
	}
	mux := http.NewServeMux()
	mux.HandleFunc("POST /"+nextDesktopSegment+"/"+nextArchiveAction, func(w http.ResponseWriter, r *http.Request) {
		mu.Lock()
		defer mu.Unlock()
		switch {
		case r.FormValue(fieldNextDateApply) == "true":
			from, _ = time.Parse("02.01.2006", r.FormValue(fieldNextDateStart))
			to, _ = time.Parse("02.01.2006", r.FormValue(fieldNextDateEnd))
			fmt.Fprint(w, nextArchiveResponse(window()))
		case r.FormValue(fieldNextReload) == "true":
			fmt.Fprint(w, nextArchiveResponse(window())) // scrolling adds nothing
		default:
			fmt.Fprint(w, nextArchiveResponse(""))
		}
	})
	srv := httptest.NewServer(mux)
	defer srv.Close()
	c := newNextTestClient(t, srv)

	docs, err := c.ListDocumentsDetailed(start, start.AddDate(0, 0, total+30))
	if err != nil {
		t.Fatalf("ListDocumentsDetailed: %v", err)
	}
	seen := map[time.Time]bool{}
	for _, d := range docs {
		if d.Date.Before(d.WindowFrom) || d.Date.After(d.WindowTo) {
			t.Errorf("doc %v outside its window %v..%v", d.Date, d.WindowFrom, d.WindowTo)
		}
		seen[d.Date] = true
	}
	if len(docs) != total || len(seen) != total {
		t.Fatalf("got %d documents (%d distinct days), want %d", len(docs), len(seen), total)
	}
}
