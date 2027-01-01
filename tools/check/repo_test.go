package main

import (
	"os"
	"path/filepath"
	"strings"
	"testing"
)

// skillMD builds a valid SKILL.md for name/kind with extra body text.
func skillMD(name, kind, extraFront, body string) string {
	sections := map[string][]string{
		"skill":  {"Inputs", "Process", "Output", "Done when"},
		"recipe": {"Rules", "Steps"},
	}[kind]
	var b strings.Builder
	b.WriteString("---\nname: " + name + "\nkind: " + kind + "\ndescription: Demo. Use when testing.\n" + extraFront + "---\n\n# Demo\n")
	if kind == "recipe" {
		b.WriteString("\nRun this only when the user named " + name + "; otherwise stop.\n")
	}
	for i, s := range sections {
		b.WriteString("\n## " + s + "\n\n")
		if i == 0 {
			b.WriteString(overrideLine(name) + "\n")
		}
		if s == "Steps" {
			b.WriteString("| # | Step | Skill | Gate | Held through | " + name + " adds |\n|---|---|---|---|---|---|\n| 1 | Run | " + name + " | kept | ask-all | |\n")
		}
	}
	b.WriteString("\n" + body + "\n")
	return b.String()
}

// validRepo is a minimal repo that passes every rule: a skill with a
// reference file and a link, and a recipe that references it.
func validRepo() map[string]string {
	return map[string]string{
		".claude-plugin/plugin.json":       `{"name":"fab","version":"0.1.0"}`,
		".codex-plugin/plugin.json":        `{"name":"fab","version":"0.1.0"}`,
		".antigravity-plugin/plugin.json":  `{"name":"fab","version":"0.1.0"}`,
		".claude-plugin/marketplace.json":  `{"name":"fab","plugins":[{"name":"fab","source":"./"}]}`,
		".agents/plugins/marketplace.json": `{"name":"fab","plugins":[{"name":"fab","source":{"source":"local","path":"./"}}]}`,
		"skills/plan/SKILL.md": skillMD("plan", "skill", "",
			"Read `references/format.md` when writing. See [format](references/format.md#top), [site](https://example.com), https://example.com/references/x.md and https://example.com/?file=references/x.md."),
		"skills/plan/references/format.md": "# Format\n",
		"skills/review/SKILL.md":           skillMD("review", "skill", "", ""),
		"skills/go/SKILL.md":               skillMD("go", "recipe", "", "1. Run fab:plan, using [its format](../plan/references/format.md)."),
	}
}

func writeRepo(t *testing.T, files map[string]string) string {
	t.Helper()
	root := t.TempDir()
	for rel, content := range files {
		p := filepath.Join(root, rel)
		if err := os.MkdirAll(filepath.Dir(p), 0o755); err != nil {
			t.Fatal(err)
		}
		if err := os.WriteFile(p, []byte(content), 0o644); err != nil {
			t.Fatal(err)
		}
	}
	// A fixture that doesn't bring its own recipes.json gets the one its
	// tables produce, so only tests about that file see findings for it.
	if _, own := files[recipesFile]; !own {
		_ = writeRecipes(root) // refused while a fixture's table is broken, which that test is about
	}
	return root
}

func TestRepoValid(t *testing.T) {
	findings, err := run(writeRepo(t, validRepo()))
	if err != nil {
		t.Fatal(err)
	}
	for _, f := range findings {
		t.Errorf("unexpected finding: %s", f)
	}
}

