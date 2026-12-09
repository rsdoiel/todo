package cli

import (
	"bytes"
	"errors"
	"fmt"
	"os"
	"path/filepath"
	"strings"
	"testing"

	"github.com/rsdoiel/todo"
	"github.com/rsdoiel/todo/github"
)

// run drives the CLI the way main does and returns the exit code and output.
func run(t *testing.T, args ...string) (int, string, string) {
	t.Helper()
	var out, errOut bytes.Buffer
	code := Run(args, strings.NewReader(""), &out, &errOut)
	return code, out.String(), errOut.String()
}

func TestRunExitCodes(t *testing.T) {
	tests := []struct {
		name string
		args []string
		code int
	}{
		{"no arguments prints help", nil, 0},
		{"help", []string{"help"}, 0},
		{"-h", []string{"-h"}, 0},
		{"-help", []string{"-help"}, 0},
		{"--help", []string{"--help"}, 0},
		{"version", []string{"version"}, 0},
		{"-version", []string{"-version"}, 0},
		{"--version", []string{"--version"}, 0},
		{"license", []string{"license"}, 0},
		{"-license", []string{"-license"}, 0},
		{"--license", []string{"--license"}, 0},
		{"unknown verb", []string{"frobnicate"}, 2},
		{"unknown option", []string{"--frobnicate"}, 2},
		{"version with surplus argument", []string{"version", "x"}, 2},
		{"help for unknown topic", []string{"help", "frobnicate"}, 2},
	}
	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			code, _, errOut := run(t, tt.args...)
			if code != tt.code {
				t.Fatalf("exit = %d, want %d (stderr %q)", code, tt.code, errOut)
			}
			if tt.code != 0 && !strings.HasPrefix(errOut, "todo: ") {
				t.Errorf("stderr %q does not start with %q", errOut, "todo: ")
			}
		})
	}
}

func TestVersionAndLicenseText(t *testing.T) {
	_, out, _ := run(t, "version")
	if !strings.Contains(out, todo.Version) {
		t.Errorf("version output %q lacks %q", out, todo.Version)
	}
	_, out, _ = run(t, "license")
	if !strings.Contains(out, "GNU Affero General Public License") {
		t.Errorf("license output lacks the license text")
	}
}

func TestClassify(t *testing.T) {
	tests := []struct {
		name string
		err  error
		want exitClass
	}{
		{"nil is ok", nil, classOK},
		{"unclassified is internal", errors.New("boom"), classInternal},
		{"usage", usageErrorf("bad"), classUsage},
		{"data", dataErrorf("bad"), classData},
		{"no input", noInputErrorf("bad"), classNoInput},
		{"unavailable", unavailableErrorf("bad"), classUnavailable},
		{"io", ioErrorf("bad"), classIO},
		{"negative", negativeErrorf("bad"), classNegative},
		{"wrapped keeps class", fmt.Errorf("outer: %w", dataErrorf("inner")), classData},
		{"outermost class wins", classedAs(classIO, dataErrorf("inner")), classIO},
	}
	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			if got := Classify(tt.err); got != tt.want {
				t.Errorf("Classify = %v, want %v", got, tt.want)
			}
		})
	}
}

func TestExitCodeNumbers(t *testing.T) {
	want := map[exitClass]int{
		classOK: 0, classNegative: 1, classUsage: 2, classData: 65,
		classNoInput: 66, classUnavailable: 69, classInternal: 70,
		classIO: 74, classConfig: 78,
	}
	for class, code := range want {
		if class.Code() != code {
			t.Errorf("%s code = %d, want %d", class, class.Code(), code)
		}
	}
}

func TestGitHubErrorsClassify(t *testing.T) {
	tests := []struct {
		err  error
		want exitClass
	}{
		{github.ErrNotInstalled, classUnavailable},
		{github.ErrNotAuthenticated, classUnavailable},
		{github.ErrUnreachable, classUnavailable},
		{fmt.Errorf("sync: %w", github.ErrMissingScope), classUnavailable},
		{fmt.Errorf("%w: gh issue list: boom", github.ErrCommand), classIO},
		{fmt.Errorf("sync: %w", github.ErrNoRemote), classNoInput},
	}
	for _, tt := range tests {
		if got := Classify(tt.err); got != tt.want {
			t.Errorf("Classify(%v) = %v, want %v", tt.err, got, tt.want)
		}
	}
}

func TestParseErrorIsData(t *testing.T) {
	_, err := todo.Parse([]byte("## GitHub nonsense words\n"))
	if err == nil {
		t.Fatal("want an error")
	}
	if Classify(fmt.Errorf("TODO.md: %w", err)) != classData {
		t.Errorf("a ParseError must classify as data (65)")
	}
}

