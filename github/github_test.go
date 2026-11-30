package github

import (
	"errors"
	"os"
	"os/exec"
	"path/filepath"
	"reflect"
	"strconv"
	"strings"
	"testing"
	"time"
)

// fakeGH puts a script named gh first on PATH. It records each call's
// arguments (one line per call, fields separated by 0x1f) and its standard
// input, and answers from files in the returned directory. For a call
// "issue view 7 ..." it looks for issue_view_7.{out,err,code}, then
// issue_view.{out,err,code}; with none it exits 0 and prints nothing.
type fakeGH struct{ dir string }

func newFakeGH(t *testing.T) *fakeGH {
	t.Helper()
	dir := t.TempDir()
	script := `#!/bin/sh
d="` + dir + `"
printf '%s\037' "$@" >> "$d/calls.log"
printf '\036' >> "$d/calls.log"
cat > "$d/stdin.last"
for k in "$1_$2_$3" "$1_$2"; do
  if [ -e "$d/$k.out" ] || [ -e "$d/$k.err" ] || [ -e "$d/$k.code" ]; then
    [ -e "$d/$k.out" ] && cat "$d/$k.out"
    [ -e "$d/$k.err" ] && cat "$d/$k.err" >&2
    [ -e "$d/$k.sleep" ] && sleep "$(cat "$d/$k.sleep")"
    if [ -e "$d/$k.code" ]; then exit "$(cat "$d/$k.code")"; fi
    exit 0
  fi
done
exit 0
`
	bin := t.TempDir()
	if err := os.WriteFile(filepath.Join(bin, "gh"), []byte(script), 0o755); err != nil {
		t.Fatal(err)
	}
	t.Setenv("PATH", bin+string(os.PathListSeparator)+os.Getenv("PATH"))
	return &fakeGH{dir: dir}
}

// on sets the canned answer for a key such as "issue_list".
func (f *fakeGH) on(t *testing.T, key, out, errText string, code int) {
	t.Helper()
	w := func(ext, s string) {
		if err := os.WriteFile(filepath.Join(f.dir, key+ext), []byte(s), 0o644); err != nil {
			t.Fatal(err)
		}
	}
	if out != "" {
		w(".out", out)
	}
	if errText != "" {
		w(".err", errText)
	}
	w(".code", strconv.Itoa(code))
}

func intToBytes(n int) []byte { return []byte(strconv.Itoa(n)) }

// calls returns the recorded argument lists.
func (f *fakeGH) calls(t *testing.T) [][]string {
	t.Helper()
	data, err := os.ReadFile(filepath.Join(f.dir, "calls.log"))
	if os.IsNotExist(err) {
		return nil
	}
	if err != nil {
		t.Fatal(err)
	}
	var out [][]string
	for _, line := range strings.Split(strings.TrimSuffix(string(data), "\x1e"), "\x1e") {
		out = append(out, strings.Split(strings.TrimSuffix(line, "\x1f"), "\x1f"))
	}
	return out
}

func (f *fakeGH) stdin(t *testing.T) string {
	t.Helper()
	b, err := os.ReadFile(filepath.Join(f.dir, "stdin.last"))
	if err != nil {
		t.Fatal(err)
	}
	return string(b)
}

func TestPreflight(t *testing.T) {
	t.Run("ok", func(t *testing.T) {
		f := newFakeGH(t)
		f.on(t, "auth_token", "SECRET-TOKEN\n", "", 0)
		f.on(t, "auth_status", "", "", 0)
		if err := New("").Preflight(); err != nil {
			t.Fatalf("Preflight = %v", err)
		}
	})
	t.Run("gh not installed", func(t *testing.T) {
		t.Setenv("PATH", t.TempDir())
		err := New("").Preflight()
		if !errors.Is(err, ErrNotInstalled) {
			t.Fatalf("err = %v, want ErrNotInstalled", err)
		}
	})
	t.Run("not authenticated", func(t *testing.T) {
		f := newFakeGH(t)
		f.on(t, "auth_token", "", "no oauth token found", 1)
		err := New("").Preflight()
		if !errors.Is(err, ErrNotAuthenticated) {
			t.Fatalf("err = %v, want ErrNotAuthenticated", err)
		}
		if !strings.Contains(err.Error(), "gh auth login") {
			t.Errorf("message %q lacks the hint", err)
		}
	})
	t.Run("token present but status fails", func(t *testing.T) {
		f := newFakeGH(t)
		f.on(t, "auth_token", "SECRET-TOKEN\n", "", 0)
		f.on(t, "auth_status", "", "X Failed to log in", 1)
		err := New("").Preflight()
		if !errors.Is(err, ErrUnreachable) {
			t.Fatalf("err = %v, want ErrUnreachable", err)
		}
		if strings.Contains(err.Error(), "SECRET-TOKEN") {
			t.Errorf("error leaks the token: %q", err)
		}
	})
	t.Run("distinct messages", func(t *testing.T) {
		msgs := map[string]bool{ErrNotInstalled.Error(): true, ErrNotAuthenticated.Error(): true, ErrUnreachable.Error(): true}
		if len(msgs) != 3 {
			t.Errorf("the three unavailable cases share a message")
		}
	})
}

