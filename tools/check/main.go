// Command check validates the fab plugin: skills, recipes, and manifests.
// Rules are defined in docs/conventions.md. Run from the repo root:
//
//	go run ./tools/check          # validate
//	go run ./tools/check --write  # rewrite recipes.json first
//	go run ./tools/check --release-tag <before> <after>  # what a push to main releases
package main

import (
	"flag"
	"fmt"
	"os"
	"path/filepath"
	"sort"
)

func main() {
	root := flag.String("root", ".", "repo root")
	write := flag.Bool("write", false, "rewrite "+recipesFile+" from the recipes' Steps tables, then check")
	release := flag.Bool("release-tag", false, "with <before> <after>: print the tag and commit a push of that range to main should release, or nothing")
	flag.Parse()

	if *release {
		if flag.NArg() != 2 {
			fmt.Fprintln(os.Stderr, "check: --release-tag takes <before> <after>")
			os.Exit(2)
		}
		answer, err := releaseTag(*root, flag.Arg(0), flag.Arg(1))
		if err != nil {
			fmt.Fprintln(os.Stderr, "check:", err)
			os.Exit(2)
		}
		if answer != "" {
			fmt.Println(answer)
		}
		return
	}

	writeFailed := false
	if *write {
		if err := writeRecipes(*root); err != nil {
			fmt.Fprintln(os.Stderr, "check:", err)
			writeFailed = true
		}
	}

	findings, err := run(*root)
	if err != nil {
		fmt.Fprintln(os.Stderr, "check:", err)
		os.Exit(2)
	}
	errors := 0
	for _, f := range findings {
		fmt.Println(f)
		if !f.Warn {
			errors++
		}
	}
	if writeFailed && errors == 0 {
		os.Exit(2)
	}
	if errors > 0 {
		fmt.Printf("check: %d error(s)\n", errors)
		os.Exit(1)
	}
	fmt.Println("check: ok")
}

// run checks every skill directory under root/skills.
func run(root string) ([]Finding, error) {
	dirs, err := skillDirs(root)
	if err != nil {
		return nil, err
	}
	var findings []Finding
	for _, d := range dirs {
		findings = append(findings, checkSkill(d)...)
	}
	findings = append(findings, checkRepo(root, dirs)...)
	return findings, nil
}

func skillDirs(root string) ([]string, error) {
	entries, err := os.ReadDir(filepath.Join(root, "skills"))
	if err != nil {
		return nil, err
	}
	var dirs []string
	for _, e := range entries {
		if e.IsDir() {
			dirs = append(dirs, filepath.Join(root, "skills", e.Name()))
		}
	}
	sort.Strings(dirs)
	return dirs, nil
}
