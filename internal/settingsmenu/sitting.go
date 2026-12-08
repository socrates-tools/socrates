package settingsmenu

import (
	tea "charm.land/bubbletea/v2"
)

type Sitting struct {
	standing *menu
	left     bool
}

func Sit(definition Definition, width int) (*Sitting, error) {
	standing, err := opened(definition)
	if err != nil {
		return nil, err
	}
	sitting := &Sitting{standing: standing}
	sitting.deliver(tea.WindowSizeMsg{Width: width})
	return sitting, nil
}

func (s *Sitting) Press(key tea.Key) {
	s.deliver(tea.KeyPressMsg(key))
}

func (s *Sitting) Type(text string) {
	for _, typed := range text {
		s.Press(tea.Key{Code: typed, Text: string(typed)})
	}
}

func (s *Sitting) Drawn() string {
	return s.standing.View().Content
}

func (s *Sitting) Left() bool {
	return s.left
}

func (s *Sitting) Failure() error {
	return s.standing.failed
}

func (s *Sitting) deliver(message tea.Msg) {
	_, command := s.standing.Update(message)
	if command == nil {
		return
	}
	if _, quits := command().(tea.QuitMsg); quits {
		s.left = true
	}
}
