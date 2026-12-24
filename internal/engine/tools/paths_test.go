package tools

import (
	"path/filepath"
	"testing"
)

func TestExpandHome(t *testing.T) {
	home := t.TempDir()
	t.Setenv("HOME", home)

	tests := []struct {
		name string
		path string
		want string
	}{
		{
			name: "home directory",
			path: "~",
			want: home,
		},
		{
			name: "path inside home",
			path: "~/Documents",
			want: filepath.Join(home, "Documents"),
		},
		{
			name: "nested home path",
			path: "~/.config/mozkit",
			want: filepath.Join(home, ".config", "mozkit"),
		},
		{
			name: "absolute path",
			path: "/etc/config",
			want: "/etc/config",
		},
		{
			name: "relative path",
			path: "./config.txt",
			want: "./config.txt",
		},
		{
			name: "ordinary filename",
			path: "config.txt",
			want: "config.txt",
		},
		{
			name: "another user's home",
			path: "~otheruser/file",
			want: "~otheruser/file",
		},
		{
			name: "empty path",
			path: "",
			want: "",
		},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			got, err := ExpandHome(tt.path)

			if err != nil {
				t.Fatalf("unexpected error: %v", err)
			}

			if got != tt.want {
				t.Errorf("ExpandHome(%q) = %q, want %q", tt.path, got, tt.want)
			}
		})
	}
}
