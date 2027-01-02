package main

import (
	"strings"
	"testing"
)

// recipeTable is a valid Steps table for a recipe named "go".
const recipeTable = `| # | Step | Skill | Gate | Held through | go adds |
|---|---|---|---|---|---|
| 1 | Plan | fab:plan | kept, after fab:review | ask-key | The review is of the plan. |
| 2 | Size | go | a question, when too big | ask-key | |
| 3 | Tidy | fab:plan (its diff), fab:plan (sync) | picks kept; final at 4 | ask-key | |
| 4 | End | go | kept | ask-key | |
`

// recipeRepo is validRepo with the recipe's Steps section replaced by body.
func recipeRepo(body string) map[string]string {
	files := validRepo()
	files["skills/go/SKILL.md"] = "---\nname: go\nkind: recipe\ndescription: Demo. Use when testing.\n---\n\n# Demo\n\n" +
		"Run this only when the user named go; otherwise stop.\n\n## Steps\n\n" + body +
		"\n## Rules\n\n" + overrideLine("go") + "\n"
	return files
}

func recipeFindings(t *testing.T, body string) []Finding {
	t.Helper()
	findings, err := run(writeRepo(t, recipeRepo(body)))
	if err != nil {
		t.Fatal(err)
	}
	var out []Finding
	for _, f := range findings {
		if strings.HasPrefix(f.Rule, "recipe-") && f.Rule != "recipe-named" {
			out = append(out, f)
		}
	}
	return out
}

func TestRecipeTableInTheFixedVocabularyPasses(t *testing.T) {
	for _, f := range recipeFindings(t, recipeTable) {
		t.Errorf("unexpected finding: %s", f)
	}
}

func TestRecipeTableWithRoutesPasses(t *testing.T) {
	body := recipeTable + "\n- **Route `bug`** (a bug report): rows 1, 3–4.\n- **Route `change`** (anything else): rows 2-4.\n"
	for _, f := range recipeFindings(t, body) {
		t.Errorf("unexpected finding: %s", f)
	}
}

func TestRecipeWithoutAStepsTableFails(t *testing.T) {
	got := recipeFindings(t, "1. Run fab:plan.\n")
	if len(got) != 1 || !strings.Contains(got[0].Msg, "# | Step | Skill | Gate | Held through | go adds") {
		t.Fatalf("want one finding naming the columns, got %v", got)
	}
}

func TestRecipeTableRejectsCellsOutsideTheVocabulary(t *testing.T) {
	cases := []struct {
		name, old, new, want string
	}{
		{"wrong columns", "| Held through |", "| Kept at |", "columns must be"},
		{"skill that is neither the recipe nor fab:<skill>", "| fab:plan | kept, after", "| the plan skill | kept, after", "the recipe's own name, or fab:<skill>"},
		{"gate outside the forms", "| kept | ask-key |", "| kept, mostly | ask-key |", "picks kept; final at <N>"},
		{"held through outside the levels", "| kept | ask-key |", "| kept | ask-some |", "ask-all, ask-key, hands-off"},
		{"a held gate with no level", "| kept | ask-key |", "| kept | - |", "only a skipped gate takes -"},
		{"an empty step name", "| 4 | End |", "| 4 |  |", "step name is empty"},
		{"a repeated step name", "| 4 | End |", "| 4 | Plan |", `step name "Plan" is used twice`},
		{"numbers out of order", "| 4 | End |", "| 5 | End |", "rows must be numbered 1, 2, 3"},
		{"final at a missing row", "final at 4 |", "final at 9 |", "final at 9 names no row"},
		{"final at row zero", "final at 4 |", "final at 0 |", "final at 0 names no row"},
		{"two final forms at once", "picks kept; final at 4 |", "picks kept; final at 4; others skipped |", "picks kept; final at <N>"},
		{"a pipe inside a cell", "The review is of the plan.", "Run `a | b`.", "a cell can't contain |"},
		{"no separator row", "|---|---|---|---|---|---|\n", "", "must be followed by a |---| row"},
	}
	for _, c := range cases {
		t.Run(c.name, func(t *testing.T) {
			if !strings.Contains(recipeTable, c.old) {
				t.Fatalf("fixture has no %q", c.old)
			}
			got := recipeFindings(t, strings.Replace(recipeTable, c.old, c.new, 1))
			if len(got) == 0 {
				t.Fatalf("want a finding containing %q, got none", c.want)
			}
			for _, f := range got {
				if strings.Contains(f.Msg, c.want) {
					return
				}
			}
			t.Fatalf("want a finding containing %q, got %v", c.want, got)
		})
	}
}

