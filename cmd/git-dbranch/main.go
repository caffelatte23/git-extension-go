package main

import (
	"fmt"
	"os"
	"os/exec"
	"strings"

	"github.com/caffelatte23/git-extension/internal/ui"
)

type branch struct {
	name    string
	current bool
}

func getBranches() ([]branch, error) {
	out, err := exec.Command("git", "for-each-ref", "--format=%(if)%(HEAD)%(then)*%(end)%(refname:short)", "refs/heads").Output()
	if err != nil {
		return nil, err
	}
	var branches []branch
	for line := range strings.Lines(string(out)) {
		branchName, isHead := strings.CutPrefix(strings.TrimRight(line, "\r\n"), "*")
		branches = append(branches, branch{name: branchName, current: isHead})
	}
	return branches, nil
}

func deleteBranches(branches []string) error {
	args := append([]string{"branch", "-d", "--"}, branches...)
	_, err := exec.Command("git", args...).Output()
	return err
}

func main() {
	branches, err := getBranches()
	if err != nil {
		fmt.Fprintln(os.Stderr, "Failed to list Git branches:", err)
		os.Exit(1)
	}
	branchNames := make([]string, 0, len(branches))
	for _, branch := range branches {
		if !branch.current {
			branchNames = append(branchNames, branch.name)
		}
	}
	selected, err := ui.SpawnSelector(branchNames)
	if err != nil {
		fmt.Fprintln(os.Stderr, "Failed to choice branches:", err)
		os.Exit(1)
	}

	deleteBranches(selected)
}
