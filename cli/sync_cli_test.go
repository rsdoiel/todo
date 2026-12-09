package cli

import (
	"bytes"
	"os"
	"os/exec"
	"path/filepath"
	"strings"
	"testing"

	"github.com/rsdoiel/todo/internal/fakegh"
)

// project is a scratch directory that is the current directory for the test,
// with a logged-in fake gh and no editor.
type project struct {
	t  *testing.T
	gh *fakegh.Fake
}

func newProject(t *testing.T, todoMD string) *project {
	t.Helper()
	dir := t.TempDir()
	if todoMD != "" {
		if err := os.WriteFile(filepath.Join(dir, "TODO.md"), []byte(todoMD), 0o644); err != nil {
			t.Fatal(err)
		}
	}
	t.Chdir(dir)
	p := &project{t: t, gh: fakegh.New(t)}
	p.gh.On(t, "auth_token", "tok\n", "", 0)
	p.gh.On(t, "auth_status", "", "", 0)
	t.Setenv("VISUAL", "")
	t.Setenv("EDITOR", "")
	return p
}

func (p *project) todo() string {
	b, err := os.ReadFile("TODO.md")
	if err != nil {
		return ""
	}
	return string(b)
}

func (p *project) run(stdin string, args ...string) (int, string, string) {
	var out, errOut bytes.Buffer
	code := Run(args, strings.NewReader(stdin), &out, &errOut)
	return code, out.String(), errOut.String()
}

func TestSyncUsageErrorsAttemptNothing(t *testing.T) {
	const src = "## GitHub a/b\n- [ ] issue #1 x\n"
	for _, args := range [][]string{
		{"sync", "extra"},
		{"sync", "--bogus"},
		{"sync", "-x"},
		{"sync", "-h", "extra"},
		{"sync", "TODO.md"},
	} {
		t.Run(strings.Join(args, " "), func(t *testing.T) {
			p := newProject(t, src)
			code, _, errOut := p.run("", args...)
			if code != 2 {
				t.Fatalf("exit = %d, want 2 (stderr %q)", code, errOut)
			}
			if !strings.HasPrefix(errOut, "todo: ") || strings.Count(errOut, "\n") != 1 {
				t.Errorf("stderr = %q, want one line starting %q", errOut, "todo: ")
			}
			if calls := p.gh.Calls(t); len(calls) != 0 {
				t.Errorf("gh was called: %q", calls)
			}
			if p.todo() != src {
				t.Errorf("TODO.md changed: %q", p.todo())
			}
		})
	}
}

