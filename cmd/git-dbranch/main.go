package main

import (
	"fmt"
	"os"
	"os/exec"
	"strings"

	"github.com/caffelatte23/git-extension/internal/ui"
)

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

	if len(branchNames) == 0 {
		fmt.Println("Error: Not Found deletable branch")
		os.Exit(1)
	}

	selected, err := ui.SpawnSelector(branchNames)
	if err != nil {
		fmt.Fprintln(os.Stderr, "Failed to choice branches:", err)
		os.Exit(1)
	}

	if err := deleteBranches(selected); err != nil {
		fmt.Fprintln(os.Stderr, "Failed to delete Git branches:", err)
		os.Exit(1)
	}
}

type branch struct {
	name    string
	current bool
}

func getBranches() ([]branch, error) {
	out, err := exec.Command("git", "for-each-ref", "--format=%(if)%(HEAD)%(then)*%(end)%(refname:lstrip=2)", "refs/heads").Output()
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
	if len(branches) == 0 {
		return nil
	}
	args := append([]string{"branch", "-d", "--"}, branches...)
	cmd := exec.Command("git", args...)
	cmd.Stdout = os.Stdout
	cmd.Stderr = os.Stderr
	return cmd.Run()
}
