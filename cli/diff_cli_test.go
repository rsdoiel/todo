package cli

import (
	"strings"
	"testing"
)

func TestDiffVerb(t *testing.T) {
	t.Run("0: in step prints nothing", func(t *testing.T) {
		p := newProject(t, "## GitHub a/b\n- [ ] issue #1 same\n")
		p.gh.On(t, "issue_list", `[{"number":1,"title":"same","body":"","state":"OPEN"}]`, "", 0)
		code, out, errOut := p.run("", "diff")
		if code != 0 || out != "" || errOut != "" {
			t.Fatalf("exit %d, stdout %q, stderr %q", code, out, errOut)
		}
	})
	t.Run("1: an issue added upstream shows as a diff, and nothing is written", func(t *testing.T) {
		const src = "## GitHub a/b\n- [ ] issue #1 same\n"
		p := newProject(t, src)
		p.gh.On(t, "issue_list", `[{"number":1,"title":"same","body":"","state":"OPEN"},{"number":3,"title":"New one","body":"b","state":"OPEN"}]`, "", 0)
		code, out, errOut := p.run("", "diff")
		if code != 1 || errOut != "" {
			t.Fatalf("exit %d, stderr %q (the answer is no, not an error)", code, errOut)
		}
		for _, s := range []string{"--- TODO.md\n", "+++ TODO.md (after sync)\n", "+- [ ] issue #3 New one\n", "+      b\n", "diff: 1 added"} {
			if !strings.Contains(out, s) {
				t.Errorf("stdout lacks %q:\n%s", s, out)
			}
		}
		if p.todo() != src {
			t.Errorf("TODO.md changed: %q", p.todo())
		}
	})
	t.Run("1: a checked item whose issue is open changes only GitHub", func(t *testing.T) {
		const src = "## GitHub a/b\n- [x] issue #4 done\n"
		p := newProject(t, src)
		p.gh.On(t, "issue_list", `[{"number":4,"title":"done","body":"","state":"OPEN"}]`, "", 0)
		p.gh.On(t, "issue_close", "", "", 0)
		code, out, _ := p.run("", "diff")
		if code != 1 {
			t.Fatalf("exit %d, want 1 (stdout %q)", code, out)
		}
		for _, c := range p.gh.IssueCalls(t) {
			if strings.HasPrefix(c, "issue close") {
				t.Errorf("diff closed an issue: %q", c)
			}
		}
		if strings.Contains(out, "add a comment") {
			t.Errorf("diff asked the closing question: %q", out)
		}
	})
	t.Run("65: malformed", func(t *testing.T) {
		p := newProject(t, "## GitHub nonsense words\n")
		if code, _, _ := p.run("", "diff"); code != 65 {
			t.Errorf("exit %d, want 65", code)
		}
	})
	t.Run("66: no file and no issues", func(t *testing.T) {
		p := newProject(t, "")
		p.gh.On(t, "issue_list", `[]`, "", 0)
		code, out, _ := p.run("", "diff")
		// With no TODO.md sync has no origin to ask, so it is a missing input.
		if code != 66 || out != "" {
			t.Errorf("exit %d, stdout %q, want 66", code, out)
		}
	})
	t.Run("2: arguments", func(t *testing.T) {
		p := newProject(t, "## GitHub a/b\n")
		for _, args := range [][]string{{"diff", "x"}, {"diff", "--bogus"}} {
			if code, _, _ := p.run("", args...); code != 2 {
				t.Errorf("%v: exit %d, want 2", args, code)
			}
		}
		if code, out, _ := p.run("", "diff", "-h"); code != 0 || !strings.Contains(out, "todo diff") {
			t.Errorf("diff -h: exit %d, stdout %q", code, out)
		}
	})
}

func TestDiffShowsTheChangesOnGitHub(t *testing.T) {
	const src = "## GitHub a/b\n- [x] issue #4 done\n- [ ] issue #? Brand new\n      its body\n"
	p := newProject(t, src)
	p.gh.On(t, "issue_list", `[{"number":4,"title":"done","body":"","state":"OPEN"}]`, "", 0)
	code, out, errOut := p.run("", "diff")
	if code != 1 || errOut != "" {
		t.Fatalf("exit %d, stderr %q", code, errOut)
	}
	// The file does not change, so there is no diff, only the GitHub side.
	want := "close a/b#4 done\ncreate a/b Brand new\ndiff: 0 added, 0 updated, 0 checked, 1 closed, 1 created, 0 failed\n"
	if out != want {
		t.Errorf("stdout:\n%s\nwant:\n%s", out, want)
	}
	if p.todo() != src {
		t.Errorf("TODO.md changed")
	}
}

func TestDiffPutsTheFileDiffBeforeTheGitHubLines(t *testing.T) {
	p := newProject(t, "## GitHub a/b\n- [x] issue #4 done\n")
	p.gh.On(t, "issue_list", `[{"number":4,"title":"done","body":"","state":"OPEN"},{"number":5,"title":"Added","body":"","state":"OPEN"}]`, "", 0)
	_, out, _ := p.run("", "diff")
	i, j, k := strings.Index(out, "+- [ ] issue #5"), strings.Index(out, "close a/b#4"), strings.Index(out, "diff: ")
	if i < 0 || j < i || k < j {
		t.Errorf("order wrong:\n%s", out)
	}
}
