package main

import (
	"os/exec"
	"path/filepath"
	"runtime"
	"slices"
	"testing"
)

func TestMainFileBuildsOnItsOwn(t *testing.T) {
	goTool := filepath.Join(runtime.GOROOT(), "bin", "go")
	binary := filepath.Join(t.TempDir(), "git-dbranch.exe")
	if output, err := exec.Command(goTool, "build", "-o", binary, "main.go").CombinedOutput(); err != nil {
		t.Fatalf("go build main.go: %v\n%s", err, output)
	}
}

func TestGetBranchesWithMatchingTag(t *testing.T) {
	if _, err := exec.LookPath("git"); err != nil {
		t.Skip("Git is unavailable")
	}
	t.Chdir(t.TempDir())
	git := func(args ...string) {
		t.Helper()
		if out, err := exec.Command("git", args...).CombinedOutput(); err != nil {
			t.Fatalf("git %v: %v\n%s", args, err, out)
		}
	}
	git("init", "-b", "main")
	git("-c", "user.name=Test", "-c", "user.email=test@example.invalid", "commit", "--allow-empty", "--no-gpg-sign", "-m", "initial")
	git("branch", "topic/nested")
	git("tag", "--no-sign", "topic/nested")

	got, err := getBranches()
	if err != nil {
		t.Fatal(err)
	}
	want := []branch{{name: "main", current: true}, {name: "topic/nested"}}
	if !slices.Equal(got, want) {
		t.Fatalf("getBranches() = %+v, want %+v", got, want)
	}
}

func TestDeleteBranchesWithEmptySelection(t *testing.T) {
	t.Chdir(t.TempDir())
	if err := deleteBranches(nil); err != nil {
		t.Fatalf("deleteBranches(nil): %v", err)
	}
}
