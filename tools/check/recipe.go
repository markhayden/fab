package main

import (
	"fmt"
	"regexp"
	"slices"
	"strconv"
	"strings"
)

// A recipe's Steps table, in the fixed vocabulary of docs/conventions.md
// (Recipe steps), parsed into the shape recipes.json publishes.

// levels are the run levels in order, from most approvals held to fewest.
var levels = []string{"ask-all", "ask-key", "hands-off"}

type stepSkill struct {
	Name string `json:"name"`
	Mode string `json:"mode"`
}

type stepGate struct {
	Kind          string `json:"kind"`
	Review        bool   `json:"review"`
	When          string `json:"when"`
	FinalAt       int    `json:"finalAt"`
	Picks         bool   `json:"picks"`
	OthersSkipped bool   `json:"othersSkipped"`
}

type recipeStep struct {
	N           int         `json:"n"`
	Name        string      `json:"name"`
	Skills      []stepSkill `json:"skills"`
	Own         bool        `json:"own"`
	Gate        stepGate    `json:"gate"`
	HeldThrough string      `json:"heldThrough"`
	Adds        string      `json:"adds"`
}

type recipeRoute struct {
	Name string `json:"name"`
	When string `json:"when"`
	Rows []int  `json:"rows"`
}

type recipe struct {
	Routes []recipeRoute `json:"routes"`
	Steps  []recipeStep  `json:"steps"`
}

const (
	gateForms = "kept; kept, after fab:review; kept, when <text>; skipped; a question; a question, when <text>; " +
		"final at <N>; final at <N>; others skipped; picks kept; final at <N>"
	skillForms = "the recipe's own name, or fab:<skill> with an optional (mode), several separated by commas"
)

var (
	skillItem = regexp.MustCompile(`^fab:([a-z][a-z0-9-]*)(?: \(([^()]+)\))?$`)
	routeLine = regexp.MustCompile("^- \\*\\*Route `([a-z][a-z0-9-]*)`\\*\\* \\((.+)\\): rows (.+)\\.$")
	rowRange  = regexp.MustCompile(`^(\d+)(?:[-–](\d+))?$`)

	gateKeptWhen     = regexp.MustCompile(`^kept, when (.+)$`)
	gateQuestionWhen = regexp.MustCompile(`^a question, when (.+)$`)
	gateFinal        = regexp.MustCompile(`^(?:(picks kept; )final at (\d+)|final at (\d+)(; others skipped)?)$`)
	separatorCell    = regexp.MustCompile(`^:?-+:?$`)
)

