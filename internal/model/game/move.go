// internal/model/game/move.go
package game

import (
	"fmt"
	"time"
)

type Move struct {
	fromRow   int
	fromCol   int
	toRow     int
	toCol     int
	piece     *Piece
	playerID  int
	gameID    int
	timestamp time.Time
	duration  time.Duration
}

func NewMove(fromRow, fromCol, toRow, toCol int, piece *Piece, playerID, gameID int) Move {
	return Move{
		fromRow:   fromRow,
		fromCol:   fromCol,
		toRow:     toRow,
		toCol:     toCol,
		piece:     piece,
		playerID:  playerID,
		gameID:    gameID,
		timestamp: time.Now(),
	}
}

// Геттеры для всех полей
func (m *Move) GetFromRow() int {
	return m.fromRow
}

func (m *Move) GetFromCol() int {
	return m.fromCol
}

func (m *Move) GetToRow() int {
	return m.toRow
}

func (m *Move) GetToCol() int {
	return m.toCol
}

func (m *Move) GetPiece() *Piece {
	return m.piece
}

func (m *Move) GetPlayerID() int {
	return m.playerID
}

func (m *Move) GetGameID() int {
	return m.gameID
}

func (m *Move) GetTimestamp() time.Time {
	return m.timestamp
}

func (m *Move) GetDuration() time.Duration {
	return m.duration
}

func (m *Move) SetDuration(duration time.Duration) {
	m.duration = duration
}

func (m *Move) String() string {
	return fmt.Sprintf("Move[game=%d, player=%d]: (%d,%d) -> (%d,%d) %s [%v]",
		m.gameID, m.playerID, m.fromRow, m.fromCol, m.toRow, m.toCol, m.piece, m.duration)
}