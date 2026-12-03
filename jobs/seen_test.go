package jobs

import (
	"maps"
	"path/filepath"
	"testing"
)

func TestSeenNew(t *testing.T) {
	seen := Seen{"https://a": true}
	list := []Job{{URL: "https://a"}, {URL: "https://b"}}

	fresh := seen.New(list)

	if len(fresh) != 1 || fresh[0].URL != "https://b" {
		t.Fatalf("New() = %v, want only https://b", fresh)
	}
	if !seen["https://b"] {
		t.Error("https://b should now be marked as seen")
	}
}

func TestSeenSaveAndLoad(t *testing.T) {
	path := filepath.Join(t.TempDir(), "seen.json")

	empty, err := LoadSeen(path)
	if err != nil || len(empty) != 0 {
		t.Fatalf("LoadSeen(missing file) = %v, %v; want empty, nil", empty, err)
	}

	want := Seen{"https://a": true, "https://b": true}
	if err := want.Save(path); err != nil {
		t.Fatal(err)
	}

	got, err := LoadSeen(path)
	if err != nil {
		t.Fatal(err)
	}
	if !maps.Equal(got, want) {
		t.Errorf("LoadSeen() = %v, want %v", got, want)
	}
}
