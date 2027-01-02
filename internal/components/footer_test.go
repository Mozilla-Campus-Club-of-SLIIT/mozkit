package components

import (
	"reflect"
	"testing"
)

func TestFooterBindings(t *testing.T) {
	tests := []struct {
		name   string
		screen Screen
		want   [][2]string
	}{
		{
			name:   "scripts",
			screen: ScreenScripts,
			want: [][2]string{
				{"↑/k", "up"},
				{"↓/j", "down"},
				{"enter", "preview"},
				{"+", "custom script"},
				{"ctrl+c", "exit"},
			},
		},
		{
			name:   "finder",
			screen: ScreenFinder,
			want: [][2]string{
				{"↑/k", "up"},
				{"↓/j", "down"},
				{"enter", "preview"},
				{"esc", "back"},
				{"ctrl+c", "exit"},
			},
		},
		{
			name:   "preview",
			screen: ScreenPreview,
			want: [][2]string{
				{"↑/k", "up"},
				{"↓/j", "down"},
				{"enter", "execute"},
				{"ctrl+o", "overview"},
				{"esc", "back"},
				{"ctrl+c", "exit"},
			},
		},
		{
			name:   "executing",
			screen: ScreenExecuting,
			want: [][2]string{
				{"↑/k", "up"},
				{"↓/j", "down"},
				{"esc", "stop after current"},
				{"ctrl+c", "force quit"},
			},
		},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			if got := footerBindings(tt.screen); !reflect.DeepEqual(got, tt.want) {
				t.Fatalf("footerBindings(%v) = %#v, want %#v", tt.screen, got, tt.want)
			}
		})
	}
}
