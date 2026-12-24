package p4

import "testing"

func TestIsBinaryType(t *testing.T) {
	for typ, want := range map[string]bool{
		"binary": true, "binary+l": true, "ubinary": true, "binary+Fl": true,
		"text": false, "text+x": false, "utf8": false, "": false,
	} {
		if got := IsBinaryType(typ); got != want {
			t.Errorf("IsBinaryType(%q) = %v, want %v", typ, got, want)
		}
	}
}
