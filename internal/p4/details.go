package p4

import (
	"fmt"
	"strconv"
	"strings"
)

// FileDetails is what lazyp4 shows for a file that has no useful diff, such as
// a binary asset: its revisions, size, and who else has it open or locked.
type FileDetails struct {
	Path       string
	Type       string
	Size       int64 // head revision size in bytes, -1 when unknown
	HaveRev    string
	HeadRev    string
	HeadAction string
	HeadChange string
	ChangeUser string
	ChangeDesc string
	OtherOpen  []string // "user@client action" for each other workspace that has it open
	OtherLock  bool
	OurLock    bool
}

// IsBinaryType reports whether a Perforce file type stores content that a text diff cannot show.
func IsBinaryType(fileType string) bool {
	base, _, _ := strings.Cut(fileType, "+")
	switch base {
	case "binary", "ubinary", "apple", "resource":
		return true
	}
	return false
}

// FileDetails reads a file's metadata with fstat and its last change with changes.
func (c *Client) FileDetails(depotFile string) (FileDetails, error) {
	d := FileDetails{Path: depotFile, Size: -1}
	out, err := c.runZtag("fstat", "-Ol", depotFile)
	if err != nil {
		return d, err
	}
	records := parseZtag(out)
	if len(records) == 0 {
		return d, fmt.Errorf("no such file: %s", depotFile)
	}
	r := records[0]
	d.Type = r["headType"]
	if d.Type == "" {
		d.Type = r["type"]
	}
	if size, err := strconv.ParseInt(r["fileSize"], 10, 64); err == nil {
		d.Size = size
	}
	d.HaveRev, d.HeadRev = r["haveRev"], r["headRev"]
	d.HeadAction, d.HeadChange = r["headAction"], r["headChange"]
	// These fields are present without a value when the file is locked.
	_, d.OtherLock = r["otherLock"]
	_, d.OurLock = r["ourLock"]
	for i := 0; ; i++ {
		who, ok := r[fmt.Sprintf("otherOpen%d", i)]
		if !ok {
			break
		}
		d.OtherOpen = append(d.OtherOpen, strings.TrimSpace(who+" "+r[fmt.Sprintf("otherAction%d", i)]))
	}

	if d.HeadChange != "" {
		out, err := c.runZtag("changes", "-m", "1", "-l", depotFile+"#head")
		if err == nil {
			if cs := parseZtag(out); len(cs) > 0 {
				d.ChangeUser = cs[0]["user"]
				d.ChangeDesc = strings.TrimSpace(cs[0]["desc"])
			}
		}
	}
	return d, nil
}
