package main

import (
	"encoding/json"
	"os"
	"path/filepath"
	"strings"
	"testing"
)

func dataFindings(t *testing.T, root string) []Finding {
	t.Helper()
	findings, err := run(root)
	if err != nil {
		t.Fatal(err)
	}
	var out []Finding
	for _, f := range findings {
		if f.Rule == "recipes-data" {
			out = append(out, f)
		}
	}
	return out
}

func TestWrittenRecipesFileMatchesAndRewritingChangesNothing(t *testing.T) {
	files := recipeRepo(recipeTable)
	files[recipesFile] = "{}\n"
	root := writeRepo(t, files)
	if err := writeRecipes(root); err != nil {
		t.Fatal(err)
	}
	first, _ := os.ReadFile(filepath.Join(root, recipesFile))
	all, err := run(root)
	if err != nil {
		t.Fatal(err)
	}
	for _, f := range all {
		if !f.Warn {
			t.Errorf("after --write the whole check should pass, got %s", f)
		}
	}
	if err := writeRecipes(root); err != nil {
		t.Fatal(err)
	}
	second, _ := os.ReadFile(filepath.Join(root, recipesFile))
	if string(first) != string(second) {
		t.Fatal("writing twice changed the file")
	}
}

func TestMissingRecipesFileFailsWithTheCommand(t *testing.T) {
	root := writeRepo(t, recipeRepo(recipeTable))
	if err := os.Remove(filepath.Join(root, recipesFile)); err != nil {
		t.Fatal(err)
	}
	got := dataFindings(t, root)
	if len(got) != 1 || !strings.Contains(got[0].Msg, "go run ./tools/check --write") {
		t.Fatalf("want one finding naming the command, got %v", got)
	}
}

func TestChangedTableCellFailsNamingTheRecipeAndStep(t *testing.T) {
	root := writeRepo(t, recipeRepo(recipeTable))
	changed := recipeRepo(strings.Replace(recipeTable, "| 4 | End | go | kept | ask-key |", "| 4 | End | go | kept | ask-all |", 1))
	if err := os.WriteFile(filepath.Join(root, "skills/go/SKILL.md"), []byte(changed["skills/go/SKILL.md"]), 0o644); err != nil {
		t.Fatal(err)
	}
	got := dataFindings(t, root)
	if len(got) != 1 {
		t.Fatalf("want one finding, got %v", got)
	}
	for _, want := range []string{"go step 4", "go run ./tools/check --write"} {
		if !strings.Contains(got[0].Msg, want) {
			t.Errorf("finding %q should contain %q", got[0].Msg, want)
		}
	}
}

func TestChangedRouteFailsNamingTheRecipe(t *testing.T) {
	body := recipeTable + "\n- **Route `bug`** (a bug report): rows 1, 4.\n"
	root := writeRepo(t, recipeRepo(body))
	changed := recipeRepo(strings.Replace(body, "rows 1, 4.", "rows 1, 3–4.", 1))
	if err := os.WriteFile(filepath.Join(root, "skills/go/SKILL.md"), []byte(changed["skills/go/SKILL.md"]), 0o644); err != nil {
		t.Fatal(err)
	}
	got := dataFindings(t, root)
	if len(got) != 1 || !strings.Contains(got[0].Msg, "go routes") {
		t.Fatalf("want one finding naming go's routes, got %v", got)
	}
}