func TestRecipeSkippedGateTakesNoLevel(t *testing.T) {
	ok := strings.Replace(recipeTable, "| kept | ask-key |", "| skipped | - |", 1)
	for _, f := range recipeFindings(t, ok) {
		t.Errorf("unexpected finding: %s", f)
	}
	bad := strings.Replace(recipeTable, "| kept | ask-key |", "| skipped | ask-key |", 1)
	if got := recipeFindings(t, bad); len(got) != 1 || !strings.Contains(got[0].Msg, "a skipped gate takes -") {
		t.Fatalf("want one finding about the skipped gate, got %v", got)
	}
}

func TestRecipeRouteNamingAMissingRowFails(t *testing.T) {
	got := recipeFindings(t, recipeTable+"\n- **Route `bug`** (a bug report): rows 1, 7.\n")
	if len(got) != 1 || !strings.Contains(got[0].Msg, "route bug names row 7") {
		t.Fatalf("want one finding about row 7, got %v", got)
	}
}

func TestTheRepoRecipesAreInTheFixedVocabulary(t *testing.T) {
	findings, err := run("../..")
	if err != nil {
		t.Fatal(err)
	}
	for _, f := range findings {
		if strings.HasPrefix(f.Rule, "recipe-") {
			t.Errorf("unexpected finding: %s", f)
		}
	}
	for _, name := range []string{"bigdev", "tinydev"} {
		s, _ := readSkill("../../skills/" + name)
		if s == nil {
			t.Fatalf("no recipe %s", name)
		}
		r, fs := parseRecipe(s)
		if r == nil || len(r.Steps) == 0 {
			t.Fatalf("%s: no steps parsed: %v", name, fs)
		}
	}
}

func TestRecipeWithTwoTablesOrNoRowsFails(t *testing.T) {
	header := "| # | Step | Skill | Gate | Held through | go adds |\n|---|---|---|---|---|---|\n"
	if got := recipeFindings(t, recipeTable+"\nAlso:\n\n"+header+"| 1 | Other | go | kept | ask-all | |\n"); len(got) != 1 || !strings.Contains(got[0].Msg, "one table") {
		t.Fatalf("want one finding about the second table, got %v", got)
	}
	split := strings.Replace(recipeTable, "| 3 | Tidy", "\n| 3 | Tidy", 1)
	if got := recipeFindings(t, split); len(got) == 0 || !strings.Contains(got[0].Msg+got[len(got)-1].Msg, "no blank line") {
		t.Fatalf("want a finding about the blank line inside the table, got %v", got)
	}
	if got := recipeFindings(t, header); len(got) != 1 || !strings.Contains(got[0].Msg, "no rows") {
		t.Fatalf("want one finding about the empty table, got %v", got)
	}
	// A header with nothing after it is a finding, not a crash.
	if got := recipeFindings(t, "| # | Step | Skill | Gate | Held through | go adds |"); len(got) != 1 {
		t.Fatalf("want one finding, got %v", got)
	}
}

func TestRecipeRejectsBrokenRouteLines(t *testing.T) {
	cases := map[string]string{
		"- **Route `bug`** (a bug report): rows 1, 4":                                        "route line",
		"- **Route `Bug`** (a bug report): rows 1, 4.":                                       "route line",
		"* **Route `bug`** (a bug report): rows 1, 4.":                                       "route line",
		"- Route `bug` (a bug report): rows 1, 4.":                                           "route line",
		"- **Route `bug`** (a bug report): rows 4-1.":                                        "runs backwards",
		"- **Route `bug`** (a bug report): rows 1, 1-2.":                                     "names row 1 twice",
		"- **Route `bug`** (a bug report): rows 1-99999999999999999999.":                     "the table doesn't have",
		"- **Route `bug`** (a bug report): rows 1.\n- **Route `bug`** (anything): rows 2-4.": "listed twice",
	}
	for line, want := range cases {
		got := recipeFindings(t, recipeTable+"\n"+line+"\n")
		if len(got) != 1 || !strings.Contains(got[0].Msg, want) {
			t.Errorf("%q: want one finding containing %q, got %v", line, want, got)
		}
	}
}
