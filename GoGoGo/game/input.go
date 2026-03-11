package main

import (
	"fmt"

	rl "github.com/gen2brain/raylib-go/raylib"
)

func (s *state) mouseHandler() {
	if s.GameOver {
		return
	}

	if rl.IsMouseButtonPressed(rl.MouseButtonLeft) {
		mouseVector := rl.GetMousePosition()
		xboard, yboard := ScreenToBoard(roundto100(int32(mouseVector.X)), roundto100(int32(mouseVector.Y)))

		var currentColor PieceColor

		if s.moveCount%2 == 0 {
			currentColor = Black
		} else {
			currentColor = White
		}

		prevBoard := s.Deep_Copy(s.board)
		prevHash := s.BoardHash()
		prevMoveCount := s.moveCount

		s.addPiece(xboard, yboard, currentColor)
		if s.moveCount == prevMoveCount {
			return
		}

		s.CaptureAdjecentEnemyGroups(xboard, yboard, currentColor)

		placed := s.board[yboard][xboard]
		if placed != nil && s.Calculate_Group_Liberties(placed) == 0 {
			s.board = prevBoard
			s.moveCount = prevMoveCount
			fmt.Println("Suicide move")
			return
		}

		newHash := s.BoardHash()
		if s.lastBoardHash != "" && newHash == s.lastBoardHash {
			s.board = prevBoard
			s.moveCount = prevMoveCount
			fmt.Println("Ko!")
			return
		}
		s.lastBoardHash = prevHash
		s.drawMatrix()
		s.ConsecutivePasses = 0
		fmt.Println("Whitepoints:")
		fmt.Println(s.WhitePoints)

		fmt.Println("Blackpoints:")
		fmt.Println(s.BlackPoints)
	}
}

func (s *state) MouseHoverHandler() {
	if s.GameOver {
		return
	}

	mouseVector := rl.GetMousePosition()
	xboard, yboard := ScreenToBoard(roundto100(int32(mouseVector.X)), roundto100(int32(mouseVector.Y)))

	var currentColor PieceColor

	if s.moveCount%2 == 0 {
		currentColor = Black
	} else {
		currentColor = White
	}

	s.DrawHover(xboard, yboard, currentColor)
}

func (s *state) RoundSkipCheck() {
	if rl.IsKeyPressed(rl.KeySpace) {
		var currentColor PieceColor
		if s.moveCount%2 == 0 {
			currentColor = Black
		} else {
			currentColor = White
		}
		s.moveCount++
		if currentColor == White {
			println("Round skipped by White!")
			s.MessageStart = rl.GetTime()
			s.MessageText = "Round skipped by White!"
		} else {
			println("Round skipped by Black!")
			s.MessageStart = rl.GetTime()
			s.MessageText = "Round skipped by Black!"
		}
		s.ConsecutivePasses++
		if s.ConsecutivePasses >= 2 {
			fmt.Println("Alas game has reached its end, you may calculate thy points now")
			s.GameOver = true
		}
	}
}