func TestHelpTopics(t *testing.T) {
	for _, topic := range []string{"sync", "help", "version", "license", "exit-status"} {
		t.Run(topic, func(t *testing.T) {
			code, out, errOut := run(t, "help", topic)
			if code != 0 || errOut != "" {
				t.Fatalf("exit = %d, stderr %q", code, errOut)
			}
			if !strings.Contains(out, "todo") || len(out) < 100 {
				t.Errorf("help %s = %q", topic, out)
			}
			if strings.Contains(out, "{version}") || strings.Contains(out, "{app_name}") {
				t.Errorf("help %s left a placeholder unexpanded:\n%s", topic, out)
			}
		})
	}
	// "todo VERB -h" is the same page as "todo help VERB".
	for _, verb := range []string{"sync", "version", "license", "help"} {
		for _, flag := range []string{"-h", "-help", "--help"} {
			_, want, _ := run(t, "help", verb)
			code, got, _ := run(t, verb, flag)
			if code != 0 || got != want {
				t.Errorf("todo %s %s: exit %d, page differs from help %s", verb, flag, code, verb)
			}
		}
	}
	if code, _, _ := run(t, "help", "sync", "extra"); code != 2 {
		t.Errorf("help with two topics: exit %d, want 2", code)
	}
	if code, _, _ := run(t, "--help", "sync"); code != 0 {
		t.Errorf("--help sync: exit %d, want 0", code)
	}
}

func TestIndexNamesEveryVerbAndTopic(t *testing.T) {
	_, out, _ := run(t, "help")
	for _, s := range []string{"sync", "help", "version", "license", "exit-status", "VISUAL", "EDITOR"} {
		if !strings.Contains(out, s) {
			t.Errorf("index lacks %q", s)
		}
	}
}

func TestExitStatusTableNamesEveryCodeAndClass(t *testing.T) {
	for _, topic := range []string{"exit-status", ""} {
		args := []string{"help"}
		if topic != "" {
			args = append(args, topic)
		}
		_, out, _ := run(t, args...)
		for code, class := range map[int]string{0: "ok", 1: "negative", 2: "usage", 65: "data",
			66: "no_input", 69: "unavailable", 70: "internal", 74: "io", 78: "config"} {
			if !strings.Contains(out, fmt.Sprintf("%d (%s)", code, class)) {
				t.Errorf("help %s lacks %q", topic, fmt.Sprintf("%d (%s)", code, class))
			}
		}
	}
}

// The pages are the source of the man pages (make man runs pandoc over
// todo.1.md and todo-TOPIC.7.md), and pandoc reads their YAML front matter.
func TestHelpPagesStartWithManPageFrontMatter(t *testing.T) {
	pages := map[string]struct{ title, section string }{
		"":            {"todo", "1"},
		"sync":        {"todo-sync", "7"},
		"help":        {"todo-help", "7"},
		"version":     {"todo-version", "7"},
		"license":     {"todo-license", "7"},
		"exit-status": {"todo-exit-status", "7"},
	}
	for topic, want := range pages {
		args := []string{"help"}
		if topic != "" {
			args = append(args, topic)
		}
		_, out, _ := run(t, args...)
		lines := strings.Split(out, "\n")
		if len(lines) < 8 || lines[0] != "---" {
			t.Errorf("help %q does not start with front matter:\n%.80s", topic, out)
			continue
		}
		end := -1
		for i := 1; i < len(lines); i++ {
			if lines[i] == "---" {
				end = i
				break
			}
		}
		if end < 0 {
			t.Errorf("help %q front matter is not closed", topic)
			continue
		}
		fm := strings.Join(lines[1:end], "\n")
		for _, s := range []string{"title: " + want.title, "section: " + want.section, "header: user manual", "footer: version " + todo.Version, "author: R. S. Doiel", "date: " + todo.ReleaseDate} {
			if !strings.Contains(fm, s) {
				t.Errorf("help %q front matter lacks %q:\n%s", topic, s, fm)
			}
		}
		if !strings.Contains(out, "\n# NAME\n") {
			t.Errorf("help %q has no NAME section", topic)
		}
	}
}

func TestHelpDescribesProjectHeadings(t *testing.T) {
	_, sync, _ := run(t, "help", "sync")
	for _, s := range []string{
		"## Project OWNER/N", "@ASSIGNEE", "@me", "issue OWNER/REPO#N", "issue OWNER/REPO#?",
		"gh project item-add", "gh auth refresh -s project", "read:project",
	} {
		if !strings.Contains(sync, s) {
			t.Errorf("help sync lacks %q", s)
		}
	}
	for _, s := range []string{"skipped", "not supported", "OWNER #N"} {
		if strings.Contains(sync, s) {
			t.Errorf("help sync still says %q", s)
		}
	}
	_, index, _ := run(t, "help")
	if !strings.Contains(index, "Project") {
		t.Errorf("the index does not mention Project headings")
	}
	// The exit-status table names the new Project cases.
	_, table, _ := run(t, "help", "exit-status")
	for _, s := range []string{"names no repository", "project scope", "created but could not be added"} {
		if !strings.Contains(table, s) {
			t.Errorf("exit-status lacks %q", s)
		}
	}
}