func TestSyncThroughTheCLI(t *testing.T) {
	t.Run("0: success adds an open issue", func(t *testing.T) {
		p := newProject(t, "## GitHub a/b\n")
		p.gh.On(t, "issue_list", `[{"number":2,"title":"Two","body":"body","state":"OPEN"}]`, "", 0)
		code, out, errOut := p.run("", "sync")
		if code != 0 || errOut != "" {
			t.Fatalf("exit = %d, stderr %q", code, errOut)
		}
		if want := "## GitHub a/b\n\n- [ ] issue #2 Two\n      body\n"; p.todo() != want {
			t.Errorf("TODO.md = %q, want %q", p.todo(), want)
		}
		if !strings.Contains(out, "1 added") {
			t.Errorf("stdout = %q, want the counts", out)
		}
	})
	t.Run("0: a no-op sync", func(t *testing.T) {
		const src = "## GitHub a/b\n\n- [ ] issue #2 Two\n"
		p := newProject(t, src)
		p.gh.On(t, "issue_list", `[{"number":2,"title":"Two","body":"","state":"OPEN"}]`, "", 0)
		if code, _, errOut := p.run("", "sync"); code != 0 {
			t.Fatalf("exit = %d, stderr %q", code, errOut)
		}
		if p.todo() != src {
			t.Errorf("TODO.md = %q", p.todo())
		}
	})
	t.Run("0: closing prompt answered on standard input", func(t *testing.T) {
		p := newProject(t, "## GitHub a/b\n- [x] issue #4 Ship it\n")
		p.gh.On(t, "issue_list", `[{"number":4,"title":"Ship it","body":"","state":"OPEN"}]`, "", 0)
		code, out, errOut := p.run("n\n", "sync")
		if code != 0 {
			t.Fatalf("exit = %d, stderr %q", code, errOut)
		}
		if !strings.Contains(out, "add a comment? y/n") {
			t.Errorf("stdout = %q", out)
		}
		if c := p.gh.IssueCalls(t); len(c) != 2 || c[1] != "issue close 4 -R a/b" {
			t.Errorf("calls = %q", c)
		}
	})
	t.Run("0: a file with no GitHub heading gets one from the origin repository", func(t *testing.T) {
		p := newProject(t, "# Notes\n\n- [ ] a note\n")
		for _, a := range [][]string{{"init", "-q"}, {"remote", "add", "origin", "git@github.com:a/b.git"}} {
			if out, err := exec.Command("git", a...).CombinedOutput(); err != nil {
				t.Fatalf("git %v: %v\n%s", a, err, out)
			}
		}
		p.gh.On(t, "issue_list", `[{"number":5,"title":"Five","body":"","state":"OPEN"}]`, "", 0)
		code, out, errOut := p.run("", "sync")
		if code != 0 || errOut != "" {
			t.Fatalf("exit = %d, stderr %q", code, errOut)
		}
		if want := "# Notes\n\n- [ ] a note\n\n## GitHub\n\n- [ ] issue #5 Five\n"; p.todo() != want {
			t.Errorf("TODO.md = %q, want %q", p.todo(), want)
		}
		if !strings.Contains(out, "1 added") {
			t.Errorf("stdout = %q", out)
		}
	})
	t.Run("65: a Project item that names no repository", func(t *testing.T) {
		const src = "## Project org/6\n- [ ] issue #4 x\n"
		p := newProject(t, src)
		code, _, errOut := p.run("", "sync")
		if code != 65 || !strings.Contains(errOut, "line 2") || !strings.Contains(errOut, "OWNER/REPO#4") {
			t.Fatalf("exit = %d, stderr %q", code, errOut)
		}
		if p.todo() != src {
			t.Errorf("TODO.md changed")
		}
	})
	t.Run("69: the gh token lacks the project scope", func(t *testing.T) {
		const src = "## Project org/6\n"
		p := newProject(t, src)
		p.gh.On(t, "api_user", "HTTP/2.0 200 OK\r\nX-Oauth-Scopes: repo, read:org\r\n\r\n{}", "", 0)
		code, _, errOut := p.run("", "sync")
		if code != 69 || !strings.Contains(errOut, "gh auth refresh -s project") || strings.Count(errOut, "\n") != 1 {
			t.Fatalf("exit = %d, stderr %q", code, errOut)
		}
		if p.todo() != src {
			t.Errorf("TODO.md changed")
		}
	})
	t.Run("0: creating an issue under a Project heading adds it to the project", func(t *testing.T) {
		p := newProject(t, "## Project org/6\n- [ ] issue o/r#? A new thing\n")
		p.gh.On(t, "project_item-list", `{"totalCount":0,"items":[]}`, "", 0)
		p.gh.On(t, "issue_create", "https://github.com/o/r/issues/7\n", "", 0)
		code, out, errOut := p.run("", "sync")
		if code != 0 || errOut != "" {
			t.Fatalf("exit = %d, stderr %q", code, errOut)
		}
		if p.todo() != "## Project org/6\n- [ ] issue o/r#7 A new thing\n" || !strings.Contains(out, "1 created") {
			t.Errorf("TODO.md = %q, stdout %q", p.todo(), out)
		}
	})
	t.Run("74: the issue is created but cannot be added to the project", func(t *testing.T) {
		p := newProject(t, "## Project org/6\n- [ ] issue o/r#? A new thing\n")
		p.gh.On(t, "project_item-list", `{"totalCount":0,"items":[]}`, "", 0)
		p.gh.On(t, "issue_create", "https://github.com/o/r/issues/7\n", "", 0)
		p.gh.On(t, "project_item-add", "", "HTTP 403", 1)
		code, out, errOut := p.run("", "sync")
		if code != 74 || !strings.Contains(errOut, "o/r#7 was created but not added to project org/6") || strings.Count(errOut, "\n") != 1 {
			t.Fatalf("exit = %d, stderr %q", code, errOut)
		}
		if p.todo() != "## Project org/6\n- [ ] issue o/r#7 A new thing\n" || !strings.Contains(out, "1 created") || !strings.Contains(out, "1 failed") {
			t.Errorf("TODO.md = %q, stdout %q", p.todo(), out)
		}
	})
	t.Run("65: malformed heading", func(t *testing.T) {
		const src = "## GitHub nonsense words\n"
		p := newProject(t, src)
		code, _, errOut := p.run("", "sync")
		if code != 65 {
			t.Fatalf("exit = %d, want 65 (stderr %q)", code, errOut)
		}
		if !strings.Contains(errOut, "line 1") {
			t.Errorf("stderr %q lacks the line number", errOut)
		}
		if p.todo() != src {
			t.Errorf("TODO.md changed")
		}
	})
	t.Run("66: no TODO.md and nothing to create it from", func(t *testing.T) {
		p := newProject(t, "")
		for _, a := range [][]string{{"init", "-q"}, {"remote", "add", "origin", "git@github.com:a/b.git"}} {
			if out, err := exec.Command("git", a...).CombinedOutput(); err != nil {
				t.Fatalf("git %v: %v\n%s", a, err, out)
			}
		}
		p.gh.On(t, "issue_list", "[]", "", 0)
		code, _, errOut := p.run("", "sync")
		if code != 66 {
			t.Fatalf("exit = %d, want 66 (stderr %q)", code, errOut)
		}
		if _, err := os.Stat("TODO.md"); err == nil {
			t.Error("TODO.md was created")
		}
	})
	t.Run("66: plain GitHub heading and no origin remote", func(t *testing.T) {
		const src = "## GitHub\n- [ ] issue #1 x\n"
		p := newProject(t, src)
		if out, err := exec.Command("git", "init", "-q").CombinedOutput(); err != nil {
			t.Fatalf("git init: %v\n%s", err, out)
		}
		code, _, errOut := p.run("", "sync")
		if code != 66 || !strings.Contains(errOut, "origin") {
			t.Fatalf("exit = %d, stderr %q; want 66 naming origin", code, errOut)
		}
		if p.todo() != src {
			t.Errorf("TODO.md changed")
		}
	})
	t.Run("69: gh not installed", func(t *testing.T) {
		const src = "## GitHub a/b\n"
		p := newProject(t, src)
		t.Setenv("PATH", t.TempDir())
		code, _, errOut := p.run("", "sync")
		if code != 69 || !strings.Contains(errOut, "gh is not installed") {
			t.Fatalf("exit = %d, stderr %q", code, errOut)
		}
		if p.todo() != src {
			t.Errorf("TODO.md changed")
		}
	})
	t.Run("69: gh not authenticated", func(t *testing.T) {
		const src = "## GitHub a/b\n"
		p := newProject(t, src)
		p.gh.On(t, "auth_token", "", "no token", 1)
		code, _, errOut := p.run("", "sync")
		if code != 69 || !strings.Contains(errOut, "not authenticated") || !strings.Contains(errOut, "gh auth login") {
			t.Fatalf("exit = %d, stderr %q", code, errOut)
		}
		if p.todo() != src || len(p.gh.IssueCalls(t)) != 0 {
			t.Errorf("a failed preflight must change and ask for nothing")
		}
	})
	t.Run("69: GitHub cannot be reached", func(t *testing.T) {
		p := newProject(t, "## GitHub a/b\n")
		p.gh.On(t, "auth_status", "", "no network", 1)
		code, _, errOut := p.run("", "sync")
		if code != 69 || !strings.Contains(errOut, "cannot be reached") {
			t.Fatalf("exit = %d, stderr %q", code, errOut)
		}
	})
	t.Run("74: a gh call fails during the sync", func(t *testing.T) {
		const src = "## GitHub a/b\n- [ ] issue #1 x\n"
		p := newProject(t, src)
		p.gh.On(t, "issue_list", "", "HTTP 502", 1)
		code, _, errOut := p.run("", "sync")
		if code != 74 || !strings.Contains(errOut, "HTTP 502") {
			t.Fatalf("exit = %d, stderr %q", code, errOut)
		}
		if p.todo() != src {
			t.Errorf("TODO.md changed")
		}
	})
}

