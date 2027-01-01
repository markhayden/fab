package main

import (
	"encoding/json"
	"fmt"
	"os/exec"
	"regexp"
	"strconv"
	"strings"
)

// versionFile is the manifest whose version decides a release. The check
// keeps the other two manifests equal to it.
const versionFile = ".claude-plugin/plugin.json"

// releaseTag says what a push of before..after to main should release:
// "v<version> <after>" when the plugin version at after is higher than the
// one at before and that tag doesn't exist yet, here or on origin, and ""
// otherwise. Anything it can't read is an error, never "".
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
	if !higher(is, was) {
		return "", nil
	}
	sha, err := git(root, "rev-parse", "--verify", after+"^{commit}")
	if err != nil {
		return "", err
	}
	tag := "v" + is.text
	if _, err := git(root, "rev-parse", "--verify", "--quiet", "refs/tags/"+tag); err == nil {
		return "", nil
	}
	// A clone fetched without tags doesn't know what is released: ask origin.
	if _, err := git(root, "remote", "get-url", "origin"); err == nil {
		found, err := git(root, "ls-remote", "--tags", "origin", "refs/tags/"+tag)
		if err != nil {
			return "", err
		}
		if found != "" {
			return "", nil
		}
	}
	return tag + " " + sha, nil
}

type version struct {
	text string
	n    [3]int
}

var versionForm = regexp.MustCompile(`^(0|[1-9]\d*)\.(0|[1-9]\d*)\.(0|[1-9]\d*)$`)

func higher(a, b version) bool {
	for i := range a.n {
		if a.n[i] != b.n[i] {
			return a.n[i] > b.n[i]
		}
	}
	return false
}

func versionAt(root, commit string) (version, error) {
	raw, err := git(root, "show", commit+":"+versionFile)
	if err != nil {
		return version{}, err
	}
	var m struct {
		Version string `json:"version"`
	}
	if err := json.Unmarshal([]byte(raw), &m); err != nil {
		return version{}, fmt.Errorf("%s at %s: %v", versionFile, commit, err)
	}
	parts := versionForm.FindStringSubmatch(m.Version)
	if parts == nil {
		return version{}, fmt.Errorf("%s at %s: version %q must be <major>.<minor>.<patch>", versionFile, commit, m.Version)
	}
	v := version{text: m.Version}
	for i := range v.n {
		if v.n[i], err = strconv.Atoi(parts[i+1]); err != nil {
			return version{}, fmt.Errorf("%s at %s: version %q: %v", versionFile, commit, m.Version, err)
		}
	}
	return v, nil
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
