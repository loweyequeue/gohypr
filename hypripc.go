package gohypr

import (
	"bufio"
	"fmt"
	"io"
	"net"
	"path/filepath"
	"strings"
)

type HyprIPC struct {
	conn   net.Conn
	reader *bufio.Reader
}

func hyprIPCSocketPath() (string, error) {
	baseDir, err := hyprSocketBasePath()
	if err != nil {
		return "", err
	}
	return filepath.Join(baseDir, ".socket.sock"), nil
}

func NewHyprIPC() (*HyprIPC, error) {
	socketPath, err := hyprIPCSocketPath()
	if err != nil {
		return nil, err
	}
	conn, err := net.Dial("unix", socketPath)
	if err != nil {
		return nil, err
	}
	reader := bufio.NewReader(conn)
	if reader == nil {
		return nil, fmt.Errorf("Failed to create reader on IPC socket")
	}
	return &HyprIPC{
		conn:   conn,
		reader: reader,
	}, nil
}

func (h *HyprIPC) RawCall(command string, args ...string) ([]byte, error) {
	// Do a custom call returning the response bytes or an os/socket error
	// NOTE: the response bytes may also contain an error from the hyprctl socket

	joinedArgs := strings.Join(args, " ")
	var ipcBody string
	if joinedArgs != "" {
		ipcBody = fmt.Sprintf("%s %s", command, joinedArgs)
	} else {
		ipcBody = command
	}
	_, err := h.conn.Write([]byte(ipcBody))
	if err != nil {
		return []byte{}, err
	}
	bline, err := io.ReadAll(h.reader)
	if err != nil {
		return []byte{}, err
	}
	return bline, nil
}

func (h *HyprIPC) RawCallOk(command string, args ...string) error {
	// Same as RawCall but checks for an 'ok' response, if not returns the IPC error
	responseBytes, err := h.RawCall(command, args...)
	if err != nil {
		return err
	}
	responseString := strings.TrimSpace(string(responseBytes))
	if responseString != "ok" {
		return fmt.Errorf("%s", responseString)
	}
	return nil
}

func (h *HyprIPC) CursorPos() (int, int, error) {
	// Get the current cursor position

	responseBytes, err := h.RawCall("cursorpos")
	if err != nil {
		return 0, 0, err
	}
	line := string(responseBytes)
	var x, y int
	_, err = fmt.Sscanf(line, "%d, %d", &x, &y)
	if err != nil {
		return 0, 0, err
	}

	return x, y, nil
}

func (h *HyprIPC) Dispatch(args ...string) error {
	// Issue a dispatch to call a keybind dispatcher with an argument.
	// An argument has to be present, for dispatchers without parameters it can be anything.

	if len(args) == 0 {
		return fmt.Errorf("Cannot Dispatch without args")
	}
	err := h.RawCallOk("dispatch", args...)
	if err != nil {
		return err
	}
	return nil
}

func (h *HyprIPC) Keyword(args ...string) error {
	// issue a keyword to call a config keyword dynamically.

	if len(args) == 0 {
		return fmt.Errorf("IPC.Keyword requires atleast 1 argument") // TODO: requires 2 args according to docs maybe?
	}
	err := h.RawCallOk("keyword", args...)
	if err != nil {
		return err
	}
	return nil
}

func (h *HyprIPC) KillMode() error {
	// Get into a kill mode, where you can kill an app by clicking on it. You can exit it with ESCAPE.

	err := h.RawCallOk("kill")
	if err != nil {
		return err
	}
	return nil
}

func (h *HyprIPC) ReloadConfig() error {
	// Force reload hyprland config

	err := h.RawCallOk("reload")
	if err != nil {
		return err
	}
	return nil
}
