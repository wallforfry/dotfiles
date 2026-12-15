package verify

import (
	"bytes"
	"os"
	"path/filepath"
	"runtime"
	"strings"
	"testing"
)

func TestRunIntegration(t *testing.T) {
	if os.Getenv("VERIFY_INTEGRATION") == "" {
		t.Skip("set VERIFY_INTEGRATION=1 to run the repository barrier")
	}
	_, source, _, ok := runtime.Caller(0)
	if !ok {
		t.Fatal("cannot resolve test source path")
	}
	root := filepath.Clean(filepath.Join(filepath.Dir(source), "..", ".."))
	var stdout, stderr bytes.Buffer
	if code := Run(root, &stdout, &stderr); code != 0 {
		t.Fatalf("Run() = %d\nstdout:\n%s\nstderr:\n%s", code, stdout.String(), stderr.String())
	}
	t.Log(stdout.String())
}

func TestBootstrapIntegration(t *testing.T) {
	if os.Getenv("VERIFY_BOOTSTRAP_INTEGRATION") == "" {
		t.Skip("set VERIFY_BOOTSTRAP_INTEGRATION=1 to run the bootstrap control")
	}
	_, source, _, ok := runtime.Caller(0)
	if !ok {
		t.Fatal("cannot resolve test source path")
	}
	root := filepath.Clean(filepath.Join(filepath.Dir(source), "..", ".."))
	var stdout, stderr bytes.Buffer
	if code := RunControl(root, ControlBootstrap, &stdout, &stderr); code != 0 {
		t.Fatalf("RunControl() = %d\nstdout:\n%s\nstderr:\n%s", code, stdout.String(), stderr.String())
	}
	t.Log(stdout.String())
}

func TestParseFrontmatter(t *testing.T) {
	t.Parallel()
	content := `---
name: example
description: >-
  Use when a multiline description
  must be normalized.
metadata:
  category: "dev"
---
# Example
`
	want := frontmatter{
		name:        "example",
		description: "Use when a multiline description must be normalized.",
		category:    "dev",
	}
	got := parseFrontmatter(content)
	if got.name != want.name || got.description != want.description || got.category != want.category {
		t.Fatalf("parseFrontmatter() = %#v, want fields %#v", got, want)
	}
}

func TestLoadRoutingCasesRejectsDuplicateIdentifiers(t *testing.T) {
	t.Parallel()
	path := filepath.Join(t.TempDir(), "cases.tsv")
	content := strings.Join([]string{
		"id\tkind\texpected\texcluded\tprompt",
		"same\tpositive\tone\t-\tFirst",
		"same\tnegative\t-\tone\tSecond",
	}, "\n")
	if err := os.WriteFile(path, []byte(content), 0o600); err != nil {
		t.Fatal(err)
	}
	_, err := loadRoutingCases(path)
	if err == nil || !strings.Contains(err.Error(), "identifiants dupliqués") {
		t.Fatalf("loadRoutingCases() error = %v, want duplicate identifier", err)
	}
}

func TestBusinessIssueOpeningFixtures(t *testing.T) {
	t.Parallel()
	_, source, _, ok := runtime.Caller(0)
	if !ok {
		t.Fatal("cannot resolve test source path")
	}
	root := filepath.Clean(filepath.Join(filepath.Dir(source), "..", ".."))
	fixtures := []struct {
		name    string
		wantErr string
	}{
		{name: "valid.md"},
		{name: "missing-next.md", wantErr: "Next"},
		{name: "too-many-steps.md", wantErr: "liste"},
		{name: "missing-completion-evidence.md", wantErr: "Completion evidence"},
		{name: "missing-progress.md", wantErr: "Progress"},
		{name: "missing-progress-next.md", wantErr: "Progress doit annoncer Next"},
		{name: "missing-error-correction.md", wantErr: "Correction"},
	}
	for _, fixture := range fixtures {
		fixture := fixture
		t.Run(fixture.name, func(t *testing.T) {
			t.Parallel()
			content, err := os.ReadFile(filepath.Join(root, "internal", "verify", "testdata", "business-issue-drafts", fixture.name))
			if err != nil {
				t.Fatal(err)
			}
			err = validateBusinessIssueRegressionFixture(string(content))
			if fixture.wantErr == "" && err != nil {
				t.Fatalf("validateBusinessIssueOpening() = %v, want nil", err)
			}
			if fixture.wantErr != "" && (err == nil || !strings.Contains(err.Error(), fixture.wantErr)) {
				t.Fatalf("validateBusinessIssueOpening() = %v, want error containing %q", err, fixture.wantErr)
			}
		})
	}
}

func TestBusinessIssueInstructionMatchesFixtureContract(t *testing.T) {
	t.Parallel()
	_, source, _, ok := runtime.Caller(0)
	if !ok {
		t.Fatal("cannot resolve test source path")
	}
	root := filepath.Clean(filepath.Join(filepath.Dir(source), "..", ".."))
	content, err := os.ReadFile(filepath.Join(root, "dot_config", "agent-skills", "business-issue", "SKILL.md"))
	if err != nil {
		t.Fatal(err)
	}
	if err := validateBusinessIssueInstruction(string(content)); err != nil {
		t.Fatal(err)
	}
}

