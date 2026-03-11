package main

import (
	"fmt"
	"math"

	rl "github.com/gen2brain/raylib-go/raylib"
)

func (s *state) drawField() {
	const (
		startX    int32 = 100
		startY    int32 = 100
		lenght    int32 = 800
		thickness int32 = 5
	)

	step := int32(s.space)
	width := int32(s.cols-1) * step
	height := int32(s.rows-1) * step

	for row := 0; row < s.rows; row++ {
		y := startY + int32(row)*int32(step)
		rl.DrawRectangle(startX, y, width+thickness, thickness, rl.Black)
	}

	for col := 0; col < s.cols; col++ {
		x := startX + int32(col)*int32(step)
		rl.DrawRectangle(x, startY, thickness, height+thickness, rl.Black)
	}

}

func (s *state) drawPieces() {
	for by, row := range s.board {
		for bx, piece := range row {
			if piece == nil {
				continue
			}

			sx, sy := boardToScreen(int32(bx), int32(by))
			if piece.color == Black {
				rl.DrawCircle(int32(sx), int32(sy), piece.piece_size, rl.Black)
			} else {
				rl.DrawCircle(int32(sx), int32(sy), piece.piece_size, rl.White)
			}
		}
	}
}

func (s *state) drawMatrix() {
	const n = 9
	var tmp string = "nil"
	fmt.Print("\n")
	for i := 0; i < n; i++ {
		for j := 0; j < n; j++ {
			if s.board[i][j] == nil {
				tmp = " "
				fmt.Printf("[%s]", tmp)
				continue
			}
			if s.board[i][j].color == Black {
				tmp = "X"
			}
			if s.board[i][j].color == White {
				tmp = "O"
			}

			fmt.Printf("[%s]", tmp)
		}
		fmt.Print("\n")
	}
}

func (s *state) BoardHash() string {
	hash := ""
	for i := 0; i < s.rows; i++ {
		for j := 0; j < s.cols; j++ {
			if s.board[i][j] == nil {
				hash += "[ ]"
				continue
			}
			if s.board[i][j].color == Black {
				hash += "[X]"
			} else if s.board[i][j].color == White {
				hash += "[O]"
			}
		}
		hash += "\n"
	}
	return hash
}

func (s *state) DrawHover(bx, by int32, color PieceColor) {
	if bx < 0 || by < 0 || bx >= int32(s.cols) || by >= int32(s.rows) {
		return
	}
	sx, sy := boardToScreen(int32(bx), int32(by))
	if color == Black {
		rl.DrawCircle(int32(sx), int32(sy), float32(s.hoverPieceSize), rl.NewColor(0, 0, 0, 100))
	} else {
		rl.DrawCircle(int32(sx), int32(sy), float32(s.hoverPieceSize), rl.NewColor(255, 255, 255, 100))
	}
}

func (s *state) DrawGameOverMessage(resx, resy int32) {
	text := "Game Over, count your points"
	size := int32(40)

	width := rl.MeasureText(text, size)

	x := (resx - width) / 2
	y := resy / 25

	t := float64(rl.GetTime())

	pulse := math.Sin(t*4) * 30
	alpha := pulse*3 + 150
	rl.DrawText(text, x, y, size, rl.NewColor(0, 0, 0, uint8(alpha)))
}

func (s *state) SkipMessage(message string, duration float32) {
	resx, resy := 1000, 1000

	t := float64(rl.GetTime() - s.MessageStart)
	if t >= float64(duration) {
		s.MessageText = ""
		return
	}

	size := int32(40)
	width := rl.MeasureText(message, size)
	x := (int32(resx) - int32(width)) / 2
	y := resy / 25
	pulse := math.Sin(t*4) * 30
	alpha := pulse*3 + 150
	textColor := rl.NewColor(0, 0, 0, uint8(alpha))
	if s.moveCount%2 == 0 {
		textColor = rl.NewColor(255, 255, 255, uint8(alpha))
	} else {
		textColor = rl.NewColor(0, 0, 0, uint8(alpha))
	}
	rl.DrawText(message, int32(x), int32(y), size, textColor)
}