func TestCheckRepo(t *testing.T) {
	const del = "\x00delete"
	cases := []struct {
		name     string
		change   map[string]string // path → new content, or del
		wantRule string
		wantFile string // suffix of the reported path
	}{
		{"recipe not saying it runs only when named", map[string]string{
			"skills/go/SKILL.md": strings.Replace(skillMD("go", "recipe", "", "1. Run fab:plan."), "Run this only", "Run this", 1),
		}, "recipe-named", "go/SKILL.md"},
		{"recipe saying so only further down", map[string]string{
			"skills/go/SKILL.md": strings.Replace(skillMD("go", "recipe", "", "1. Run fab:plan."), "\nRun this only", "\nThe go flow.\n\nRun this only", 1),
		}, "recipe-named", "go/SKILL.md"},
		{"recipe naming a name with a trailing hyphen", map[string]string{
			"skills/go/SKILL.md": strings.Replace(skillMD("go", "recipe", "", "1. Run fab:plan."), "named go;", "named go-;", 1),
		}, "recipe-named", "go/SKILL.md"},
		{"recipe naming a longer name", map[string]string{
			"skills/go/SKILL.md": strings.Replace(skillMD("go", "recipe", "", "1. Run fab:plan."), "named go;", "named go-big;", 1),
		}, "recipe-named", "go/SKILL.md"},
		{"unknown skill reference", map[string]string{
			"skills/go/SKILL.md": skillMD("go", "recipe", "", "1. Run fab:nope."),
		}, "skill-ref", "go/SKILL.md"},
		{"broken relative link", map[string]string{
			"skills/plan/references/format.md": "See [missing](other.md).\n",
		}, "link", "plan/references/format.md"},
		{"broken cross-skill references link", map[string]string{
			"skills/go/SKILL.md": skillMD("go", "recipe", "", "1. Run fab:plan, using [its format](../plan/references/nope.md)."),
		}, "link", "go/SKILL.md"},
		{"missing dot-slash references path", map[string]string{
			"skills/plan/SKILL.md": skillMD("plan", "skill", "", "Read `./references/missing.md` first."),
		}, "references", "plan/SKILL.md"},
		{"missing cross-skill references path in text", map[string]string{
			"skills/go/SKILL.md": skillMD("go", "recipe", "", "1. Run fab:plan with `../plan/references/nope.md`."),
		}, "references", "go/SKILL.md"},
		{"missing references path after a colon", map[string]string{
			"skills/plan/SKILL.md": skillMD("plan", "skill", "", "Read:references/missing.md first."),
		}, "references", "plan/SKILL.md"},
		{"missing references file", map[string]string{
			"skills/plan/references/format.md": del,
		}, "references", "plan/SKILL.md"},
		{"forbidden string, case-insensitive", map[string]string{
			"skills/plan/references/format.md": "Call askuserquestion here.\n",
		}, "forbidden", "plan/references/format.md"},
		{"forbidden antigravity run_command", map[string]string{
			"skills/plan/references/format.md": "Use run_command here.\n",
		}, "forbidden", "plan/references/format.md"},
		{"forbidden antigravity ask_question", map[string]string{
			"skills/plan/references/format.md": "Use ask_question here.\n",
		}, "forbidden", "plan/references/format.md"},
		{"forbidden antigravity update_steps", map[string]string{
			"skills/plan/references/format.md": "Use update_steps here.\n",
		}, "forbidden", "plan/references/format.md"},
		{"forbidden antigravity invoke_subagent", map[string]string{
			"skills/plan/references/format.md": "Use invoke_subagent here.\n",
		}, "forbidden", "plan/references/format.md"},
		{"antigravity version empty", map[string]string{
			".antigravity-plugin/plugin.json": `{"name":"fab"}`,
		}, "manifest", ".antigravity-plugin/plugin.json"},
		{"forbidden string in non-markdown file", map[string]string{
			"skills/go/agents/openai.yaml": "# waffleoff\n",
		}, "forbidden", "go/agents/openai.yaml"},
		{"plugin versions differ", map[string]string{
			".codex-plugin/plugin.json": `{"name":"fab","version":"0.2.0"}`,
		}, "manifest", ".codex-plugin/plugin.json"},
		{"antigravity version differs", map[string]string{
			".antigravity-plugin/plugin.json": `{"name":"fab","version":"0.2.0"}`,
		}, "manifest", ".antigravity-plugin/plugin.json"},
		{"antigravity manifest missing", map[string]string{
			".antigravity-plugin/plugin.json": del,
		}, "manifest", ".antigravity-plugin/plugin.json"},
		{"plugin name wrong", map[string]string{
			".claude-plugin/plugin.json": `{"name":"ramrod","version":"0.1.0"}`,
		}, "manifest", ".claude-plugin/plugin.json"},
		{"plugin version empty", map[string]string{
			".claude-plugin/plugin.json":      `{"name":"fab"}`,
			".codex-plugin/plugin.json":       `{"name":"fab"}`,
			".antigravity-plugin/plugin.json": `{"name":"fab"}`,
		}, "manifest", "plugin.json"},
		{"first manifest broken, later ones still compared", map[string]string{
			".claude-plugin/plugin.json":      `{`,
			".antigravity-plugin/plugin.json": `{"name":"fab","version":"0.2.0"}`,
		}, "manifest", ".antigravity-plugin/plugin.json"},
		{"plugin.json missing", map[string]string{
			".codex-plugin/plugin.json": del,
		}, "manifest", ".codex-plugin/plugin.json"},
		{"plugin.json invalid", map[string]string{
			".claude-plugin/plugin.json": `{`,
		}, "manifest", ".claude-plugin/plugin.json"},
		{"claude catalog wrong source", map[string]string{
			".claude-plugin/marketplace.json": `{"plugins":[{"name":"fab","source":"./sub"}]}`,
		}, "catalog", ".claude-plugin/marketplace.json"},
		{"claude catalog missing", map[string]string{
			".claude-plugin/marketplace.json": del,
		}, "catalog", ".claude-plugin/marketplace.json"},
		{"codex catalog wrong name", map[string]string{
			".agents/plugins/marketplace.json": `{"plugins":[{"name":"other","source":{"source":"local","path":"./"}}]}`,
		}, "catalog", ".agents/plugins/marketplace.json"},
		{"codex catalog not local", map[string]string{
			".agents/plugins/marketplace.json": `{"plugins":[{"name":"fab","source":{"source":"git","path":"./"}}]}`,
		}, "catalog", ".agents/plugins/marketplace.json"},
	}
	for _, tc := range cases {
		t.Run(tc.name, func(t *testing.T) {
			files := validRepo()
			for p, c := range tc.change {
				if c == del {
					delete(files, p)
				} else {
					files[p] = c
				}
			}
			findings, err := run(writeRepo(t, files))
			if err != nil {
				t.Fatal(err)
			}
			for _, f := range findings {
				if f.Rule == tc.wantRule && strings.HasSuffix(filepath.ToSlash(f.Path), tc.wantFile) && !f.Warn {
					return
				}
			}
			t.Errorf("want error rule %q on *%s, got %v", tc.wantRule, tc.wantFile, findings)
		})
	}
}