// The repo's own file, read the way a program would.
func TestTheRepoRecipesFile(t *testing.T) {
	if got := dataFindings(t, "../.."); len(got) != 0 {
		t.Fatalf("recipes.json is stale: %v", got)
	}
	raw, err := os.ReadFile("../../" + recipesFile)
	if err != nil {
		t.Fatal(err)
	}
	if !strings.HasPrefix(string(raw), "{\n  \"format\": 1,\n  \"levels\": [\n    \"ask-all\",\n    \"ask-key\",\n    \"hands-off\"\n  ],") {
		t.Fatalf("file should open with format 1 and the three levels, got %.120q", raw)
	}
	var data struct {
		Recipes map[string]struct {
			Routes []struct {
				Name string
				Rows []int
			}
			Steps []struct {
				N      int
				Name   string
				Skills []struct{ Name, Mode string }
				Own    bool
				Gate   struct {
					Kind    string
					Review  bool
					FinalAt int
					Picks   bool
				}
				HeldThrough string
				Adds        string
			}
		}
	}
	if err := json.Unmarshal(raw, &data); err != nil {
		t.Fatal(err)
	}

	big := data.Recipes["bigdev"]
	if len(big.Steps) != 16 {
		t.Fatalf("bigdev has %d steps, want 16", len(big.Steps))
	}
	if s := big.Steps[4]; s.N != 5 || len(s.Skills) != 1 || s.Skills[0].Name != "spec" || s.Gate.Kind != "kept" || !s.Gate.Review || s.HeldThrough != "ask-key" {
		t.Errorf("bigdev step 5 should run spec, reviewed first, held through ask-key: %+v", s)
	}
	if s := big.Steps[5]; len(s.Skills) != 1 || s.Skills[0].Mode != "reuse" || !strings.Contains(s.Adds, "Skipped when there's no UI") {
		t.Errorf("bigdev step 6 should run ui-kit (reuse) and carry its condition: %+v", s)
	}
	if s := big.Steps[6]; s.Name != "Design" || s.HeldThrough != "ask-key" {
		t.Errorf("bigdev step 7 should be Design, held through ask-key: %+v", s)
	}
	if s := big.Steps[9]; s.Gate.Kind != "final" || s.Gate.FinalAt != 15 || !s.Gate.Picks {
		t.Errorf("bigdev step 10 should hold picks and wait for step 15: %+v", s)
	}
	if s := big.Steps[14]; !s.Own {
		t.Errorf("bigdev step 15 is the recipe's own: %+v", s)
	}
	if len(big.Routes) != 1 || big.Routes[0].Name != "all" || mustJSON(big.Routes[0].Rows) != "[1,2,3,4,5,6,7,8,9,10,11,12,13,14,15,16]" {
		t.Errorf("bigdev should have one route with every row: %+v", big.Routes)
	}

	tiny := data.Recipes["tinydev"]
	want := map[string][]int{"bug": {1, 9, 11, 12, 13}, "change": {2, 3, 4, 5, 6, 7, 8, 9, 10, 11, 12, 13}}
	if len(tiny.Routes) != 2 {
		t.Fatalf("tinydev has %d routes, want 2", len(tiny.Routes))
	}
	for i, name := range []string{"bug", "change"} {
		if r := tiny.Routes[i]; r.Name != name || mustJSON(r.Rows) != mustJSON(want[name]) {
			t.Errorf("tinydev route %d = %s %s, want %s %s", i, r.Name, mustJSON(r.Rows), name, mustJSON(want[name]))
		}
	}
}

func mustJSON(v any) string {
	b, _ := json.Marshal(v)
	return string(b)
}

func TestWriteRefusesWhileATableIsBroken(t *testing.T) {
	root := writeRepo(t, recipeRepo(recipeTable))
	before, _ := os.ReadFile(filepath.Join(root, recipesFile))
	broken := recipeRepo(strings.Replace(recipeTable, "| kept | ask-key |", "| kept, mostly | ask-key |", 1))
	if err := os.WriteFile(filepath.Join(root, "skills/go/SKILL.md"), []byte(broken["skills/go/SKILL.md"]), 0o644); err != nil {
		t.Fatal(err)
	}
	if err := writeRecipes(root); err == nil || !strings.Contains(err.Error(), "go") {
		t.Fatalf("want a refusal naming the recipe, got %v", err)
	}
	after, _ := os.ReadFile(filepath.Join(root, recipesFile))
	if string(before) != string(after) {
		t.Fatal("the file changed although the table is broken")
	}
}
