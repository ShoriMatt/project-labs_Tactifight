package main

import rl "github.com/gen2brain/raylib-go/raylib"

func main() {
	Run()
}

func Run() {
	rl.InitWindow(screenWidth, screenHeight, "Tactifight - Les Sables Cosmiques")
	defer rl.CloseWindow()

	rl.SetTargetFPS(60)
	game := NewGame()
	for !rl.WindowShouldClose() {
		dt := rl.GetFrameTime()
		game.Update(dt)

		rl.BeginDrawing()
		rl.ClearBackground(rl.Black)
		game.Draw()
		rl.EndDrawing()
	}
}
