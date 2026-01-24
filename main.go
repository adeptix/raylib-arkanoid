package main

import (
	rl "github.com/gen2brain/raylib-go/raylib"
)

const (
	screenWidth  = 800
	screenHeight = 600
)

func main() {
	rl.InitWindow(screenWidth, screenHeight, "Arkanoid")
	defer rl.CloseWindow()

	rl.SetTargetFPS(60)

	levels := []Level{
		//&LevelOne{},
		//&LevelTwo{},
		&LevelThree{},
	}

	game := NewGameController(levels, 0, 3)

	for !rl.WindowShouldClose() {
		rl.BeginDrawing()
		rl.ClearBackground(rl.White)

		game.Update(rl.GetFrameTime())

		rl.EndDrawing()
	}
}