func TestEveryDocumentedExitCodeIsExercised(t *testing.T) {
	// The codes the help page lists, and where each is produced or why not:
	// 0 2 65 66 69 74 above; 70 is Classify's answer for an unclassified
	// error; 1 and 78 are named in the table but nothing in v0.0.1 returns them.
	for code, class := range map[int]exitClass{0: classOK, 1: classNegative, 2: classUsage, 65: classData,
		66: classNoInput, 69: classUnavailable, 70: classInternal, 74: classIO, 78: classConfig} {
		if class.Code() != code {
			t.Errorf("%s = %d, want %d", class, class.Code(), code)
		}
	}
}

// The worked example in `todo help items` is what sync really does: the issue
// is created from the title, the body comes after it, and the "?" becomes the
// number GitHub assigns.
func TestItemsTopicExampleIsWhatSyncDoes(t *testing.T) {
	_, page, _ := run(t, "help", "items")
	before := "## GitHub\n\n- [ ] issue #? Make the manual say what an item looks like\n" +
		"      The body is the lines after the title, indented to line up under\n" +
		"      the title text.\n\n" +
		"      A blank line inside the body is kept.\n"
	for _, line := range strings.Split(strings.TrimSpace(before), "\n") {
		if line != "" && !strings.Contains(page, strings.TrimLeft(line, " ")) {
			t.Fatalf("page lacks example line %q", line)
		}
	}
	p := newProject(t, before)
	p.gh.On(t, "issue_list", `[]`, "", 0)
	p.gh.On(t, "issue_create", "https://github.com/o/r/issues/7\n", "", 0)
	for _, args := range [][]string{{"init", "-q"}, {"remote", "add", "origin", "https://github.com/o/r.git"}} {
		if out, err := exec.Command("git", args...).CombinedOutput(); err != nil {
			t.Fatalf("git %v: %v %s", args, err, out)
		}
	}
	code, _, errOut := p.run("", "sync")
	if code != 0 {
		t.Fatalf("exit %d, stderr %q", code, errOut)
	}
	if !strings.Contains(p.todo(), "- [ ] issue #7 Make the manual say what an item looks like\n") {
		t.Errorf("TODO.md = %q", p.todo())
	}
}

// A blank line between the title and the body is layout, not body: it is not
// sent, and the body stops at the first nested checkbox item.
func TestCreateSendsBodyWithoutLeadingBlankLines(t *testing.T) {
	p := newProject(t, "## GitHub\n\n- [ ] issue #? A title\n\n      first\n        deeper\n      - [ ] child\n      after child\n")
	p.gh.On(t, "issue_list", `[]`, "", 0)
	p.gh.On(t, "issue_create", "https://github.com/o/r/issues/7\n", "", 0)
	for _, args := range [][]string{{"init", "-q"}, {"remote", "add", "origin", "https://github.com/o/r.git"}} {
		if out, err := exec.Command("git", args...).CombinedOutput(); err != nil {
			t.Fatalf("git %v: %v %s", args, err, out)
		}
	}
	if code, _, errOut := p.run("", "sync"); code != 0 {
		t.Fatalf("exit %d, stderr %q", code, errOut)
	}
	if got, want := p.gh.Stdin(t), "first\n  deeper"; got != want {
		t.Errorf("body sent = %q, want %q", got, want)
	}
}