func TestMergeVerdictPresentationTemplate(t *testing.T) {
	t.Parallel()
	_, source, _, ok := runtime.Caller(0)
	if !ok {
		t.Fatal("cannot resolve test source path")
	}
	root := filepath.Clean(filepath.Join(filepath.Dir(source), "..", ".."))
	path := filepath.Join(root, "dot_config", "agent-skills", "merge-verdict", "assets", "verdict-template.md")
	content, err := os.ReadFile(path)
	if err != nil {
		t.Fatal(err)
	}
	if err := validateMergeVerdictPresentation(string(content)); err != nil {
		t.Fatal(err)
	}
	for _, marker := range mergeVerdictPresentationMarkers {
		marker := marker
		t.Run(marker, func(t *testing.T) {
			t.Parallel()
			mutant := strings.Replace(string(content), marker, "", 1)
			if err := validateMergeVerdictPresentation(mutant); err == nil || !strings.Contains(err.Error(), marker) {
				t.Fatalf("validateMergeVerdictPresentation() = %v, want error containing %q", err, marker)
			}
		})
	}
	t.Run("opening before anchor", func(t *testing.T) {
		t.Parallel()
		opening := strings.Join(mergeVerdictPresentationOrder[:3], "\n") + "\n\n"
		mutant := strings.Replace(string(content), opening, "", 1)
		mutant = strings.Replace(mutant, "<Anchor sentence - REQUIRED.", "<Anchor sentence - REQUIRED.\n\n"+opening, 1)
		if err := validateMergeVerdictPresentation(mutant); err == nil || !strings.Contains(err.Error(), "ordre") {
			t.Fatalf("validateMergeVerdictPresentation() = %v, want ordering error", err)
		}
	})
	t.Run("grouping before ledger", func(t *testing.T) {
		t.Parallel()
		grouping := mergeVerdictPresentationOrder[5] + "\n\n"
		mutant := strings.Replace(string(content), grouping, "", 1)
		mutant = strings.Replace(mutant, "<Contract and behaviour ledger - REQUIRED", grouping+"<Contract and behaviour ledger - REQUIRED", 1)
		if err := validateMergeVerdictPresentation(mutant); err == nil || !strings.Contains(err.Error(), "ordre") {
			t.Fatalf("validateMergeVerdictPresentation() = %v, want ordering error", err)
		}
	})
}

func TestLoadSensitivePatternsFailsClosed(t *testing.T) {
	t.Parallel()
	path := filepath.Join(t.TempDir(), "sensible.txt")
	if err := os.WriteFile(path, []byte("# commentaire\n\n"), 0o600); err != nil {
		t.Fatal(err)
	}
	_, _, err := loadSensitivePatterns(path)
	if err == nil || !strings.Contains(err.Error(), "vide") {
		t.Fatalf("loadSensitivePatterns() error = %v, want empty-list failure", err)
	}
}

func TestDisallowedIPLines(t *testing.T) {
	t.Parallel()
	address := strings.Join([]string{"192", "168", "2", "1"}, ".")
	content := "localhost 127.0.0.1\npublic " + address + "\nlistener 0.0.0.0\n"
	got := disallowedIPLines(content)
	if len(got) != 1 || got[0] != "public "+address {
		t.Fatalf("disallowedIPLines() = %q", got)
	}
}

func TestDeadSkillLinksReportsOnlyMissingRelativeTargets(t *testing.T) {
	t.Parallel()
	dir := t.TempDir()
	if err := os.MkdirAll(filepath.Join(dir, "references"), 0o755); err != nil {
		t.Fatal(err)
	}
	files := map[string]string{
		"SKILL.md":             "[ok](references/a.md) [anchor](references/a.md#x) [web](https://example.com) [gone](references/b.md)",
		"references/a.md":      "[up](../SKILL.md) [local](#section) `[code](<slug>)`\n```\n[block](missing.md)\n```\n",
		"references/notes.txt": "[ignored](missing.md)",
	}
	for name, content := range files {
		if err := os.WriteFile(filepath.Join(dir, name), []byte(content), 0o600); err != nil {
			t.Fatal(err)
		}
	}
	got := deadSkillLinks(dir)
	if len(got) != 1 || !strings.Contains(got[0], "references/b.md") {
		t.Fatalf("deadSkillLinks() = %q", got)
	}
}

func TestDeadSkillLinksReportsUnreadableFile(t *testing.T) {
	t.Parallel()
	dir := t.TempDir()
	if err := os.Symlink(filepath.Join(dir, "absent.md"), filepath.Join(dir, "SKILL.md")); err != nil {
		t.Fatal(err)
	}
	got := deadSkillLinks(dir)
	if len(got) != 1 || !strings.Contains(got[0], "SKILL.md illisible") {
		t.Fatalf("deadSkillLinks() = %q", got)
	}
}

func TestAllControlsResolveToOneCheck(t *testing.T) {
	v := &verifier{}
	for _, control := range allControls() {
		if _, ok := v.check(control); !ok {
			t.Fatalf("control %q has no check", control)
		}
	}
}
