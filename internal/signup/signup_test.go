package signup

import (
	"errors"
	"testing"
)

type verifierStub struct{ err error }

func (v verifierStub) Verify(string, string) error { return v.err }

type queueStub struct {
	players []Player
}

func (q *queueStub) Enqueue(player Player) error {
	q.players = append(q.players, player)
	return nil
}

func TestRegisterDecidesQueueAdmission(t *testing.T) {
	tests := []struct {
		name       string
		captchaErr error
		wantErr    error
		wantQueued int
	}{
		{name: "accepted token", wantQueued: 1},
		{name: "rejected token", captchaErr: errors.New("score below threshold"), wantErr: ErrCaptchaRejected},
	}
	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			queue := &queueStub{}
			service := Service{Captcha: verifierStub{err: tt.captchaErr}, Queue: queue}
			err := service.Register(Player{Email: "pilot@example.com", Name: "Pilot"}, "captcha-token", "203.0.113.8")
			if !errors.Is(err, tt.wantErr) {
				t.Fatalf("error = %v, want %v", err, tt.wantErr)
			}
			if len(queue.players) != tt.wantQueued {
				t.Fatalf("queued = %d, want %d", len(queue.players), tt.wantQueued)
			}
		})
	}
}
