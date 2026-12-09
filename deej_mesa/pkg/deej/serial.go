package deej

import (
	"bufio"
	"errors"
	"fmt"
	"io"
	"regexp"
	"strconv"
	"strings"
	"sync"
	"time"

	"github.com/jacobsa/go-serial/serial"
	"go.uber.org/zap"

	"github.com/omriharel/deej/pkg/deej/util"
)

// SerialIO provides a deej-aware abstraction layer to managing serial I/O
type SerialIO struct {
	comPort  string
	baudRate uint

	deej   *Deej
	logger *zap.SugaredLogger

	stopChannel chan bool
	connected   bool
	connOptions serial.OpenOptions
	conn        io.ReadWriteCloser

	lastKnownNumSliders        int
	currentSliderPercentValues []float32

	sliderMoveConsumers []chan SliderMoveEvent

	// MESA DE SOM: musica, hora, nivel do som e saida sao escritos por goroutines diferentes
	writeMu sync.Mutex
	// MESA DE SOM: quando o sendSongs deu a ultima volta (UnixNano, lido pelo watchdog)
	lastBeat int64
}

// SliderMoveEvent represents a single slider move captured by deej
type SliderMoveEvent struct {
	SliderID     int
	PercentValue float32
}

var expectedLinePattern = regexp.MustCompile(`^\d{1,4}(\|\d{1,4})*\r\n$`)

// NewSerialIO creates a SerialIO instance that uses the provided deej
// instance's connection info to establish communications with the arduino chip
func NewSerialIO(deej *Deej, logger *zap.SugaredLogger) (*SerialIO, error) {
	logger = logger.Named("serial")

	sio := &SerialIO{
		deej:                deej,
		logger:              logger,
		stopChannel:         make(chan bool),
		connected:           false,
		conn:                nil,
		sliderMoveConsumers: []chan SliderMoveEvent{},
	}

	logger.Debug("Created serial i/o instance")

	// respond to config changes
	sio.setupOnConfigReload()

	go sio.watchdog()

	return sio, nil
}

// Start attempts to connect to our arduino chip
func (sio *SerialIO) Start() error {

	// don't allow multiple concurrent connections
	if sio.connected {
		sio.logger.Warn("Already connected, can't start another without closing first")
		return errors.New("serial: connection already active")
	}

	// set minimum read size according to platform (0 for windows, 1 for linux)
	// this prevents a rare bug on windows where serial reads get congested,
	// resulting in significant lag
	minimumReadSize := 0
	if util.Linux() {
		minimumReadSize = 1
	}

	sio.connOptions = serial.OpenOptions{
		PortName:        sio.deej.config.ConnectionInfo.COMPort,
		BaudRate:        uint(sio.deej.config.ConnectionInfo.BaudRate),
		DataBits:        8,
		StopBits:        1,
		MinimumReadSize: uint(minimumReadSize),
	}

	sio.logger.Debugw("Attempting serial connection",
		"comPort", sio.connOptions.PortName,
		"baudRate", sio.connOptions.BaudRate,
		"minReadSize", minimumReadSize)

	var err error
	sio.conn, err = serial.Open(sio.connOptions)
	if err != nil {

		// might need a user notification here, TBD
		// MESA DE SOM: Debug, porque o KeepTrying tenta a cada 2 s e encheria o log com a mesa desligada
		sio.logger.Debugw("Failed to open serial connection", "error", err)
		return fmt.Errorf("open serial connection: %w", err)
	}

	namedLogger := sio.logger.Named(strings.ToLower(sio.connOptions.PortName))

	namedLogger.Infow("Connected", "conn", sio.conn)
	sio.connected = true

	// MESA DE SOM: volta a mandar todos os volumes depois de (re)conectar
	sio.lastKnownNumSliders = 0

	done := make(chan struct{})
	sio.beat()
	go sio.sendSongs(namedLogger, sio.conn, done)
	go sio.sendMeter(namedLogger, sio.conn, done)

	// read lines or await a stop
	go func() {
		connReader := bufio.NewReader(sio.conn)
		lineChannel := sio.readLine(namedLogger, connReader)

		for {
			select {
			case <-sio.stopChannel:
				close(done)
				sio.close(namedLogger)
				return
			case line, ok := <-lineChannel:
				if !ok {
					// MESA DE SOM: USB caiu ou a mesa foi desligada: fecha e fica tentando de novo
					namedLogger.Warn("Serial connection lost, will keep retrying")
					close(done)
					sio.close(namedLogger)
					go sio.KeepTrying()
					return
				}
				sio.handleLine(namedLogger, line)
			}
		}
	}()

	return nil
}

