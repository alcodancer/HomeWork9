// internal/model/board/factory.go
package board

import (
	"chess/internal/model/game"
)

func SetupInitialBoard(boardID, gameID, boardSize int) *Board {
	board := NewBoard(boardID, gameID, boardSize)

	whiteBackRow := []string{"♖", "♘", "♗", "♔", "♕", "♗", "♘", "♖"}
	whitePawns := []string{"♙", "♙", "♙", "♙", "♙", "♙", "♙", "♙"}

	blackBackRow := []string{"♜", "♞", "♝", "♚", "♛", "♝", "♞", "♜"}
	blackPawns := []string{"♟", "♟", "♟", "♟", "♟", "♟", "♟", "♟"}

	// Расставляем черные фигуры (верхняя часть доски)
	for i := 0; i < 8 && i < boardSize; i++ {
		if i < len(blackPawns) {
			piece := game.NewPiece("pawn", game.Black, []rune(blackPawns[i])[0])
			board.SetPiece(1, i, piece) // ряд 1 (второй сверху)
		}
		if i < len(blackBackRow) {
			piece := game.NewPiece("rook", game.Black, []rune(blackBackRow[i])[0])
			board.SetPiece(0, i, piece) // ряд 0 (самый верхний)
		}
	}

	// Расставляем белые фигуры (нижняя часть доски)
	for i := 0; i < 8 && i < boardSize; i++ {
		if i < len(whitePawns) {
			piece := game.NewPiece("pawn", game.White, []rune(whitePawns[i])[0])
			board.SetPiece(boardSize-2, i, piece) // предпоследний ряд
		}
		if i < len(whiteBackRow) {
			piece := game.NewPiece("rook", game.White, []rune(whiteBackRow[i])[0])
			board.SetPiece(boardSize-1, i, piece) // последний ряд
		}
	}

	return board
}