//go:build wasm

package main

import (
	"embed"
	"image/color"

	rl "github.com/gen2brain/raylib-go/raylib"
)

const (
	screenWidth  = 800
	screenHeight = 600
	//screenWidth  = 1200
	//screenHeight = 720

	topBarHeight = screenHeight/12 + 10
	pauseKey     = rl.KeyEscape
	exitKey      = rl.KeyNull
	debugMode    = true
)

var (
	// brick palette
	colorInkBlack       = rl.GetColor(0x001219ff)
	colorDarkTeal       = rl.GetColor(0x005f73ff)
	colorDarkCyan       = rl.GetColor(0x0a9396ff)
	colorPearlAqua      = rl.GetColor(0x94d2bdff)
	colorVanillaCustard = rl.GetColor(0xe9d8a6ff)
	colorGoldenOrange   = rl.GetColor(0xee9b00ff)
	colorBurntCaramel   = rl.GetColor(0xca6702ff)
	colorRustySpice     = rl.GetColor(0xbb3e03ff)
	colorOxidizedIron   = rl.GetColor(0xae2012ff)
	colorBrownRed       = rl.GetColor(0x9b2226ff)

	// fireball palette
	colorFireLight = rl.GetColor(0xffbf00ff)
	colorFire2     = rl.GetColor(0xffa500ff)
	colorFire3     = rl.GetColor(0xff8000ff)
	colorFire4     = rl.GetColor(0xff4000ff)

	colorsFire = []color.RGBA{colorFireLight, colorFire2, colorFire3, colorFire4}
)

//go:embed assets
var ASSETS embed.FS

func main() {
	rl.AddFileSystem(ASSETS)

	rl.InitWindow(screenWidth, screenHeight, "Arkanoid")
	defer rl.CloseWindow()

	rl.InitAudioDevice()
	defer rl.CloseAudioDevice()

	rl.SetTargetFPS(60)
	rl.SetExitKey(exitKey)

	game := NewGame()
	defer game.UnloadAssets()

	updateFn := func() {
		game.Update()
		game.Draw()
	}

	rl.SetMainLoop(updateFn)

	for !rl.WindowShouldClose() {
		updateFn()
	}
}
