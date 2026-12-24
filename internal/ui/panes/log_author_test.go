package panes

import (
	"strings"
	"testing"

	"github.com/charmbracelet/x/ansi"

	"github.com/solessfir/lazyp4/internal/p4"
)

func TestHistoryNamesWorkspacesAndSizesChangeColumn(t *testing.T) {
	entries := []p4.FilelogEntry{
		{Change: "16", Author: "shared", Client: "team_anna", Date: "24 Dec 2026 18:00", Description: "Map"},
		{Change: "7", Author: "shared", Client: "team_ben", Date: "24 Dec 2026 17:00", Description: "Hero"},
		{Change: "3", Author: "shared", Date: "24 Dec 2026 16:00", Description: "Import"},
	}
	for _, test := range []struct {
		width       int
		byWorkspace bool
		want        []string
	}{
		{80, false, []string{"CL 16 24 Dec 2026 shared ○ Map", "CL 7  24 Dec 2026 shared ○ Hero", "CL 3  24 Dec 2026 shared ○ Import"}},
		{80, true, []string{"CL 16 24 Dec 2026 team_anna ○ Map", "CL 7  24 Dec 2026 team_ben  ○ Hero", "CL 3  24 Dec 2026 shared    ○ Import"}},
		{40, true, []string{"CL 16 ta ○ Map", "CL 7  tb ○ Hero", "CL 3  sh ○ Import"}},
	} {
		content, _ := buildLogContent(entries, 0, test.width, false, "", test.byWorkspace)
		for i, line := range strings.Split(ansi.Strip(content), "\n") {
			if got := strings.TrimRight(line, " "); got != test.want[i] {
				t.Errorf("width %d, workspace %v: %q, want %q", test.width, test.byWorkspace, got, test.want[i])
			}
		}
	}
}
