package github

import (
	"errors"
	"github.com/rsdoiel/todo/internal/fakegh"
	"os/exec"
	"reflect"
	"strconv"
	"strings"
	"testing"
	"time"
)

func TestPreflight(t *testing.T) {
	t.Run("ok", func(t *testing.T) {
		f := fakegh.New(t)
		f.On(t, "auth_token", "SECRET-TOKEN\n", "", 0)
		f.On(t, "auth_status", "", "", 0)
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
		f := fakegh.New(t)
		f.On(t, "auth_token", "", "no oauth token found", 1)
		err := New("").Preflight()
		if !errors.Is(err, ErrNotAuthenticated) {
			t.Fatalf("err = %v, want ErrNotAuthenticated", err)
		}
		if !strings.Contains(err.Error(), "gh auth login") {
			t.Errorf("message %q lacks the hint", err)
		}
	})
	t.Run("token present but status fails", func(t *testing.T) {
		f := fakegh.New(t)
		f.On(t, "auth_token", "SECRET-TOKEN\n", "", 0)
		f.On(t, "auth_status", "", "X Failed to log in", 1)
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
	f := fakegh.New(t)
	f.On(t, "issue_list", listJSON, "", 0)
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
	if c := f.Calls(t); len(c) != 1 || !reflect.DeepEqual(c[0], wantArgs) {
		t.Errorf("calls = %q, want %q", c, wantArgs)
	}
}

func TestListOpenFailures(t *testing.T) {
	t.Run("gh fails", func(t *testing.T) {
		f := fakegh.New(t)
		f.On(t, "issue_list", "", "could not resolve repository\nsecond line", 1)
		_, err := New("").ListOpen("a/b")
		if !errors.Is(err, ErrCommand) {
			t.Fatalf("err = %v, want ErrCommand", err)
		}
		if !strings.Contains(err.Error(), "could not resolve repository") || strings.Contains(err.Error(), "second line") {
			t.Errorf("message %q should carry gh's first stderr line only", err)
		}
	})
	t.Run("not JSON", func(t *testing.T) {
		f := fakegh.New(t)
		f.On(t, "issue_list", "<html>", "", 0)
		if _, err := New("").ListOpen("a/b"); !errors.Is(err, ErrCommand) {
			t.Fatalf("err = %v, want ErrCommand", err)
		}
	})
	t.Run("too many to be sure", func(t *testing.T) {
		f := fakegh.New(t)
		var b strings.Builder
		b.WriteString("[")
		for i := 1; i <= 1000; i++ {
			if i > 1 {
				b.WriteString(",")
			}
			b.WriteString(`{"number":` + strconv.Itoa(i) + `,"title":"t","body":"","state":"OPEN"}`)
		}
		b.WriteString("]")
		f.On(t, "issue_list", b.String(), "", 0)
		if _, err := New("").ListOpen("a/b"); !errors.Is(err, ErrCommand) {
			t.Fatalf("err = %v, want ErrCommand for a possibly truncated list", err)
		}
	})
}

func TestView(t *testing.T) {
	f := fakegh.New(t)
	f.On(t, "issue_view_7", `{"number":7,"title":"Done","body":"b","state":"CLOSED"}`, "", 0)
	got, err := New("").View("a/b", 7)
	if err != nil {
		t.Fatal(err)
	}
	if got != (Issue{Number: 7, Title: "Done", Body: "b", State: "CLOSED"}) {
		t.Errorf("issue = %+v", got)
	}
	want := []string{"issue", "view", "7", "-R", "a/b", "--json", "number,title,body,state"}
	if c := f.Calls(t); len(c) != 1 || !reflect.DeepEqual(c[0], want) {
		t.Errorf("calls = %q, want %q", c, want)
	}
	f.On(t, "issue_view_8", "", "no issue", 1)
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
	f := fakegh.New(t)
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
	if got := f.Calls(t); !reflect.DeepEqual(got, want) {
		t.Errorf("calls = %q, want %q", got, want)
	}
	f.On(t, "issue_close_9", "", "denied", 1)
	if err := c.Close("a/b", 9, ""); !errors.Is(err, ErrCommand) {
		t.Errorf("err = %v, want ErrCommand", err)
	}
}

func TestCreate(t *testing.T) {
	f := fakegh.New(t)
	f.On(t, "issue_create", "https://github.com/a/b/issues/42\n", "", 0)
	n, err := New("").Create("a/b", "A title", "line one\n- line two\n")
	if err != nil {
		t.Fatal(err)
	}
	if n != 42 {
		t.Errorf("number = %d, want 42", n)
	}
	want := []string{"issue", "create", "-R", "a/b", "--title", "A title", "--body-file", "-"}
	if c := f.Calls(t); len(c) != 1 || !reflect.DeepEqual(c[0], want) {
		t.Errorf("calls = %q, want %q", c, want)
	}
	if got := f.Stdin(t); got != "line one\n- line two\n" {
		t.Errorf("body on stdin = %q", got)
	}
	f.On(t, "issue_create", "created, no url here\n", "", 0)
	if _, err := New("").Create("a/b", "t", ""); !errors.Is(err, ErrCommand) {
		t.Errorf("err = %v, want ErrCommand when the number cannot be read", err)
	}
}

func TestTimeoutIsUnreachable(t *testing.T) {
	f := fakegh.New(t)
	f.Sleep(t, "issue_list", 5)
	f.On(t, "issue_list", "[]", "", 0)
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

func TestParseRemoteGivesTheHost(t *testing.T) {
	tests := []struct{ url, host, repo string }{
		{"git@github.com:rsdoiel/todo.git", "github.com", "rsdoiel/todo"},
		{"https://github.com/rsdoiel/todo", "github.com", "rsdoiel/todo"},
		{"ssh://git@github.com:22/rsdoiel/todo.git", "github.com", "rsdoiel/todo"},
		{"https://user:pw@GitHub.com/rsdoiel/todo.git", "github.com", "rsdoiel/todo"},
		{"git@gitlab.com:a/b.git", "gitlab.com", "a/b"},
		{"https://git.example.org/a/b", "git.example.org", "a/b"},
	}
	for _, tt := range tests {
		host, repo, err := ParseRemote(tt.url)
		if err != nil || host != tt.host || repo != tt.repo {
			t.Errorf("ParseRemote(%q) = %q, %q, %v; want %q, %q", tt.url, host, repo, err, tt.host, tt.repo)
		}
	}
	if _, _, err := ParseRemote("nonsense"); !errors.Is(err, ErrNoRemote) {
		t.Errorf("err = %v, want ErrNoRemote", err)
	}
}

func TestOriginGivesHostAndRepo(t *testing.T) {
	if _, err := exec.LookPath("git"); err != nil {
		t.Skip("git not installed")
	}
	dir := t.TempDir()
	for _, a := range [][]string{{"init", "-q"}, {"remote", "add", "origin", "git@gitlab.com:a/b.git"}} {
		cmd := exec.Command("git", a...)
		cmd.Dir = dir
		if out, err := cmd.CombinedOutput(); err != nil {
			t.Fatalf("git %v: %v\n%s", a, err, out)
		}
	}
	host, repo, err := Origin(dir)
	if err != nil || host != "gitlab.com" || repo != "a/b" {
		t.Errorf("Origin = %q, %q, %v", host, repo, err)
	}
	if _, _, err := Origin(t.TempDir()); !errors.Is(err, ErrNoRemote) {
		t.Errorf("err = %v, want ErrNoRemote outside a repository", err)
	}
}
