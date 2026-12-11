package sudo

import (
	"bytes"
	"errors"
	"fmt"
	"os"
	"os/exec"
	"strings"
	"sync"
)

var ErrPasswordRequired = errors.New("sudo password required")

var ErrWrongPassword = errors.New("wrong password, try again")

type mode int

const (
	modeUnknown mode = iota
	modeDirect
	modeNoPassword
	modePassword
)

type Session struct {
	mu       sync.Mutex
	mode     mode
	sudoPath string
	password []byte

	geteuid  func() int
	lookPath func(string) (string, error)
}

func NewSession() *Session {
	return &Session{geteuid: os.Geteuid, lookPath: exec.LookPath}
}

func (s *Session) detect() error {
	if s.mode != modeUnknown {
		return nil
	}

	if euid := s.geteuid(); euid == 0 || euid == -1 {
		s.mode = modeDirect
		return nil
	}

	path, err := s.lookPath("sudo")
	if err != nil {
		return errors.New("this action needs root, but sudo was not found. Run mozkit as root or install sudo")
	}
	s.sudoPath = path

	if exec.Command(path, "-k", "-n", "true").Run() == nil {
		s.mode = modeNoPassword
	} else {
		s.mode = modePassword
	}
	return nil
}

func (s *Session) NeedsPassword() (bool, error) {
	s.mu.Lock()
	defer s.mu.Unlock()

	if err := s.detect(); err != nil {
		return false, err
	}
	return s.mode == modePassword && s.password == nil, nil
}

func (s *Session) Authenticate(password string) error {
	s.mu.Lock()
	defer s.mu.Unlock()

	if err := s.detect(); err != nil {
		return err
	}
	if s.mode != modePassword {
		return nil
	}
	if password == "" {
		return ErrWrongPassword
	}

	pw := []byte(password)
	cmd := s.passwordCommand(pw, "true")
	cmd.Env = append(os.Environ(), "LC_ALL=C")
	var stderr bytes.Buffer
	cmd.Stderr = &stderr

	if err := cmd.Run(); err != nil {
		wipe(pw)
		msg := stderr.String()
		if strings.Contains(msg, "incorrect password") || strings.Contains(msg, "Sorry, try again") {
			return ErrWrongPassword
		}
		if msg = strings.TrimSpace(msg); msg != "" {
			return fmt.Errorf("sudo refused: %s", msg)
		}
		return fmt.Errorf("sudo refused: %w", err)
	}

	wipe(s.password)
	s.password = pw
	return nil
}

func (s *Session) Command(name string, args ...string) (*exec.Cmd, error) {
	s.mu.Lock()
	defer s.mu.Unlock()

	if err := s.detect(); err != nil {
		return nil, err
	}

	switch s.mode {
	case modeDirect:
		return exec.Command(name, args...), nil
	case modeNoPassword:
		return exec.Command(s.sudoPath, append([]string{"-n", "--", name}, args...)...), nil
	default:
		if s.password == nil {
			return nil, ErrPasswordRequired
		}
		return s.passwordCommand(s.password, name, args...), nil
	}
}

func (s *Session) passwordCommand(password []byte, name string, args ...string) *exec.Cmd {
	argv := append([]string{"-S", "-k", "-p", "", "--", name}, args...)
	cmd := exec.Command(s.sudoPath, argv...)

	stdin := make([]byte, 0, len(password)+1)
	stdin = append(stdin, password...)
	stdin = append(stdin, '\n')
	cmd.Stdin = bytes.NewReader(stdin)
	return cmd
}

func (s *Session) Forget() {
	s.mu.Lock()
	defer s.mu.Unlock()
	wipe(s.password)
	s.password = nil
}

func wipe(b []byte) {
	for i := range b {
		b[i] = 0
	}
}
