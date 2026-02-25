package gohypr_test

import (
	"testing"

	"github.com/loweyequeue/gohypr"
)

func TestCursorPos(t *testing.T) {
	// will fail if you cursor is in the top left corner but who cares at this stage
	ipc, err := gohypr.NewHyprIPC()
	if err != nil {
		t.Fatalf("Failed to connect to HyprIPC socket: %+v", err)
	}
	x, y, err := ipc.CursorPos()
	if err != nil {
		t.Fatalf("Could not get cursor pos: %+v", err)
	}
	if x == 0 && y == 0 {
		t.Fatalf("Failed to get CursPos x,y. both values are 0")
	}
}

func TestDispatch(t *testing.T) {
	ipc, _ := gohypr.NewHyprIPC()
	err := ipc.Dispatch("exec", "echo", "test")
	if err != nil {
		t.Fatalf("Failed to call Dispatch: %+v", err)
	}
}
