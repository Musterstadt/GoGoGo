package main

// import (
// 	"fmt"

// 	rl "github.com/gen2brain/raylib-go/raylib"
// )

func (s *state) Calculate_Group_Liberties(start *Piece) int {
	if start == nil {
		return 0
	}

	dirs := [][2]int32{{0, -1}, {0, 1}, {1, 0}, {-1, 0}}

	visited := make(map[*Piece]bool)

	libertiesSet := make(map[[2]int32]struct{})

	var search func(p *Piece)
	search = func(p *Piece) {
		if p == nil || visited[p] {
			return
		}
		visited[p] = true

		for _, d := range dirs {
			x := p.x + d[0]
			y := p.y + d[1]

			if x < 0 || y < 0 || x >= int32(s.cols) || y >= int32(s.rows) {
				continue
			}

			n := s.board[int(y)][int(x)]
			if n == nil {
				libertiesSet[[2]int32{x, y}] = struct{}{}
				continue
			}

			if n.color == start.color {
				search(n)
			}
		}
	}
	search(start)
	return len(libertiesSet)
}

func (s *state) CollectGroup(start *Piece) []*Piece {
	if start == nil {
		return nil
	}

	dirs := [][2]int32{{0, -1}, {0, 1}, {1, 0}, {-1, 0}}

	visited := make(map[*Piece]bool)

	group := []*Piece{}
	var dfs func(p *Piece)
	dfs = func(p *Piece) {
		if p == nil || visited[p] {
			return
		}
		visited[p] = true
		group = append(group, p)

		for _, d := range dirs {
			x := p.x + d[0]
			y := p.y + d[1]

			if x < 0 || y < 0 || x >= int32(s.cols) || y >= int32(s.rows) {
				continue
			}

			n := s.board[int(y)][int(x)]

			if n != nil && n.color == start.color {
				dfs(n)
			}
		}
	}
	dfs(start)
	return group
}

func (s *state) RemoveGroup(group []*Piece) {
	for _, p := range group {
		if p != nil {
			s.board[int(p.y)][int(p.x)] = nil
		}
	}
}

func oppositeColor(c PieceColor) PieceColor {
	if c == Black {
		return White
	}
	return Black
}

func (s *state) CaptureAdjecentEnemyGroups(x, y int32, myColor PieceColor) int {
	dirs := [][2]int32{{0, -1}, {0, 1}, {1, 0}, {-1, 0}}
	enemyColor := oppositeColor(myColor)
	checked := make(map[*Piece]bool)
	captured := 0

	for _, d := range dirs {
		nx, ny := x+d[0], y+d[1]
		if nx < 0 || ny < 0 || nx >= int32(s.cols) || ny >= int32(s.rows) {
			continue
		}

		neighbor := s.board[ny][nx]
		if neighbor == nil || neighbor.color != enemyColor || checked[neighbor] {
			continue
		}

		group := s.CollectGroup(neighbor)
		for _, p := range group {
			checked[p] = true
		}

		if s.Calculate_Group_Liberties(neighbor) == 0 {
			captured += len(group)
			s.RemoveGroup(group)
		}
	}
	if myColor == Black {
		s.BlackPoints += int32(captured)
	} else {
		s.WhitePoints += int32(captured)
	}
	return captured
}

func (s *state) Calculate_Liberties() {

	waiting_stones := make(map[*Piece]struct{})

	for i := 0; i < s.rows; i++ {
		for j := 0; j < s.cols; j++ {
			if s.board[i][j] == nil {
				continue
			}
			if s.Calculate_Group_Liberties(s.board[i][j]) == 0 {
				waiting_stones[s.board[i][j]] = struct{}{}
			}
		}
	}
	for stone := range waiting_stones {
		if stone != nil {
			s.board[int(stone.y)][int(stone.x)] = nil
		}
	}
}

func (s *state) Available_Liberties(x, y int32, dstColor PieceColor) int {
	dirs := [][2]int32{{0, -1}, {0, 1}, {1, 0}, {-1, 0}}
	libs := 0

	for _, d := range dirs {
		nx, ny := x+d[0], y+d[1]

		if nx >= 0 && nx < int32(s.cols) &&
			ny >= 0 && ny < int32(s.rows) {
			cell := s.board[ny][nx]
			if cell == nil || cell.color == dstColor {
				libs++
			}
		}
	}
	return libs
}

func (s *state) Deep_Copy(board [][]*Piece) [][]*Piece {
	dst := make([][]*Piece, len(board))

	for i := range dst {
		dst[i] = make([]*Piece, len(board[i]))

		for j := range board[i] {
			if board[i][j] != nil {
				p := *board[i][j]
				p.x = int32(j)
				p.y = int32(i)
				dst[i][j] = &p
			}
		}
	}
	return dst
}

func (s *state) Board_Compare(a, b [][]*Piece) bool {
	if len(a) != len(b) {
		return false
	}

	for i := range a {
		if len(a[i]) != len(b[i]) {
			return false
		}

		for j := range a[i] {
			if a[i][j] == nil && b[i][j] == nil {
				continue
			}

			if a[i][j] == nil || b[i][j] == nil {
				return false
			}

			if a[i][j].color != b[i][j].color {
				return false
			}
		}
	}
	return true
}