// parseRecipe reads the Steps table and route lines of a recipe. It returns
// what it could parse beside its findings. Whether a named skill exists is
// checkReferences' job.
func parseRecipe(s *skillFile) (*recipe, []Finding) {
	var findings []Finding
	add := func(format string, args ...any) {
		findings = append(findings, Finding{Path: s.path, Rule: "recipe-steps", Msg: fmt.Sprintf(format, args...)})
	}
	name := s.front.Name
	columns := []string{"#", "Step", "Skill", "Gate", "Held through", name + " adds"}

	lines := sectionLines(s.body, "Steps")
	header := -1
	for i, line := range lines {
		if cells := tableCells(line); len(cells) > 0 && cells[0] == "#" {
			header = i
			break
		}
	}
	if header < 0 {
		add("## Steps must hold a table with the columns: %s", strings.Join(columns, " | "))
		return nil, findings
	}
	if got := tableCells(lines[header]); strings.Join(got, "|") != strings.Join(columns, "|") {
		add("columns must be: %s", strings.Join(columns, " | "))
		return nil, findings
	}

	if header+1 >= len(lines) || !isSeparator(tableCells(lines[header+1]), len(columns)) {
		add("the header row must be followed by a |---| row with %d cells", len(columns))
		return nil, findings
	}

	r := &recipe{}
	seen := map[string]bool{}
	end := len(lines)
	for i, line := range lines[header+2:] {
		cells := tableCells(line)
		if len(cells) == 0 {
			end = header + 2 + i
			break
		}
		if len(cells) != len(columns) {
			add("row %q has %d cells, want %d (a cell can't contain |)", strings.TrimSpace(line), len(cells), len(columns))
			return nil, findings
		}
		step := recipeStep{Name: cells[1], HeldThrough: cells[4], Adds: cells[5], Skills: []stepSkill{}}
		step.N, _ = strconv.Atoi(cells[0])
		if step.N != len(r.Steps)+1 {
			add("rows must be numbered 1, 2, 3, …: got %q where %d belongs", cells[0], len(r.Steps)+1)
			step.N = len(r.Steps) + 1
		}
		at := fmt.Sprintf("step %d", step.N)

		switch {
		case step.Name == "":
			add("%s: step name is empty", at)
		case seen[step.Name]:
			add("%s: step name %q is used twice", at, step.Name)
		}
		seen[step.Name] = true

		if cells[2] == name {
			step.Own = true
		} else {
			for _, item := range splitOutsideParens(cells[2]) {
				m := skillItem.FindStringSubmatch(item)
				if m == nil {
					add("%s: skill %q must be %s", at, cells[2], skillForms)
					break
				}
				step.Skills = append(step.Skills, stepSkill{Name: m[1], Mode: m[2]})
			}
		}

		gate, ok := parseGate(cells[3])
		if !ok {
			add("%s: gate %q must be one of: %s", at, cells[3], gateForms)
		}
		step.Gate = gate

		switch held := step.HeldThrough; {
		case held == "-" && gate.Kind != "skipped" && ok:
			add("%s: only a skipped gate takes - under Held through; a held one names %s", at, strings.Join(levels, ", "))
		case held != "-" && gate.Kind == "skipped":
			add("%s: a skipped gate takes - under Held through, got %q", at, held)
		case held != "-" && !slices.Contains(levels, held):
			add("%s: Held through %q must be one of %s, or - for a skipped gate", at, held, strings.Join(levels, ", "))
		}
		if step.HeldThrough == "-" {
			step.HeldThrough = ""
		}
		r.Steps = append(r.Steps, step)
	}

	if len(r.Steps) == 0 {
		add("the Steps table has no rows")
	}
	for _, step := range r.Steps {
		if n := step.Gate.FinalAt; step.Gate.Kind == "final" && (n < 1 || n > len(r.Steps)) {
			add("step %d: final at %d names no row", step.N, n)
		}
	}
	for _, line := range lines[end:] {
		if len(tableCells(line)) > 0 {
			add("## Steps holds one table with no blank line inside it; found a table row after its end: %q", strings.TrimSpace(line))
			break
		}
	}

	r.Routes = parseRoutes(lines, r.Steps, add)
	return r, findings
}