// The T1 spike stubs live on as known-good fixtures for a skill and a recipe.
func TestSpikeStubsPass(t *testing.T) {
	for _, dir := range []string{"testdata/hello", "testdata/hello-recipe"} {
		for _, f := range append(checkSkill(dir), checkRecipe(dir)...) {
			t.Errorf("%s: unexpected finding: %s", dir, f)
		}
	}
}

func TestManifestEmptyFirstVersionIsNotBaseline(t *testing.T) {
	files := validRepo()
	files[".claude-plugin/plugin.json"] = `{"name":"fab"}`
	findings, err := run(writeRepo(t, files))
	if err != nil {
		t.Fatal(err)
	}
	if len(findings) != 1 || !strings.HasSuffix(filepath.ToSlash(findings[0].Path), ".claude-plugin/plugin.json") {
		t.Fatalf("want only the empty-version finding on .claude-plugin/plugin.json, got %v", findings)
	}
}

func TestManifestEveryMismatchReported(t *testing.T) {
	files := validRepo()
	files[".codex-plugin/plugin.json"] = `{"name":"fab","version":"0.2.0"}`
	files[".antigravity-plugin/plugin.json"] = `{"name":"fab","version":"0.3.0"}`
	findings, err := run(writeRepo(t, files))
	if err != nil {
		t.Fatal(err)
	}
	for _, want := range []string{".codex-plugin/plugin.json", ".antigravity-plugin/plugin.json"} {
		found := false
		for _, f := range findings {
			if strings.HasSuffix(filepath.ToSlash(f.Path), want) {
				found = true
			}
		}
		if !found {
			t.Errorf("no finding for %s in %v", want, findings)
		}
	}
}
