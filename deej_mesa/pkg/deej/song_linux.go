package deej

import (
	"io"

	"go.uber.org/zap"
)

func currentSong() string { return "" }

func pressMediaKey(name string) bool { return false }

func (sio *SerialIO) sendMeter(logger *zap.SugaredLogger, conn io.ReadWriteCloser, done chan struct{}) {}

func toggleOutput() (string, error) { return "", nil }

func currentOutput() (string, error) { return "", nil }
