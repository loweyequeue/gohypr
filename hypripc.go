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

func (h *HyprIPC) CursorPos() (int, int, error) {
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