// KeepTrying tenta conectar a cada 2 s ate conseguir (MESA DE SOM: o deej original desistia
// se a porta estivesse ocupada ou nao existisse, e nunca reconectava se a USB caisse)
func (sio *SerialIO) KeepTrying() {
	for {
		// outro caminho (config recarregada) ja conectou: para de tentar
		if sio.connected {
			return
		}
		if err := sio.Start(); err == nil {
			return
		}
		time.Sleep(2 * time.Second)
	}
}

// sendSongs manda "T:ARTISTA - MUSICA" pra mesa quando a musica muda (vazio = nada tocando),
// e "H:HHMM" (a hora) a cada 1 s.
// Reenvia a cada 5 s porque o Arduino reinicia ao abrir a porta e pode perder a primeira.
func (sio *SerialIO) sendSongs(logger *zap.SugaredLogger, conn io.ReadWriteCloser, done chan struct{}) {
	ticker := time.NewTicker(time.Second)
	defer ticker.Stop()

	last := ""
	ticks := 0
	for {
		select {
		case <-done:
			return
		case <-ticker.C:
		}

		// hora pro display de 7 segmentos (a mesa so mostra quando o botao do relogio esta ligado)
		if err := sio.send(conn, "H:"+time.Now().Format("1504")+"\n"); err != nil {
			logger.Debugw("Failed to send time", "error", err)
		}

		song := currentSong()
		sio.beat()
		ticks++
		if song == last && ticks%5 != 0 {
			continue
		}
		if err := sio.send(conn, "T:"+song+"\n"); err != nil {
			logger.Debugw("Failed to send song", "error", err)
			continue
		}
		if song != last {
			logger.Infow("Song", "song", song)
		}
		last = song
	}
}

// send escreve uma linha inteira de cada vez (sem misturar com outra goroutine)
func (sio *SerialIO) send(conn io.ReadWriteCloser, line string) error {
	sio.writeMu.Lock()
	defer sio.writeMu.Unlock()
	_, err := conn.Write([]byte(line))
	return err
}

// Stop signals us to shut down our serial connection, if one is active
func (sio *SerialIO) Stop() {
	if sio.connected {
		sio.logger.Debug("Shutting down serial connection")
		sio.stopChannel <- true
	} else {
		sio.logger.Debug("Not currently connected, nothing to stop")
	}
}

// SubscribeToSliderMoveEvents returns an unbuffered channel that receives
// a sliderMoveEvent struct every time a slider moves
func (sio *SerialIO) SubscribeToSliderMoveEvents() chan SliderMoveEvent {
	ch := make(chan SliderMoveEvent)
	sio.sliderMoveConsumers = append(sio.sliderMoveConsumers, ch)

	return ch
}

func (sio *SerialIO) setupOnConfigReload() {
	configReloadedChannel := sio.deej.config.SubscribeToChanges()

	const stopDelay = 50 * time.Millisecond

	go func() {
		for {
			select {
			case <-configReloadedChannel:

				// make any config reload unset our slider number to ensure process volumes are being re-set
				// (the next read line will emit SliderMoveEvent instances for all sliders)\
				// this needs to happen after a small delay, because the session map will also re-acquire sessions
				// whenever the config file is reloaded, and we don't want it to receive these move events while the map
				// is still cleared. this is kind of ugly, but shouldn't cause any issues
				go func() {
					<-time.After(stopDelay)
					sio.lastKnownNumSliders = 0
				}()

				// if connection params have changed, attempt to stop and start the connection
				if sio.deej.config.ConnectionInfo.COMPort != sio.connOptions.PortName ||
					uint(sio.deej.config.ConnectionInfo.BaudRate) != sio.connOptions.BaudRate {

					sio.logger.Info("Detected change in connection parameters, attempting to renew connection")
					sio.Stop()

					// let the connection close
					<-time.After(stopDelay)

					if err := sio.Start(); err != nil {
						sio.logger.Warnw("Failed to renew connection after parameter change", "error", err)
					} else {
						sio.logger.Debug("Renewed connection successfully")
					}
				}
			}
		}
	}()
}

func (sio *SerialIO) close(logger *zap.SugaredLogger) {
	if err := sio.conn.Close(); err != nil {
		logger.Warnw("Failed to close serial connection", "error", err)
	} else {
		logger.Debug("Serial connection closed")
	}

	sio.conn = nil
	sio.connected = false
}