// parseRoutes reads the section's route lines. A recipe with none has one
// route, "all", through every row.
func parseRoutes(lines []string, steps []recipeStep, add func(string, ...any)) []recipeRoute {
	var out []recipeRoute
	routes := map[string]bool{}
	for _, line := range lines {
		if !strings.Contains(line, "Route `") || len(tableCells(line)) > 0 {
			continue
		}
		m := routeLine.FindStringSubmatch(line)
		if m == nil {
			add("route line %q must read: - **Route `<name>`** (<when>): rows 1, 9, 11–13.", line)
			continue
		}
		route := recipeRoute{Name: m[1], When: m[2], Rows: []int{}}
		if routes[route.Name] {
			add("route %s is listed twice", route.Name)
		}
		routes[route.Name] = true
		inRoute := map[int]bool{}
		for _, part := range strings.Split(m[3], ",") {
			rng := rowRange.FindStringSubmatch(strings.TrimSpace(part))
			if rng == nil {
				add("route %s: rows %q must be numbers and ranges, such as 1, 9, 11–13", route.Name, m[3])
				break
			}
			from, errFrom := strconv.Atoi(rng[1])
			to, errTo := from, error(nil)
			if rng[2] != "" {
				to, errTo = strconv.Atoi(rng[2])
			}
			if errFrom != nil || errTo != nil || from < 1 || to > len(steps) {
				add("route %s names row %s, which the table doesn't have", route.Name, strings.TrimSpace(part))
				continue
			}
			if to < from {
				add("route %s: range %s runs backwards", route.Name, strings.TrimSpace(part))
				continue
			}
			for n := from; n <= to; n++ {
				if inRoute[n] {
					add("route %s names row %d twice", route.Name, n)
					continue
				}
				inRoute[n] = true
				route.Rows = append(route.Rows, n)
			}
		}
		out = append(out, route)
	}
	if len(out) == 0 {
		all := recipeRoute{Name: "all", Rows: []int{}}
		for _, step := range steps {
			all.Rows = append(all.Rows, step.N)
		}
		out = []recipeRoute{all}
	}
	return out
}

// parseGate reads a Gate cell in one of gateForms.
func parseGate(cell string) (stepGate, bool) {
	switch cell {
	case "kept":
		return stepGate{Kind: "kept"}, true
	case "kept, after fab:review":
		return stepGate{Kind: "kept", Review: true}, true
	case "skipped":
		return stepGate{Kind: "skipped"}, true
	case "a question":
		return stepGate{Kind: "question"}, true
	}
	if m := gateKeptWhen.FindStringSubmatch(cell); m != nil {
		return stepGate{Kind: "kept", When: m[1]}, true
	}
	if m := gateQuestionWhen.FindStringSubmatch(cell); m != nil {
		return stepGate{Kind: "question", When: m[1]}, true
	}
	if m := gateFinal.FindStringSubmatch(cell); m != nil {
		n, err := strconv.Atoi(m[2] + m[3])
		if err != nil {
			return stepGate{}, false
		}
		return stepGate{Kind: "final", FinalAt: n, Picks: m[1] != "", OthersSkipped: m[4] != ""}, true
	}
	return stepGate{}, false
}

func isSeparator(cells []string, want int) bool {
	if len(cells) != want {
		return false
	}
	for _, c := range cells {
		if !separatorCell.MatchString(c) {
			return false
		}
	}
	return true
}

// sectionLines returns the lines under "## <title>", up to the next "## ",
// ignoring fenced code.
func sectionLines(body, title string) []string {
	var out []string
	in, inFence := false, false
	for _, line := range strings.Split(body, "\n") {
		switch {
		case strings.HasPrefix(line, "```"):
			inFence = !inFence
		case !inFence && strings.HasPrefix(line, "## "):
			in = strings.TrimSpace(strings.TrimPrefix(line, "## ")) == title
			continue
		}
		if in && !inFence {
			out = append(out, line)
		}
	}
	return out
}

// tableCells returns the trimmed cells of a markdown table row, or nil when
// the line isn't one.
func tableCells(line string) []string {
	line = strings.TrimSpace(line)
	if !strings.HasPrefix(line, "|") || !strings.HasSuffix(line, "|") || len(line) < 2 {
		return nil
	}
	parts := strings.Split(line[1:len(line)-1], "|")
	for i := range parts {
		parts[i] = strings.TrimSpace(parts[i])
	}
	return parts
}

// splitOutsideParens splits on commas that aren't inside parentheses.
func splitOutsideParens(s string) []string {
	var out []string
	depth, start := 0, 0
	for i, c := range s {
		switch c {
		case '(':
			depth++
		case ')':
			depth--
		case ',':
			if depth == 0 {
				out = append(out, strings.TrimSpace(s[start:i]))
				start = i + 1
			}
		}
	}
	return append(out, strings.TrimSpace(s[start:]))
}
