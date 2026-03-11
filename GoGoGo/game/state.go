package main

// import (
// 	"fmt"

// 	rl "github.com/gen2brain/raylib-go/raylib"
// )

type state struct {
	rows              int
	cols              int
	space             int
	pieces            []Piece
	board             [][]*Piece
	lastBoard         [][]*Piece
	lastBoardHash     string
	moveCount         int
	hoverPieceSize    int32
	WhitePoints       int32
	BlackPoints       int32
	ConsecutivePasses int
	GameOver          bool
	MessageStart      float64
	MessageText       string
}

type Piece struct {
	x          int32
	y          int32
	piece_size float32
	color      PieceColor
	liberties  int32
}

type PieceColor int

const (
	Black PieceColor = iota
	White
)
