package server_test

import (
	"slices"
	"testing"

	"github.com/tristanlawrenceguy/sameway/internal/server"
)

// A page works out a list's colour once for each type on it, not once for
// each block: four blocks here, three of them lists of tasks and one of
// notes, are two types, so two colours are worked out, and each block
// wears the colour its type wears everywhere else. Working it out reads
// the log for who made each empty list, so a Home of 118 blocks that asked
// for every block took 2.3 seconds to open and takes 0.8 asking once.
func TestCanvasWorksOutAListColourOncePerType(t *testing.T) {
	t.Parallel()
	_, h := newApp(t)
	dots, elsewhere, worked := h.(*server.Server).BlockDots("task", "note", "task", "task")
	if !slices.Equal(dots, elsewhere) {
		t.Errorf("blocks wear %v, their types wear %v elsewhere", dots, elsewhere)
	}
	if dots[0] == 0 || dots[0] == dots[1] {
		t.Errorf("tasks and notes should each have a colour of their own, got %v", dots)
	}
	if worked != 2 {
		t.Errorf("4 blocks of 2 types worked out %d colours, want 2", worked)
	}
}
