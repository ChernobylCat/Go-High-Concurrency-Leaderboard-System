package main

import (
	"fmt"
	"sync"
)

type Player struct {
	ID    int
	Name  string
	Score int
}

type Leaderboard struct {
	mu      sync.RWMutex
	players map[int]*Player
}

func NewLeaderboard() *Leaderboard {
	return &Leaderboard{
		players: make(map[int]*Player),
	}
}

func (l *Leaderboard) RegisterPlayer(p *Player) {
	l.mu.Lock()
	defer l.mu.Unlock()
	l.players[p.ID] = p
}

func (l *Leaderboard) AddScore(playerID int, points int) {
	l.mu.Lock()
	defer l.mu.Unlock()

	if p, exists := l.players[playerID]; exists {
		p.Score += points
	}
}

func (l *Leaderboard) GetPlayer(playerID int) (*Player, bool) {
	l.mu.Lock()
	defer l.mu.Unlock()

	p, exists := l.players[playerID]
	return p, exists
}

func main() {
	leaderboard := NewLeaderboard()
	wg := sync.WaitGroup{}

	// Create one player object
	p1 := &Player{
		ID:    1,
		Name:  "ShadowTaker",
		Score: 0,
	}
	leaderboard.RegisterPlayer(p1)

	// Execute 1000 goroutines to add scores simultaneously
	totalUpdates := 1000
	wg.Add(totalUpdates)

	fmt.Printf("Starting %d score updates in parallel...\n", totalUpdates)

	for i := 0; i < totalUpdates; i++ {
		go func() {
			defer wg.Done()
			leaderboard.AddScore(1, 10)
		}()
	}
	wg.Wait()

	// Check final result
	fmt.Println("Final Result")
	fmt.Printf("Player: %s\n", p1.Name)
	fmt.Printf("Final Score: %d\n", p1.Score)

	if p1.Score == 10000 {
		fmt.Println("Status: Accurate! Pointer is safe with Mutex.")
	} else {
		fmt.Println("Status: Data Corrupted! Race Condition occurred.")
	}

}