const listJSON = `[{"number":1,"title":"Prototype","body":"first\r\nsecond","state":"OPEN"},{"number":3,"title":"# Three","body":"","state":"OPEN"}]`

func TestListOpen(t *testing.T) {
	f := newFakeGH(t)
	f.on(t, "issue_list", listJSON, "", 0)
	got, err := New("").ListOpen("a/b")
	if err != nil {
		t.Fatal(err)
	}
	want := []Issue{
		{Number: 1, Title: "Prototype", Body: "first\r\nsecond", State: "OPEN"},
		{Number: 3, Title: "# Three", State: "OPEN"},
	}
	if !reflect.DeepEqual(got, want) {
		t.Errorf("issues = %+v\nwant %+v", got, want)
	}
	wantArgs := []string{"issue", "list", "-R", "a/b", "--state", "open", "--limit", "1000", "--json", "number,title,body,state"}
	if c := f.calls(t); len(c) != 1 || !reflect.DeepEqual(c[0], wantArgs) {
		t.Errorf("calls = %q, want %q", c, wantArgs)
	}
}

func TestListOpenFailures(t *testing.T) {
	t.Run("gh fails", func(t *testing.T) {
		f := newFakeGH(t)
		f.on(t, "issue_list", "", "could not resolve repository\nsecond line", 1)
		_, err := New("").ListOpen("a/b")
		if !errors.Is(err, ErrCommand) {
			t.Fatalf("err = %v, want ErrCommand", err)
		}
		if !strings.Contains(err.Error(), "could not resolve repository") || strings.Contains(err.Error(), "second line") {
			t.Errorf("message %q should carry gh's first stderr line only", err)
		}
	})
	t.Run("not JSON", func(t *testing.T) {
		f := newFakeGH(t)
		f.on(t, "issue_list", "<html>", "", 0)
		if _, err := New("").ListOpen("a/b"); !errors.Is(err, ErrCommand) {
			t.Fatalf("err = %v, want ErrCommand", err)
		}
	})
	t.Run("too many to be sure", func(t *testing.T) {
		f := newFakeGH(t)
		var b strings.Builder
		b.WriteString("[")
		for i := 1; i <= 1000; i++ {
			if i > 1 {
				b.WriteString(",")
			}
			b.WriteString(`{"number":` + string(intToBytes(i)) + `,"title":"t","body":"","state":"OPEN"}`)
		}
		b.WriteString("]")
		f.on(t, "issue_list", b.String(), "", 0)
		if _, err := New("").ListOpen("a/b"); !errors.Is(err, ErrCommand) {
			t.Fatalf("err = %v, want ErrCommand for a possibly truncated list", err)
		}
	})
}

func TestView(t *testing.T) {
	f := newFakeGH(t)
	f.on(t, "issue_view_7", `{"number":7,"title":"Done","body":"b","state":"CLOSED"}`, "", 0)
	got, err := New("").View("a/b", 7)
	if err != nil {
		t.Fatal(err)
	}
	if got != (Issue{Number: 7, Title: "Done", Body: "b", State: "CLOSED"}) {
		t.Errorf("issue = %+v", got)
	}
	want := []string{"issue", "view", "7", "-R", "a/b", "--json", "number,title,body,state"}
	if c := f.calls(t); len(c) != 1 || !reflect.DeepEqual(c[0], want) {
		t.Errorf("calls = %q, want %q", c, want)
	}
	f.on(t, "issue_view_8", "", "no issue", 1)
	if _, err := New("").View("a/b", 8); !errors.Is(err, ErrCommand) {
		t.Errorf("err = %v, want ErrCommand", err)
	}
}

func TestIssueOpen(t *testing.T) {
	if !(Issue{State: "OPEN"}).Open() || (Issue{State: "CLOSED"}).Open() {
		t.Error("Open() wrong")
	}
}

func TestClose(t *testing.T) {
	f := newFakeGH(t)
	c := New("")
	if err := c.Close("a/b", 7, ""); err != nil {
		t.Fatal(err)
	}
	if err := c.Close("a/b", 8, "Done in v1.\nSecond line."); err != nil {
		t.Fatal(err)
	}
	want := [][]string{
		{"issue", "close", "7", "-R", "a/b"},
		{"issue", "close", "8", "-R", "a/b", "--comment", "Done in v1.\nSecond line."},
	}
	if got := f.calls(t); !reflect.DeepEqual(got, want) {
		t.Errorf("calls = %q, want %q", got, want)
	}
	f.on(t, "issue_close_9", "", "denied", 1)
	if err := c.Close("a/b", 9, ""); !errors.Is(err, ErrCommand) {
		t.Errorf("err = %v, want ErrCommand", err)
	}
}