func (sio *SerialIO) readLine(logger *zap.SugaredLogger, reader *bufio.Reader) chan string {
	ch := make(chan string)

	go func() {
		for {
			line, err := reader.ReadString('\n')
			if err != nil {

				if sio.deej.Verbose() {
					logger.Warnw("Failed to read line from serial", "error", err, "line", line)
				}

				// MESA DE SOM: avisa o loop que a conexao caiu
				close(ch)
				return
			}

			if sio.deej.Verbose() {
				logger.Debugw("Read new line", "line", line)
			}

			// deliver the line to the channel
			ch <- line
		}
	}()

	return ch
}

func (sio *SerialIO) handleLine(logger *zap.SugaredLogger, line string) {

	// MESA DE SOM: "K:PLAY" etc. = botao de midia da mesa
	if strings.HasPrefix(line, "K:") {
		key := strings.TrimSpace(strings.TrimPrefix(line, "K:"))
		// modo de troca da mesa: "OUT?" = qual saida esta ligada, "OUT" = passa pra proxima
		if key == "OUT" || key == "OUT?" {
			change := toggleOutput
			if key == "OUT?" {
				change = currentOutput
			}
			name, err := change()
			if err != nil {
				logger.Warnw("Failed to toggle output", "error", err)
				name = "ERRO"
			}
			logger.Infow("Output", "name", name)
			if conn := sio.conn; conn != nil {
				sio.send(conn, "O:"+name+"\n")
			}
			return
		}
		if pressMediaKey(key) {
			logger.Infow("Media key", "key", key)
		}
		return
	}

	// this function receives an unsanitized line which is guaranteed to end with LF,
	// but most lines will end with CRLF. it may also have garbage instead of
	// deej-formatted values, so we must check for that! just ignore bad ones
	if !expectedLinePattern.MatchString(line) {
		return
	}

	// trim the suffix
	line = strings.TrimSuffix(line, "\r\n")

	// split on pipe (|), this gives a slice of numerical strings between "0" and "1023"
	splitLine := strings.Split(line, "|")
	numSliders := len(splitLine)

	// update our slider count, if needed - this will send slider move events for all
	if numSliders != sio.lastKnownNumSliders {
		logger.Infow("Detected sliders", "amount", numSliders)
		sio.lastKnownNumSliders = numSliders
		sio.currentSliderPercentValues = make([]float32, numSliders)

		// reset everything to be an impossible value to force the slider move event later
		for idx := range sio.currentSliderPercentValues {
			sio.currentSliderPercentValues[idx] = -1.0
		}
	}

	// for each slider:
	moveEvents := []SliderMoveEvent{}
	for sliderIdx, stringValue := range splitLine {

		// convert string values to integers ("1023" -> 1023)
		number, _ := strconv.Atoi(stringValue)

		// turns out the first line could come out dirty sometimes (i.e. "4558|925|41|643|220")
		// so let's check the first number for correctness just in case
		if sliderIdx == 0 && number > 1023 {
			sio.logger.Debugw("Got malformed line from serial, ignoring", "line", line)
			return
		}

		// map the value from raw to a "dirty" float between 0 and 1 (e.g. 0.15451...)
		dirtyFloat := float32(number) / 1023.0

		// normalize it to an actual volume scalar between 0.0 and 1.0 with 2 points of precision
		normalizedScalar := util.NormalizeScalar(dirtyFloat)

		// if sliders are inverted, take the complement of 1.0
		if sio.deej.config.InvertSliders {
			normalizedScalar = 1 - normalizedScalar
		}

		// check if it changes the desired state (could just be a jumpy raw slider value)
		if util.SignificantlyDifferent(sio.currentSliderPercentValues[sliderIdx], normalizedScalar, sio.deej.config.NoiseReductionLevel) {

			// if it does, update the saved value and create a move event
			sio.currentSliderPercentValues[sliderIdx] = normalizedScalar

			moveEvents = append(moveEvents, SliderMoveEvent{
				SliderID:     sliderIdx,
				PercentValue: normalizedScalar,
			})

			if sio.deej.Verbose() {
				logger.Debugw("Slider moved", "event", moveEvents[len(moveEvents)-1])
			}
		}
	}

	// deliver move events if there are any, towards all potential consumers
	if len(moveEvents) > 0 {
		for _, consumer := range sio.sliderMoveConsumers {
			for _, moveEvent := range moveEvents {
				consumer <- moveEvent
			}
		}
	}
}
