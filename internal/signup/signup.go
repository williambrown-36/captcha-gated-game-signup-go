package signup

import "errors"

var ErrCaptchaRejected = errors.New("captcha rejected")

type CaptchaVerifier interface {
	Verify(token, ip string) error
}

type Queue interface {
	Enqueue(player Player) error
}

type Player struct {
	Email string `json:"email"`
	Name  string `json:"name"`
}

type Service struct {
	Captcha CaptchaVerifier
	Queue   Queue
}

func (s Service) Register(player Player, token, ip string) error {
	if player.Email == "" || token == "" {
		return ErrCaptchaRejected
	}
	if err := s.Captcha.Verify(token, ip); err != nil {
		return ErrCaptchaRejected
	}
	return s.Queue.Enqueue(player)
}
