package main

import (
	// "fmt"

	rl "github.com/gen2brain/raylib-go/raylib"
)


func (s *state) DebugDrawPoints() {
	const (
		startX    int32 = 100
		startY    int32 = 100
		lenght    int32 = 800
		thickness int32 = 5
	)

	step := int32(s.space)

	for i := 0; i < s.rows; i++ {
		for j := 0; j < s.cols; j++ {
			x := startX + int32(j)*int32(step)
			y := startY + int32(i)*int32(step)
			rl.DrawRectangle(x, y, thickness, thickness, rl.Red)
		}
	}
}