// indexTopics reads the topic names from `help index`: the first word of each line.
func indexTopics(t *testing.T, verb string) []string {
	t.Helper()
	code, out, errOut := run(t, "help", verb)
	if code != 0 || errOut != "" {
		t.Fatalf("help %s: exit %d, stderr %q", verb, code, errOut)
	}
	var names []string
	for _, line := range strings.Split(strings.TrimSpace(out), "\n") {
		f := strings.Fields(line)
		if len(f) < 2 {
			t.Errorf("help %s: line %q lacks a description", verb, line)
			continue
		}
		names = append(names, f[0])
	}
	return names
}

func TestHelpIndexListsTopicsWithDescriptions(t *testing.T) {
	names := indexTopics(t, "index")
	for _, want := range []string{"sync", "diff", "check", "help", "version", "license", "exit-status", "items", "headings"} {
		found := false
		for _, n := range names {
			found = found || n == want
		}
		if !found {
			t.Errorf("help index lacks %q: %v", want, names)
		}
	}
	// "topics" is an alias for "index".
	_, a, _ := run(t, "help", "index")
	_, b, _ := run(t, "help", "topics")
	if a != b {
		t.Errorf("help topics differs from help index")
	}
}

// Every listed topic has a page, so a topic's text and the listing cannot drift.
func TestEveryIndexedTopicHasAPage(t *testing.T) {
	for _, n := range indexTopics(t, "index") {
		if code, out, _ := run(t, "help", n); code != 0 || !strings.Contains(out, "todo") {
			t.Errorf("help %s: exit %d", n, code)
		}
	}
}

func TestUnknownTopicSaysWhereTheListIs(t *testing.T) {
	code, _, errOut := run(t, "help", "frobnicate")
	if code != 2 || !strings.Contains(errOut, "todo help index") {
		t.Errorf("exit %d, stderr %q; want 2 naming `todo help index`", code, errOut)
	}
}

// The manual must be usable without the spec: the items topic carries a worked example.
func TestItemsTopicShowsAnItem(t *testing.T) {
	_, out, _ := run(t, "help", "items")
	for _, s := range []string{"- [ ] issue #? ", "## GitHub", "## Project", "65", "- [x]", "nested under the item", "ten columns or more"} {
		if !strings.Contains(out, s) {
			t.Errorf("items topic lacks %q", s)
		}
	}
}

func TestHeadingsTopic(t *testing.T) {
	_, out, _ := run(t, "help", "headings")
	for _, s := range []string{"## GitHub", "## Project OWNER/N", "@me", "origin"} {
		if !strings.Contains(out, s) {
			t.Errorf("headings topic lacks %q", s)
		}
	}
}

// inDir runs the CLI in a scratch directory holding TODO.md, with no gh on PATH,
// which proves the verb never calls it.
func inDir(t *testing.T, todoMD string, args ...string) (int, string, string) {
	t.Helper()
	dir := t.TempDir()
	if todoMD != "" {
		if err := os.WriteFile(filepath.Join(dir, "TODO.md"), []byte(todoMD), 0o644); err != nil {
			t.Fatal(err)
		}
	}
	t.Chdir(dir)
	t.Setenv("PATH", "")
	return run(t, args...)
}

func TestCheckVerb(t *testing.T) {
	tests := []struct {
		name string
		md   string
		args []string
		code int
		out  string
	}{
		{"linked", "## GitHub a/b\n- [ ] issue #1 x\n", []string{"check"}, 0, "linkage: 1 linked, 0 new; 0 local items"},
		{"no linkage is 0", "# TODO\n- [ ] note\n", []string{"check"}, 0, "linkage: none, sync would send nothing"},
		{"malformed is 65", "## GitHub nonsense words\n", []string{"check"}, 65, ""},
		{"missing is 66", "", []string{"check"}, 66, ""},
		{"argument is 2", "# TODO\n", []string{"check", "extra"}, 2, ""},
		{"option is 2", "# TODO\n", []string{"check", "--bogus"}, 2, ""},
		{"-h shows the topic", "", []string{"check", "-h"}, 0, "todo check"},
	}
	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			code, out, errOut := inDir(t, tt.md, tt.args...)
			if code != tt.code {
				t.Fatalf("exit %d, want %d (stdout %q, stderr %q)", code, tt.code, out, errOut)
			}
			if !strings.Contains(out, tt.out) {
				t.Errorf("stdout %q lacks %q", out, tt.out)
			}
			if tt.code != 0 && !strings.HasPrefix(errOut, "todo: ") {
				t.Errorf("stderr %q", errOut)
			}
		})
	}
}

func TestCheckVerbWritesNothing(t *testing.T) {
	const src = "## GitHub a/b\n- [ ] issue #? New\n"
	inDir(t, src, "check")
	if b, _ := os.ReadFile("TODO.md"); string(b) != src {
		t.Errorf("TODO.md changed: %q", b)
	}
}
