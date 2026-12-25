package main

import (
	"encoding/json"
	"errors"
	"log"
	"net/http"
	"sync"

	"captcha-gate-gaming/internal/infrai"
	"captcha-gate-gaming/internal/signup"
)

type memoryQueue struct {
	mu      sync.Mutex
	players []signup.Player
}

func (q *memoryQueue) Enqueue(player signup.Player) error {
	q.mu.Lock()
	defer q.mu.Unlock()
	q.players = append(q.players, player)
	return nil
}

type request struct {
	Email        string `json:"email"`
	Name         string `json:"name"`
	CaptchaToken string `json:"captcha_token"`
}

func main() {
	client, err := infrai.NewCaptchaClient()
	if err != nil {
		log.Fatal(err)
	}
	service := signup.Service{Captcha: client, Queue: &memoryQueue{}}
	http.HandleFunc("/signup", func(w http.ResponseWriter, r *http.Request) {
		if r.Method != http.MethodPost {
			http.Error(w, "method not allowed", http.StatusMethodNotAllowed)
			return
		}
		var input request
		if err := json.NewDecoder(r.Body).Decode(&input); err != nil {
			http.Error(w, "invalid request", http.StatusBadRequest)
			return
		}
		err := service.Register(signup.Player{Email: input.Email, Name: input.Name}, input.CaptchaToken, r.RemoteAddr)
		if errors.Is(err, signup.ErrCaptchaRejected) {
			http.Error(w, "captcha rejected", http.StatusUnprocessableEntity)
			return
		}
		if err != nil {
			http.Error(w, "signup unavailable", http.StatusServiceUnavailable)
			return
		}
		w.WriteHeader(http.StatusAccepted)
		_, _ = w.Write([]byte("player queued"))
	})
	log.Println("signup gateway listening on :8080")
	log.Fatal(http.ListenAndServe(":8080", nil))
}