func TestCreate(t *testing.T) {
	f := newFakeGH(t)
	f.on(t, "issue_create", "https://github.com/a/b/issues/42\n", "", 0)
	n, err := New("").Create("a/b", "A title", "line one\n- line two\n")
	if err != nil {
		t.Fatal(err)
	}
	if n != 42 {
		t.Errorf("number = %d, want 42", n)
	}
	want := []string{"issue", "create", "-R", "a/b", "--title", "A title", "--body-file", "-"}
	if c := f.calls(t); len(c) != 1 || !reflect.DeepEqual(c[0], want) {
		t.Errorf("calls = %q, want %q", c, want)
	}
	if got := f.stdin(t); got != "line one\n- line two\n" {
		t.Errorf("body on stdin = %q", got)
	}
	f.on(t, "issue_create", "created, no url here\n", "", 0)
	if _, err := New("").Create("a/b", "t", ""); !errors.Is(err, ErrCommand) {
		t.Errorf("err = %v, want ErrCommand when the number cannot be read", err)
	}
}

func TestTimeoutIsUnreachable(t *testing.T) {
	f := newFakeGH(t)
	if err := os.WriteFile(filepath.Join(f.dir, "issue_list.sleep"), []byte("5"), 0o644); err != nil {
		t.Fatal(err)
	}
	f.on(t, "issue_list", "[]", "", 0)
	c := New("")
	c.Timeout = 100 * time.Millisecond
	start := time.Now()
	_, err := c.ListOpen("a/b")
	if !errors.Is(err, ErrUnreachable) {
		t.Fatalf("err = %v, want ErrUnreachable", err)
	}
	if time.Since(start) > 3*time.Second {
		t.Errorf("did not stop at the timeout")
	}
}

func TestRepoFromRemote(t *testing.T) {
	tests := []struct{ url, want string }{
		{"git@github.com:rsdoiel/todo.git", "rsdoiel/todo"},
		{"git@github.com:rsdoiel/todo", "rsdoiel/todo"},
		{"https://github.com/rsdoiel/todo.git", "rsdoiel/todo"},
		{"https://github.com/rsdoiel/todo", "rsdoiel/todo"},
		{"https://github.com/rsdoiel/todo/", "rsdoiel/todo"},
		{"ssh://git@github.com/rsdoiel/todo.git", "rsdoiel/todo"},
		{"https://user:pw@github.com/rsdoiel/todo.git", "rsdoiel/todo"},
		{"git@github.com:a/b.c.git", "a/b.c"},
	}
	for _, tt := range tests {
		got, err := RepoFromRemote(tt.url)
		if err != nil || got != tt.want {
			t.Errorf("RepoFromRemote(%q) = %q, %v; want %q", tt.url, got, err, tt.want)
		}
	}
	for _, bad := range []string{"", "nonsense", "https://github.com/onlyowner", "/local/path/repo"} {
		if _, err := RepoFromRemote(bad); !errors.Is(err, ErrNoRemote) {
			t.Errorf("RepoFromRemote(%q) err = %v, want ErrNoRemote", bad, err)
		}
	}
}

func TestOriginRepo(t *testing.T) {
	if _, err := exec.LookPath("git"); err != nil {
		t.Skip("git not installed")
	}
	git := func(dir string, args ...string) {
		t.Helper()
		cmd := exec.Command("git", args...)
		cmd.Dir = dir
		if out, err := cmd.CombinedOutput(); err != nil {
			t.Fatalf("git %v: %v\n%s", args, err, out)
		}
	}
	t.Run("with origin", func(t *testing.T) {
		dir := t.TempDir()
		git(dir, "init", "-q")
		git(dir, "remote", "add", "origin", "git@github.com:rsdoiel/todo.git")
		got, err := OriginRepo(dir)
		if err != nil || got != "rsdoiel/todo" {
			t.Errorf("OriginRepo = %q, %v", got, err)
		}
	})
	t.Run("no origin", func(t *testing.T) {
		dir := t.TempDir()
		git(dir, "init", "-q")
		_, err := OriginRepo(dir)
		if !errors.Is(err, ErrNoRemote) {
			t.Fatalf("err = %v, want ErrNoRemote", err)
		}
		if !strings.Contains(err.Error(), "origin") {
			t.Errorf("message %q should say there is no origin remote", err)
		}
	})
	t.Run("not a repository", func(t *testing.T) {
		if _, err := OriginRepo(t.TempDir()); !errors.Is(err, ErrNoRemote) {
			t.Fatalf("err = %v, want ErrNoRemote", err)
		}
	})
}
