package main

import (
	"bytes"
	"encoding/json"
	"errors"
	"fmt"
	"io/fs"
	"os"
	"path/filepath"
	"reflect"
	"sort"
	"strings"
)

// recipes.json publishes every recipe's Steps table for programs to read
// (docs/conventions.md: Recipe data). The tables are the source; this file
// must match them.

const (
	recipesFile   = "recipes.json"
	recipesFormat = 1
	writeCommand  = "go run ./tools/check --write"
)

type recipesData struct {
	Format  int                `json:"format"`
	Levels  []string           `json:"levels"`
	Recipes map[string]*recipe `json:"recipes"`
}

// buildRecipes parses every recipe under root/skills. broken names the
// recipes whose tables are outside the vocabulary.
func buildRecipes(root string) (data *recipesData, broken []string, err error) {
	dirs, err := skillDirs(root)
	if err != nil {
		return nil, nil, err
	}
	data = &recipesData{Format: recipesFormat, Levels: levels, Recipes: map[string]*recipe{}}
	for _, d := range dirs {
		s, _ := readSkill(d)
		if s == nil {
			// Unreadable, so it may be a recipe: don't publish without it.
			broken = append(broken, filepath.Base(d))
			continue
		}
		if s.front.Kind != "recipe" {
			continue
		}
		r, findings := parseRecipe(s)
		if len(findings) > 0 {
			broken = append(broken, s.front.Name)
		}
		if r != nil {
			data.Recipes[s.front.Name] = r
		}
	}
	return data, broken, nil
}

// encodeRecipes writes data the one way the file is ever written, so a
// rewrite of unchanged tables is byte-identical.
func encodeRecipes(data *recipesData) ([]byte, error) {
	var buf bytes.Buffer
	enc := json.NewEncoder(&buf)
	enc.SetEscapeHTML(false)
	enc.SetIndent("", "  ")
	if err := enc.Encode(data); err != nil {
		return nil, err
	}
	return buf.Bytes(), nil
}

// writeRecipes rewrites root/recipes.json from the tables. It writes
// nothing while a table is outside the vocabulary.
func writeRecipes(root string) error {
	data, broken, err := buildRecipes(root)
	if err != nil {
		return err
	}
	if len(broken) > 0 {
		return fmt.Errorf("%s not written: fix %s first", recipesFile, strings.Join(broken, ", "))
	}
	raw, err := encodeRecipes(data)
	if err != nil {
		return err
	}
	return os.WriteFile(filepath.Join(root, recipesFile), raw, 0o644)
}

// checkRecipesData fails when root/recipes.json isn't what the tables
// produce, naming each recipe and step that differs.
func checkRecipesData(root string) []Finding {
	path := filepath.Join(root, recipesFile)
	fail := func(format string, args ...any) []Finding {
		return []Finding{{Path: path, Rule: "recipes-data",
			Msg: fmt.Sprintf(format, args...) + "; rewrite it with: " + writeCommand}}
	}
	want, broken, err := buildRecipes(root)
	if err != nil {
		return fail("can't read the recipes: %v", err)
	}
	if len(broken) > 0 {
		return nil // the table's own findings come first; the file is judged once they're fixed
	}
	wantRaw, err := encodeRecipes(want)
	if err != nil {
		return fail("can't encode the recipes: %v", err)
	}
	gotRaw, err := os.ReadFile(path)
	switch {
	case errors.Is(err, fs.ErrNotExist):
		return fail("file is missing")
	case err != nil:
		return fail("%v", err)
	case bytes.Equal(gotRaw, wantRaw):
		return nil
	}

	var got recipesData
	if err := json.Unmarshal(gotRaw, &got); err != nil {
		return fail("invalid JSON: %v", err)
	}
	var diffs []string
	names := map[string]bool{}
	for n := range want.Recipes {
		names[n] = true
	}
	for n := range got.Recipes {
		names[n] = true
	}
	sorted := make([]string, 0, len(names))
	for n := range names {
		sorted = append(sorted, n)
	}
	sort.Strings(sorted)
	for _, name := range sorted {
		w, g := want.Recipes[name], got.Recipes[name]
		switch {
		case g == nil:
			diffs = append(diffs, name+" is not in the file")
			continue
		case w == nil:
			diffs = append(diffs, name+" is in the file but is not a recipe")
			continue
		}
		for i := 0; i < len(w.Steps) || i < len(g.Steps); i++ {
			if i >= len(w.Steps) || i >= len(g.Steps) || !reflect.DeepEqual(w.Steps[i], g.Steps[i]) {
				diffs = append(diffs, fmt.Sprintf("%s step %d", name, i+1))
			}
		}
		if !reflect.DeepEqual(w.Routes, g.Routes) {
			diffs = append(diffs, name+" routes")
		}
	}
	if len(diffs) == 0 {
		return fail("differs from the tables in its format, levels or layout")
	}
	var out []Finding
	for _, d := range diffs {
		out = append(out, fail("differs from the Steps table: %s", d)...)
	}
	return out
}
