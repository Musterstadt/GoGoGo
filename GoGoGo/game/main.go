package main

import (
	///"fmt"

	rl "github.com/gen2brain/raylib-go/raylib"
)

func main() {
	var resX int32 = 1000
	var resY int32 = 1000

	game := &state{
		rows:              9,
		cols:              9,
		space:             100,
		pieces:            make([]Piece, 0),
		moveCount:         0,
		hoverPieceSize:    35,
		WhitePoints:       0,
		BlackPoints:       0,
		ConsecutivePasses: 0,
		GameOver:          false,
	}

	game.board = make([][]*Piece, game.rows)
	for i := range game.board {
		game.board[i] = make([]*Piece, game.cols)
	}

	rl.InitWindow(resX, resY, "Go Go Go")
	defer rl.CloseWindow()

	rl.SetTargetFPS(60)

	for !rl.WindowShouldClose() {
		rl.BeginDrawing()
		rl.ClearBackground(rl.Beige)

		if !game.GameOver {
			game.mouseHandler()
			game.MouseHoverHandler()
			game.RoundSkipCheck()
			game.SkipMessage(game.MessageText, 3.0)
		} else {
			game.DrawGameOverMessage(resX, resY)
		}
		game.drawField()
		game.drawPieces()
		rl.EndDrawing()
	}
}
