package main

import (
	"encoding/json"
	"fmt"
	"os/exec"
	"strings"
)

// versionFile is the manifest whose version decides a release. The check
// keeps the other two manifests equal to it.
const versionFile = ".claude-plugin/plugin.json"

// releaseTag says what a push of before..after to main should release:
// "v<version> <after>" when the plugin version at after differs from the one
// at before and that tag doesn't exist yet, "" otherwise. Anything it can't
// read is an error, never "".
func releaseTag(root, before, after string) (string, error) {
	shallow, err := git(root, "rev-parse", "--is-shallow-repository")
	if err != nil {
		return "", err
	}
	if shallow == "true" {
		return "", fmt.Errorf("this clone is shallow: a release decision needs full history and tags")
	}
	was, err := versionAt(root, before)
	if err != nil {
		return "", err
	}
	is, err := versionAt(root, after)
	if err != nil {
		return "", err
	}
	if was == is {
		return "", nil
	}
	sha, err := git(root, "rev-parse", "--verify", after+"^{commit}")
	if err != nil {
		return "", err
	}
	tag := "v" + is
	found, err := git(root, "tag", "--list", tag)
	if err != nil {
		return "", err
	}
	if found != "" {
		return "", nil
	}
	return tag + " " + sha, nil
}

func versionAt(root, commit string) (string, error) {
	raw, err := git(root, "show", commit+":"+versionFile)
	if err != nil {
		return "", err
	}
	var m struct {
		Version string `json:"version"`
	}
	if err := json.Unmarshal([]byte(raw), &m); err != nil {
		return "", fmt.Errorf("%s at %s: %v", versionFile, commit, err)
	}
	if m.Version == "" {
		return "", fmt.Errorf("%s at %s has no version", versionFile, commit)
	}
	return m.Version, nil
}

func git(root string, args ...string) (string, error) {
	cmd := exec.Command("git", args...)
	cmd.Dir = root
	out, err := cmd.CombinedOutput()
	if err != nil {
		return "", fmt.Errorf("git %s: %v: %s", strings.Join(args, " "), err, strings.TrimSpace(string(out)))
	}
	return strings.TrimSpace(string(out)), nil
}
