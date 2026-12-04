package tools

import (
	"os"
	"slices"
	"testing"

	herrors "dari/harness/errors"
)

func TestAvailability(t *testing.T) {
	cases := []struct {
		name         string
		availability Availability
		want         []string
	}{
		{"offers every tool with a workspace and a broker", Availability{Workspace: true, Broker: true}, Names()},
		{"offers only bash without a broker", Availability{Workspace: true}, []string{"bash"}},
		{"offers broker tools that need no files without a workspace", Availability{Broker: true}, []string{"account", "cancel_order", "place_order", "quote"}},
		{"offers nothing without either", Availability{}, []string{}},
	}
	for _, c := range cases {
		t.Run(c.name, func(t *testing.T) {
			if got := c.availability.Available(); !slices.Equal(got, c.want) {
				t.Fatalf("got %v, want %v", got, c.want)
			}
		})
	}
}

func TestMissingNamesEveryRequirement(t *testing.T) {
	if got := (Availability{}).Missing("bars"); got != "model workspace and a broker" {
		t.Fatalf("got %q", got)
	}
}

func TestPrepareWorkspace(t *testing.T) {
	serverDir := t.TempDir()
	if _, err := PrepareWorkspace(serverDir, serverDir); !herrors.HasCode(err, herrors.ToolSetup) {
		t.Fatalf("err = %v", err)
	}
	workspace, err := PrepareWorkspace(t.TempDir()+"/new/model-workspace", serverDir)
	if err != nil {
		t.Fatal(err)
	}
	for _, dir := range []string{OutputsDir, DataDir} {
		if !isDir(workspace + "/" + dir) {
			t.Fatalf("%s was not created", dir)
		}
	}
}

func isDir(path string) bool {
	info, err := os.Stat(path)
	return err == nil && info.IsDir()
}
