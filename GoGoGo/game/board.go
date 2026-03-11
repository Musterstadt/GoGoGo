package main

// import (
// 	"fmt"

// 	rl "github.com/gen2brain/raylib-go/raylib"
// )

func NewPiece(x, y int32, setcolor PieceColor) Piece {
	return Piece{
		x:          x,
		y:          y,
		color:      setcolor,
		piece_size: 35,
	}
}

func roundto100(value int32) int32 {
	var step int32 = 100
	return (value + step/2) / step * step
}

func boardToScreen(x, y int32) (int, int) {
	boardOffsetX := 100
	boardOffsetY := 100
	space := 100

	screenX := boardOffsetX + space*int(x)
	screenY := boardOffsetY + space*int(y)
	return screenX, screenY
}

func ScreenToBoard(x, y int32) (int32, int32) {
	boardOffsetX := 100
	boardOffsetY := 100
	space := 100

	screenX := (int32(x) - int32(boardOffsetX)) / int32(space)
	screenY := (int32(y) - int32(boardOffsetY)) / int32(space)
	return screenX, screenY
}

func (s *state) addPiece(x, y int32, color PieceColor) {
	if x < 0 || y < 0 || x > int32(s.cols-1) || y > int32(s.rows-1) {
		return
	}

	if s.board[y][x] != nil {
		return
	}

	p := NewPiece(x, y, color)
	s.board[y][x] = &p
	s.moveCount++
}
