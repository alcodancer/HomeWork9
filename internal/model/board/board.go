// internal/model/board/board.go
package board

import (
	"fmt"
	"strings"
	"sync"
)

type PieceInterface interface {
	GetSymbol() rune
	String() string
}

type Board struct {
	id     int
	gameID int
	cells  [][]Cell
	size   int
	mu     sync.RWMutex
}

type Cell struct {
	row     int
	col     int
	piece   PieceInterface
	isEmpty bool
}

func NewBoard(id, gameID, size int) *Board {
	cells := make([][]Cell, size)
	for i := 0; i < size; i++ {
		cells[i] = make([]Cell, size)
		for j := 0; j < size; j++ {
			cells[i][j] = Cell{
				row:     i,
				col:     j,
				isEmpty: true,
				piece:   nil,
			}
		}
	}
	return &Board{
		id:     id,
		gameID: gameID,
		cells:  cells,
		size:   size,
	}
}

func (b *Board) GetID() int {
	return b.id
}

func (b *Board) GetGameID() int {
	return b.gameID
}

func (b *Board) GetSize() int {
	return b.size
}

func (b *Board) GetCell(row, col int) *Cell {
	b.mu.RLock()
	defer b.mu.RUnlock()
	if row >= 0 && row < b.size && col >= 0 && col < b.size {
		return &b.cells[row][col]
	}
	return nil
}

func (b *Board) SetPiece(row, col int, piece PieceInterface) {
	b.mu.Lock()
	defer b.mu.Unlock()
	if row >= 0 && row < b.size && col >= 0 && col < b.size {
		b.cells[row][col].piece = piece
		b.cells[row][col].isEmpty = (piece == nil)
	}
}

func (b *Board) IsEmpty(row, col int) bool {
	b.mu.RLock()
	defer b.mu.RUnlock()
	if cell := b.GetCell(row, col); cell != nil {
		return cell.isEmpty
	}
	return false
}

func (b *Board) GetPiece(row, col int) PieceInterface {
	b.mu.RLock()
	defer b.mu.RUnlock()
	if cell := b.GetCell(row, col); cell != nil {
		return cell.piece
	}
	return nil
}

func (b *Board) MovePiece(fromRow, fromCol, toRow, toCol int) bool {
	b.mu.Lock()
	defer b.mu.Unlock()

	if fromRow < 0 || fromRow >= b.size || fromCol < 0 || fromCol >= b.size ||
		toRow < 0 || toRow >= b.size || toCol < 0 || toCol >= b.size {
		return false
	}

	piece := b.cells[fromRow][fromCol].piece
	if piece == nil {
		return false
	}

	if !b.cells[toRow][toCol].isEmpty {
		return false
	}

	b.cells[toRow][toCol].piece = piece
	b.cells[toRow][toCol].isEmpty = false
	b.cells[fromRow][fromCol].piece = nil
	b.cells[fromRow][fromCol].isEmpty = true

	return true
}

func (b *Board) Clear() {
	b.mu.Lock()
	defer b.mu.Unlock()
	for i := 0; i < b.size; i++ {
		for j := 0; j < b.size; j++ {
			b.cells[i][j].piece = nil
			b.cells[i][j].isEmpty = true
		}
	}
}

func (b *Board) String() string {
	b.mu.RLock()
	defer b.mu.RUnlock()

	var result strings.Builder
	result.WriteString(fmt.Sprintf("Доска %d (игра %d):\n", b.id, b.gameID))
	result.WriteString("  ")
	for i := 0; i < b.size; i++ {
		result.WriteString(fmt.Sprintf("%c|", 'A'+i))
	}
	result.WriteString("\n")

	for i := 0; i < b.size; i++ {
		result.WriteString(fmt.Sprintf("%d ", i+1))
		for j := 0; j < b.size; j++ {
			if b.cells[i][j].piece != nil {
				result.WriteString(fmt.Sprintf("%c|", b.cells[i][j].piece.GetSymbol()))
			} else if (i+j)%2 == 0 {
				result.WriteString(" |")
			} else {
				result.WriteString("▒|")
			}
		}
		result.WriteString("\n")
	}
	return result.String()
}