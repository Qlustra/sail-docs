package main

import (
	"reflect"
	"testing"
)

func TestExploreDispatchAndLiveState(t *testing.T) {
	chart := &ReleaseChart{
		Bundle: GroupTask{Label: "artifacts"},
	}
	events, err := run(chart)
	if err != nil {
		t.Fatal(err)
	}

	want := []string{
		"special:/build/compile",
		"run:/package",
		"group:/bundle (artifacts)",
	}
	if !reflect.DeepEqual(events, want) {
		t.Fatalf("events = %v, want %v", events, want)
	}
	if chart.Build.Compile.Ran != "special:/build/compile" {
		t.Fatalf("Compile.Ran = %q, want %q", chart.Build.Compile.Ran, "special:/build/compile")
	}
	if chart.Package.Ran != "run:/package" {
		t.Fatalf("Package.Ran = %q, want %q", chart.Package.Ran, "run:/package")
	}
	if chart.Bundle.Ran != "" {
		t.Fatalf("Bundle.Ran = %q, want empty (group rule should bypass leaf Runnable)", chart.Bundle.Ran)
	}
}
