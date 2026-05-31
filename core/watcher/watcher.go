package watcher

import (
	"context"
	"errors"
	"fmt"
	"io"
	"os"
	"sync"
	"time"

	"github.com/chicasso/livepreview/core/diff"
	"github.com/chicasso/livepreview/utils"
	"golang.org/x/sys/unix"
)

type ConfigFunc func(*Watcher)

type Watcher struct {
	ctx       context.Context
	C         chan struct{}
	mu        *sync.RWMutex
	file      *os.File
	fileName  string
	prevState []byte
	currState []byte
	delay     time.Duration
	kEvent    *unix.Kevent_t
	changes   []unix.Kevent_t
	events    []unix.Kevent_t
}

func New(file *os.File, cfgFuncs ...ConfigFunc) (*Watcher, error) {
	if file == nil {
		return nil, errors.New("file: file cannot be nil")
	}

	kEvent := &unix.Kevent_t{}
	unix.SetKevent(
		kEvent,
		int(file.Fd()),
		unix.EVFILT_VNODE,
		unix.EV_ADD|unix.EV_ENABLE|unix.EV_CLEAR,
	)
	kEvent.Fflags = unix.NOTE_WRITE |
		unix.NOTE_DELETE |
		unix.NOTE_RENAME |
		unix.NOTE_ATTRIB |
		unix.NOTE_EXTEND |
		unix.NOTE_REVOKE

	w := &Watcher{
		ctx:       context.Background(),
		mu:        &sync.RWMutex{},
		C:         make(chan struct{}),
		file:      file,
		fileName:  file.Name(),
		prevState: []byte{},
		currState: []byte{},
		delay:     time.Second,
		changes:   []unix.Kevent_t{*kEvent},
		events:    make([]unix.Kevent_t, 10),
	}

	for _, cfgFunc := range cfgFuncs {
		cfgFunc(w)
	}

	return w, nil
}

func (w *Watcher) Spy() error {
	kq, err := unix.Kqueue()
	if err != nil {
		return fmt.Errorf("kqueue: %w", err)
	}

	defer unix.Close(kq)

	err = w.readFileAndSetState(true)
	if err != nil {
		return fmt.Errorf("set_state: %w", err)
	}

	for {
		n, err := unix.Kevent(kq, w.changes, w.events, nil) /* blocks */
		if err != nil {
			if errors.Is(err, unix.EINTR) {
				continue
			}
			return fmt.Errorf("kevent: %w", err)
		}

		for i := range n {
			e := w.events[i]

			switch {
			case e.Fflags&unix.NOTE_WRITE != 0:
				{
					err = w.readFileAndSetState(false)
					if err != nil {
						return fmt.Errorf("set_state: %w", err)
					}
					w.C <- struct{}{}
				}
			case e.Fflags&unix.NOTE_DELETE != 0:
				return errors.New("file: file deleted")
			case e.Fflags&unix.NOTE_RENAME != 0:
				// TODO: bug, further events stops working if file is renamed
				return errors.New("file: file was renamed")
			case e.Fflags&unix.NOTE_ATTRIB != 0:
			case e.Fflags&unix.NOTE_EXTEND != 0:
			case e.Fflags&unix.NOTE_REVOKE != 0:
				return errors.New("file: permission revoked")
			default:
			}
		}

		w.changes = nil
	}
}

func (w *Watcher) GetPrevState() []byte {
	w.mu.RLock()
	defer w.mu.RUnlock()
	return w.prevState
}

func (w *Watcher) GetCurrState() []byte {
	w.mu.RLock()
	defer w.mu.RUnlock()
	return w.currState
}

func (w *Watcher) GetDiff() diff.DiffItems {
	w.mu.RLock()
	defer w.mu.RUnlock()
	return diff.CreateDiff(w.currState, w.prevState)
}

func (w *Watcher) GetColoredDiff() (res string) {
	w.mu.RLock()
	defer w.mu.RUnlock()

	d := w.GetDiff()
	for _, line := range d {
		glyphColor := utils.White
		color := utils.White
		symbol := " "

		switch line.Operation {
		case diff.Deletion:
			glyphColor = utils.BgRed
			color = utils.Red
			symbol = "-"
		case diff.Addition:
			glyphColor = utils.BgGreen
			color = utils.Green
			symbol = "+"
		case diff.Modification:
			glyphColor = utils.BgBlue
			color = utils.Blue
		default:
			glyphColor = utils.White
			color = utils.White
		}

		res += fmt.Sprintf("%s%10d |%s%s %s %s%s\n", glyphColor, line.LineNo, utils.Reset, color, symbol, line.NewLine, utils.Reset)
	}
	return
}

/* -----------------------------------------------------------------------*/
/* ------------------------------- Helpers -------------------------------*/
/* -----------------------------------------------------------------------*/

func (w *Watcher) readFileAndSetState(initial bool) error {
	_, err := w.file.Seek(0, io.SeekStart)
	if err != nil {
		return fmt.Errorf("seek: %w", err)
	}

	state, err := io.ReadAll(w.file)
	if err != nil {
		return fmt.Errorf("read_all: %w", err)
	}

	if initial {
		w.setCurrState(state)
		w.setPrevState(state)
		return nil
	}

	w.setState(state)
	return nil
}

func (w *Watcher) setState(state []byte) {
	w.mu.Lock()
	defer w.mu.Unlock()
	w.prevState = w.currState
	w.currState = make([]byte, len(state))
	copy(w.currState, state)
}

func (w *Watcher) setPrevState(state []byte) {
	w.mu.Lock()
	defer w.mu.Unlock()
	w.prevState = make([]byte, len(state))
	copy(w.prevState, state)
}

func (w *Watcher) setCurrState(state []byte) {
	w.mu.Lock()
	defer w.mu.Unlock()
	w.currState = make([]byte, len(state))
	copy(w.currState, state)
}
