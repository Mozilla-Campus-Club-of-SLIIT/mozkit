package sudo

import (
	"errors"
	"os"
	"path/filepath"
	"runtime"
	"testing"
)

const fakeSudo = `#!/bin/sh
if [ "$*" = "-k -n true" ]; then
  [ "$FAKE_NOPASSWD" = 1 ] && exit 0
  echo "sudo: a password is required" >&2
  exit 1
fi
if [ "$1" = "-n" ]; then
  shift 2
  exec "$@"
fi
IFS= read -r pw
if [ "$pw" != "$FAKE_PASSWORD" ]; then
  echo "Sorry, try again." >&2
  echo "sudo: 1 incorrect password attempt" >&2
  exit 1
fi
while [ "$1" != "--" ]; do shift; done
shift
exec "$@"
`

func newTestSession(t *testing.T, euid int) *Session {
	t.Helper()
	if runtime.GOOS == "windows" {
		t.Skip("fake sudo needs a POSIX shell")
	}
	path := filepath.Join(t.TempDir(), "sudo")
	if err := os.WriteFile(path, []byte(fakeSudo), 0o755); err != nil {
		t.Fatal(err)
	}
	t.Setenv("FAKE_PASSWORD", "hunter2")
	t.Setenv("FAKE_NOPASSWD", "0")
	return &Session{
		geteuid:  func() int { return euid },
		lookPath: func(string) (string, error) { return path, nil },
	}
}

func TestRootSkipsPassword(t *testing.T) {
	s := newTestSession(t, 0)
	need, err := s.NeedsPassword()
	if err != nil || need {
		t.Fatalf("NeedsPassword() = %v, %v; want false, nil", need, err)
	}
	cmd, err := s.Command("true")
	if err != nil {
		t.Fatal(err)
	}
	if filepath.Base(cmd.Path) == "sudo" {
		t.Fatalf("root should not go through sudo, got %v", cmd.Args)
	}
}

func TestPasswordlessSudoSkipsPassword(t *testing.T) {
	s := newTestSession(t, 1000)
	t.Setenv("FAKE_NOPASSWD", "1")
	need, err := s.NeedsPassword()
	if err != nil || need {
		t.Fatalf("NeedsPassword() = %v, %v; want false, nil", need, err)
	}
	cmd, err := s.Command("echo", "ok")
	if err != nil {
		t.Fatal(err)
	}
	if out, err := cmd.Output(); err != nil || string(out) != "ok\n" {
		t.Fatalf("output = %q, %v", out, err)
	}
}

func TestWrongThenRightPassword(t *testing.T) {
	s := newTestSession(t, 1000)

	if need, err := s.NeedsPassword(); err != nil || !need {
		t.Fatalf("NeedsPassword() = %v, %v; want true, nil", need, err)
	}
	if _, err := s.Command("true"); !errors.Is(err, ErrPasswordRequired) {
		t.Fatalf("Command before auth: err = %v, want ErrPasswordRequired", err)
	}

	if err := s.Authenticate("nope"); !errors.Is(err, ErrWrongPassword) {
		t.Fatalf("Authenticate(wrong) = %v, want ErrWrongPassword", err)
	}
	if err := s.Authenticate(""); !errors.Is(err, ErrWrongPassword) {
		t.Fatalf("Authenticate(empty) = %v, want ErrWrongPassword", err)
	}
	if err := s.Authenticate("hunter2"); err != nil {
		t.Fatalf("Authenticate(right) = %v", err)
	}
	if need, _ := s.NeedsPassword(); need {
		t.Fatal("password should be reused after Authenticate")
	}

	for i := 0; i < 2; i++ {
		cmd, err := s.Command("cat")
		if err != nil {
			t.Fatal(err)
		}
		out, err := cmd.Output()
		if err != nil {
			t.Fatalf("run %d: %v", i, err)
		}
		if len(out) != 0 {
			t.Fatalf("run %d: command saw %q on stdin", i, out)
		}
	}

	s.Forget()
	if need, _ := s.NeedsPassword(); !need {
		t.Fatal("Forget should drop the password")
	}
}

func TestMissingSudo(t *testing.T) {
	s := &Session{
		geteuid:  func() int { return 1000 },
		lookPath: func(string) (string, error) { return "", errors.New("not found") },
	}
	if _, err := s.NeedsPassword(); err == nil {
		t.Fatal("want an error when sudo is missing")
	}
}
