package screen

import (
	"fmt"
	"log/slog"
	"time"

	gaba "github.com/BrandonKowalski/gabagool/v2/pkg/gabagool"
	"github.com/veandco/go-sdl2/sdl"
	"github.com/veandco/go-sdl2/ttf"
)

const (
	maxVisible      = 18
	inactivityLimit = 20 * time.Second
)

// InputEvent records a single press or release.
type InputEvent struct {
	Timestamp time.Time
	Action    string // "PRESS" or "RELEASE"
	Source    string // "KEY", "BUTTON", "AXIS+", "AXIS-", "HAT"
	Label     string
}

func (e InputEvent) String() string {
	return fmt.Sprintf("%s  %-7s %-8s %s",
		e.Timestamp.Format("15:04:05.000"),
		e.Action,
		e.Source,
		e.Label,
	)
}

// InputLogger is the main screen: it listens to all SDL input events,
// shows them live on screen, and writes them to the gabagool log file.
type InputLogger struct {
	events     []InputEvent
	font       *ttf.Font
	logger     *slog.Logger
	lastInput  time.Time
}

func NewInputLogger() (*InputLogger, error) {
	font, err := openSystemFont(18)
	if err != nil {
		return nil, fmt.Errorf("load font: %w", err)
	}
	return &InputLogger{
		font:      font,
		logger:    gaba.GetLogger(),
		lastInput: time.Now(),
	}, nil
}

func (s *InputLogger) Run() error {
	defer s.font.Close()

	running := true
	for running {
		if time.Since(s.lastInput) >= inactivityLimit {
			s.logger.Info("inactivity timeout reached, exiting")
			break
		}

		event := sdl.WaitEventTimeout(16)
		for ; event != nil; event = sdl.PollEvent() {
			switch e := event.(type) {
			case *sdl.QuitEvent:
				running = false

			case *sdl.KeyboardEvent:
				if e.Keysym.Sym == sdl.K_ESCAPE && e.State == sdl.PRESSED {
					running = false
					continue
				}
				s.record(actionOf(e.State), "KEY", sdl.GetKeyName(e.Keysym.Sym))

			case *sdl.JoyButtonEvent:
				s.record(actionOf(e.State), "BUTTON", fmt.Sprintf("joy%d btn%d", e.Which, e.Button))

			case *sdl.ControllerButtonEvent:
				s.record(actionOf(e.State), "BUTTON", fmt.Sprintf("ctrl%d btn%d", e.Which, e.Button))

			case *sdl.JoyAxisEvent:
				if abs(int(e.Value)) > 16000 {
					src := "AXIS+"
					if e.Value < 0 {
						src = "AXIS-"
					}
					s.record("PRESS", src, fmt.Sprintf("joy%d axis%d", e.Which, e.Axis))
				} else {
					s.record("RELEASE", "AXIS", fmt.Sprintf("joy%d axis%d", e.Which, e.Axis))
				}

			case *sdl.JoyHatEvent:
				if e.Value == sdl.HAT_CENTERED {
					s.record("RELEASE", "HAT", fmt.Sprintf("joy%d hat%d", e.Which, e.Hat))
				} else {
					s.record("PRESS", "HAT", fmt.Sprintf("joy%d hat%d %s", e.Which, e.Hat, hatName(e.Value)))
				}
			}
		}

		s.render()
	}

	return nil
}

func (s *InputLogger) record(action, source, label string) {
	s.lastInput = time.Now()
	ie := InputEvent{
		Timestamp: s.lastInput,
		Action:    action,
		Source:    source,
		Label:     label,
	}
	s.events = append(s.events, ie)
	s.logger.Info("input", "action", ie.Action, "source", ie.Source, "label", ie.Label)
}

func actionOf(state uint8) string {
	if state == sdl.PRESSED {
		return "PRESS"
	}
	return "RELEASE"
}

func abs(v int) int {
	if v < 0 {
		return -v
	}
	return v
}

func hatName(v uint8) string {
	switch v {
	case sdl.HAT_UP:
		return "UP"
	case sdl.HAT_DOWN:
		return "DOWN"
	case sdl.HAT_LEFT:
		return "LEFT"
	case sdl.HAT_RIGHT:
		return "RIGHT"
	default:
		return fmt.Sprintf("0x%02x", v)
	}
}
