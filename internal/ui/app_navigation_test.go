package ui

import (
	"fmt"
	"strings"
	"testing"

	tea "charm.land/bubbletea/v2"
	"github.com/solessfir/lazyp4/internal/p4"
	"github.com/solessfir/lazyp4/internal/ui/panes"
)

func TestStreamClickUsesScrolledRow(t *testing.T) {
	a := New(&p4.Client{}, 0, "", false)
	a.showStreams = true
	for i := range 12 {
		a.streams = append(a.streams, p4.StreamInfo{Path: fmt.Sprintf("//depot/stream%d", i), Type: "mainline"})
	}
	a.streamsPane.SetStreams(a.streams, a.streams[0].Path)
	a.Update(tea.WindowSizeMsg{Width: 120, Height: 40})
	a.streamsPane.JumpBottom()
	a.View()
	offset := a.streamsPane.ScrollOffset()
	if offset == 0 {
		t.Fatal("long stream list did not scroll to the selection")
	}
	r, _ := a.layoutGeom.sideRect(paneStreams)
	streamsTop, streamsHeight := r.y, r.h
	a.handleClick(1, streamsTop+1)
	if a.active != paneStreams || a.streamsPane.SelectedStream() != a.streams[offset].Path {
		t.Fatal("click selected a hidden stream instead of the visible row")
	}
	a.handleClick(1, streamsTop+streamsHeight-1)
	if a.streamsPane.SelectedStream() != a.streams[offset].Path {
		t.Fatal("clicking the stream footer changed the selection")
	}
}

func TestPaneNumbersMatchDisplayedTitles(t *testing.T) {
	for _, streams := range []bool{false, true} {
		for _, right := range []activePane{paneLog} {
			t.Run(fmt.Sprintf("streams=%v/right=%v", streams, right), func(t *testing.T) {
				a := New(&p4.Client{}, 0, "", false)
				a.showStreams = streams
				a.Update(tea.KeyPressMsg{Code: '5', Text: "5"})
				if a.active != right {
					t.Fatalf("5 focused %v, want %v", a.active, right)
				}
				a.Update(tea.KeyPressMsg{Code: '4', Text: "4"})
				if a.active != paneShelved {
					t.Fatalf("4 focused %v, want Shelved", a.active)
				}
				a.Update(tea.KeyPressMsg{Code: '3', Text: "3"})
				want := paneShelved
				if streams {
					want = paneStreams
				}
				if a.active != want {
					t.Fatalf("3 focused %v, want %v", a.active, want)
				}
			})
		}
	}
}

func TestHistoryCheckoutKeysRespectBusyOperations(t *testing.T) {
	for _, key := range []tea.KeyPressMsg{{Code: tea.KeyEnter}, {Code: ' ', Text: " "}} {
		for _, busy := range []bool{false, true} {
			for _, open := range []bool{false, true} {
				t.Run(fmt.Sprintf("key=%q/busy=%v/open=%v", key.String(), busy, open), func(t *testing.T) {
					a := New(&p4.Client{}, 0, "", false)
					a.active, a.opRunning, a.opName = paneLog, busy, "Shelving"
					a.log.SetEntries([]p4.FilelogEntry{{Change: "41"}})
					if open {
						a.fileList.SetChangelists([]p4.Changelist{{ID: "default", Files: []p4.OpenedFile{{ClientFile: "//workspace/selected.txt"}}}})
					}
					_, cmd := a.Update(key)
					if busy {
						if a.checkout != nil || unwrapActivityResult(cmd) != nil {
							t.Fatal("history checkout started during another operation")
						}
					} else if a.checkout == nil || a.checkout.cl != "41" || a.checkout.hasFiles != open {
						t.Fatal("history key did not open the correct checkout confirmation")
					}
				})
			}
		}
	}
}

func TestPendingRightSitsAboveMainView(t *testing.T) {
	a := New(&p4.Client{}, 0, "", false)
	a.SetPendingRight(true)
	a.fileList.SetChangelists([]p4.Changelist{{ID: "default", Files: []p4.OpenedFile{
		{DepotFile: "//depot/A.uasset", ClientFile: "//workspace/A.uasset", Type: "binary+l"},
	}}})
	a.Update(tea.WindowSizeMsg{Width: 120, Height: 40})
	a.View()
	g := a.layoutGeom
	pending, _ := g.sideRect(paneFileList)
	if pending.x != g.main.x || pending.y != 0 || g.main.y != pending.h || pending.w != g.main.w {
		t.Fatalf("pending is not above the main view: pending=%+v main=%+v", pending, g.main)
	}
	if a.paneAt(g.main.x+1, 1) != paneFileList || a.paneAt(1, panes.StatusHeight+1) != paneBrowser {
		t.Fatal("clicks do not land on the right-side pending pane")
	}
	if browser, _ := g.sideRect(paneBrowser); browser.x != 0 {
		t.Fatal("browser left the side column")
	}
}

func TestStatusClickShowsServerInfo(t *testing.T) {
	a := New(&p4.Client{}, 0, "", false)
	a.Update(tea.WindowSizeMsg{Width: 120, Height: 40})
	a.statusPane.SetInfo(p4.WorkspaceInfo{Client: "ws", ServerAddr: "ssl:perforce:1666", ServerVersion: "P4D/2026.2"})
	a.View()
	a.handleClick(1, 1)
	if a.active != paneStatus || !strings.Contains(a.diff.View(), "ssl:perforce:1666") || !strings.Contains(a.diff.View(), "P4D/2026.2") {
		t.Fatal("clicking Status did not show server info in the main view")
	}
}
