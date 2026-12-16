package portal

import "testing"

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
