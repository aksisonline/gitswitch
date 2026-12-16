package git

import (
	"os"
	"os/exec"
	"path/filepath"
	"reflect"
	"testing"
)

func TestSSHKeyPathQuotingRoundTrip(t *testing.T) {
	for _, path := range []string{"/home/a/.ssh/id_work", "/home/a/my keys/id", "/home/a/it's/id", `/tmp/$x "y"/id`} {
		cmd := "ssh -i " + quoteIfNeeded(path) + " -o IdentitiesOnly=yes"
		want := []string{"ssh", "-i", path, "-o", "IdentitiesOnly=yes"}
		if got := splitShellWords(cmd); !reflect.DeepEqual(got, want) {
			t.Errorf("%q: got %q want %q", path, got, want)
		}
	}
}

func TestReauthorUntrackedEmptyAndAbort(t *testing.T) {
	dir := t.TempDir()
	run := func(args ...string) {
		t.Helper()
		c := exec.Command("git", args...)
		c.Dir = dir
		c.Env = append(os.Environ(), "GIT_AUTHOR_NAME=o", "GIT_AUTHOR_EMAIL=o@o.io", "GIT_COMMITTER_NAME=o", "GIT_COMMITTER_EMAIL=o@o.io", "GIT_CONFIG_GLOBAL=/dev/null")
		if out, err := c.CombinedOutput(); err != nil {
			t.Fatalf("git %v: %v\n%s", args, err, out)
		}
	}
	run("init", "-q")
	os.WriteFile(filepath.Join(dir, "a"), []byte("a"), 0644)
	run("add", "a")
	run("commit", "-q", "-m", "one")
	run("commit", "-q", "--allow-empty", "-m", "empty")
	os.WriteFile(filepath.Join(dir, "untracked"), []byte("u"), 0644)

	wd, _ := os.Getwd()
	defer os.Chdir(wd)
	os.Chdir(dir)
	if !IsWorkingTreeClean() {
		t.Fatal("untracked file should not count as dirty")
	}
	t.Setenv("GIT_CONFIG_GLOBAL", "/dev/null")
	if err := Reauthor("HEAD~1", "", "New", "new@n.io"); err != nil {
		t.Fatalf("reauthor across empty commit: %v", err)
	}
	out, _ := exec.Command("git", "log", "--format=%ae").Output()
	if string(out) != "new@n.io\no@o.io\n" {
		t.Fatalf("authors: %q", out)
	}
	if err := Reauthor("no-such-ref", "", "New", "new@n.io"); err == nil {
		t.Fatal("expected failure")
	}
	if _, err := os.Stat(filepath.Join(dir, ".git", "rebase-merge")); err == nil {
		t.Fatal("repo left mid-rebase")
	}
}
