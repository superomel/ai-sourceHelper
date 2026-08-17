package sourcev1

import "testing"

func TestGeneratedTypesCompile(t *testing.T) {
	entry := &SourceEntry{
		Id:   "work",
		Name: "Work",
		Path: "/tmp/work.env",
	}

	req := &AddSourceRequest{Entry: entry}
	if req.GetEntry().GetId() != "work" {
		t.Fatalf("entry id = %q, want work", req.GetEntry().GetId())
	}
}
