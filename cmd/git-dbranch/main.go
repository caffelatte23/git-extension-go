package main

import (
	"fmt"
	"os"
	"os/exec"
	"strings"

	"github.com/caffelatte23/git-extension/internal/ui"
)

func PrintBranches() ([]string, error) {
	out, err := exec.Command("git", "for-each-ref", "--format=%(refname:short)", "refs/heads").Output()
	if err != nil {
		return nil, err
	}
	var branches []string
	for line := range strings.Lines(string(out)) {
		branches = append(branches, strings.TrimSpace(line))
	}
	return branches, nil
}

func main() {
	branches, err := PrintBranches()
	if err != nil {
		fmt.Fprintln(os.Stderr, "Failed to list Git branches:", err)
		os.Exit(1)
	}
	ui.SpawnSelector(branches)
}
