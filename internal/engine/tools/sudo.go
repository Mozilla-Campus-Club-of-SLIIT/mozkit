package tools

import (
	"bytes"
	"context"
	"errors"
	"os"
	"os/exec"
	"strings"
	"sync"
)

var ErrWrongPassword = errors.New("wrong password, try again")

type sudoMode int

const (
	sudoUnchecked sudoMode = iota
	sudoNotNeeded
	sudoNoPassword
	sudoPassword
)

type SudoSession struct {
	mu       sync.Mutex
	mode     sudoMode
	password []byte
}

func NewSudoSession() *SudoSession {
	return &SudoSession{}
}

func (s *SudoSession) detect() error {
	if s.mode != sudoUnchecked {
		return nil
	}
	if os.Geteuid() == 0 {
		s.mode = sudoNotNeeded
		return nil
	}
	if _, err := exec.LookPath("sudo"); err != nil {
		return errors.New("this action needs administrator rights, but sudo is not installed")
	}
	if exec.Command("sudo", "-k", "-n", "true").Run() == nil {
		s.mode = sudoNoPassword
		return nil
	}
	s.mode = sudoPassword
	return nil
}

func (s *SudoSession) NeedsPassword() (bool, error) {
	s.mu.Lock()
	defer s.mu.Unlock()
	if err := s.detect(); err != nil {
		return false, err
	}
	return s.mode == sudoPassword && s.password == nil, nil
}

func (s *SudoSession) Authenticate(password string) error {
	s.mu.Lock()
	defer s.mu.Unlock()
	if err := s.detect(); err != nil {
		return err
	}
	if s.mode != sudoPassword {
		return nil
	}

	pw := []byte(password + "\n")
	cmd := exec.Command("sudo", "-k", "-S", "-p", "", "true")
	cmd.Stdin = bytes.NewReader(pw)
	var stderr bytes.Buffer
	cmd.Stderr = &stderr
	if err := cmd.Run(); err != nil {
		wipe(pw)
		msg := strings.ToLower(stderr.String())
		if strings.Contains(msg, "sudoers") || strings.Contains(msg, "not allowed") {
			return errors.New("sudo refused: " + strings.TrimSpace(stderr.String()))
		}
		return ErrWrongPassword
	}
	s.password = pw
	return nil
}

func (s *SudoSession) CommandContext(ctx context.Context, name string, args ...string) (*exec.Cmd, error) {
	s.mu.Lock()
	defer s.mu.Unlock()
	if err := s.detect(); err != nil {
		return nil, err
	}

	switch s.mode {
	case sudoNotNeeded:
		return exec.CommandContext(ctx, name, args...), nil
	case sudoNoPassword:
		return exec.CommandContext(ctx, "sudo", append([]string{"-n", "--", name}, args...)...), nil
	default:
		if s.password == nil {
			return nil, errors.New("administrator password was not provided")
		}
		cmd := exec.CommandContext(ctx, "sudo", append([]string{"-k", "-S", "-p", "", "--", name}, args...)...)
		cmd.Stdin = bytes.NewReader(append([]byte(nil), s.password...))
		return cmd, nil
	}
}

func (s *SudoSession) Clear() {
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
