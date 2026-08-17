// internal/model/game/game.go
package game

import (
	"fmt"
	"sync"
	"time"
)

type Game struct {
	id           int
	size         int
	moves        []Move
	isFinished   bool
	winner       int
	currentTurn  int
	mu           sync.RWMutex
	startTime    time.Time
	lastMoveTime time.Time
}

func NewGame(id, size int) *Game {
	now := time.Now()
	return &Game{
		id:           id,
		size:         size,
		moves:        make([]Move, 0),
		isFinished:   false,
		winner:       0,
		currentTurn:  0,
		startTime:    now,
		lastMoveTime: now,
	}
}

// Геттеры
func (g *Game) GetID() int {
	return g.id
}

func (g *Game) GetSize() int {
	return g.size
}

func (g *Game) SetSize(size int) {
	if size >= 4 && size <= 20 {
		g.size = size
	}
}

func (g *Game) GetCurrentTurn() int {
	g.mu.RLock()
	defer g.mu.RUnlock()
	return g.currentTurn
}

func (g *Game) AddMove(move Move) {
	g.mu.Lock()
	defer g.mu.Unlock()
	g.moves = append(g.moves, move)
	g.currentTurn++
	g.lastMoveTime = time.Now()
}

func (g *Game) GetMoves() []Move {
	g.mu.RLock()
	defer g.mu.RUnlock()
	return g.moves
}

func (g *Game) IsFinished() bool {
	g.mu.RLock()
	defer g.mu.RUnlock()
	return g.isFinished
}

func (g *Game) SetFinished(finished bool) {
	g.mu.Lock()
	defer g.mu.Unlock()
	g.isFinished = finished
}

func (g *Game) GetWinner() int {
	g.mu.RLock()
	defer g.mu.RUnlock()
	return g.winner
}

func (g *Game) SetWinner(winner int) {
	g.mu.Lock()
	defer g.mu.Unlock()
	g.winner = winner
}

func (g *Game) GetStartTime() time.Time {
	return g.startTime
}

func (g *Game) GetLastMoveTime() time.Time {
	g.mu.RLock()
	defer g.mu.RUnlock()
	return g.lastMoveTime
}

func (g *Game) GetGameDuration() time.Duration {
	return time.Since(g.startTime)
}

func (g *Game) String() string {
	return fmt.Sprintf("Game{id=%d, size=%d, moves=%d, finished=%v}",
		g.id, g.size, len(g.moves), g.isFinished)
}