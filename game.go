package main

import (
	"fmt"
	"image/color"
	"math/rand"
	"slices"

	rl "github.com/gen2brain/raylib-go/raylib"
)

const (
	gScreenWidth  = 800
	gScreenHeight = 600
	//gScreenWidth  = 1200
	//gScreenHeight = 720

	topBarHeight = gScreenHeight/12 + 10
	pauseKey     = rl.KeyEscape
)

// todo:
// - icons
// - change text anim to text in the center of window (with fade)
// - sounds
// - gradient to the bricks
// - bonuses (new game object + waits + icons + animations on icon)
// - levels

var (
	colorFireLight = rl.GetColor(0xffbf00ff)
	colorFire2     = rl.GetColor(0xffa500ff)
	colorFire3     = rl.GetColor(0xff8000ff)
	colorFire4     = rl.GetColor(0xff4000ff)

	colorsFire = []color.RGBA{colorFireLight, colorFire2, colorFire3, colorFire4}
)

type State int

const (
	StatePlay State = iota
	StateGameOver
	StateWin
	StateChangeLevel
	StatePause
)

type Game struct {
	state           State
	levelIdx        int
	levels          []Level
	hp              int
	score           int
	comboMultiplier int
	currentCombo    int
	ball            *Ball
	platform        *Platform
	onPlatform      bool
	bricks          []*Brick
	destroyedBricks []*Brick

	// effects
	efShieldBottom   bool
	efGun            bool
	efFireball       bool
	efPlatformBoost  bool
	efPlatformSlow   bool
	efPlatformSticky bool

	centerMessage          string
	centerMessageColor     color.RGBA
	centerMessageAnimation *Animation

	bombAnimations         []*Animation
	ballParticleWait       *Animation
	ballParticleAnimations []*Animation
	ballColorAnimation     *Animation
	changeLevelWait        *Animation
	comboWait              *Animation
}

type Level interface {
	Name() string
	Bricks() []*Brick
}

func NewGame(levels []Level) *Game {
	const batW = 160
	const batH = 20
	const batBottomMargin = batH * 2

	pl := &Platform{
		Pos:       rl.NewVector2(gScreenWidth/2-batW/2, gScreenHeight-batBottomMargin-batH),
		Size:      rl.NewVector2(batW, batH),
		Color:     rl.DarkGreen,
		Roundness: 0.5,
		SpeedX:    400,
	}

	const ballR = 10

	ball := &Ball{
		Radius:      ballR,
		Color:       rl.RayWhite,
		BorderColor: rl.Black,
		Velocity:    rl.NewVector2(0, 0),
	}

	return &Game{
		ball:     ball,
		platform: pl,
		levels:   levels,
	}
}

func (g *Game) SetLevelIdx(levelIdx int) {
	g.levelIdx = levelIdx
}

func (g *Game) SetStartHp(hp int) {
	g.hp = hp
}

func (g *Game) Run() {
	g.changeLevel(g.levelIdx, true)
	g.setState(StatePlay)

	rl.InitWindow(gScreenWidth, gScreenHeight, "Arkanoid")
	defer rl.CloseWindow()

	// load assets
	//g.assets.testTexture = loadTexture2D("localtest/test.png", 200, 100)
	//defer rl.UnloadTexture(g.assets.testTexture)

	rl.SetTargetFPS(60)
	rl.SetExitKey(rl.KeyRightBracket)

	for !rl.WindowShouldClose() {
		rl.BeginDrawing()
		rl.ClearBackground(rl.White)

		dt := rl.GetFrameTime()

		switch g.state {
		case StatePlay:
			g.handlePlay(dt)
		case StatePause:
			g.handlePause(dt)
		case StateWin:
			g.handleWin(dt)
		case StateGameOver:
			g.handleGameOver(dt)
		case StateChangeLevel:
			g.handleChangeLevel(dt)
		}

		rl.EndDrawing()
	}
}

func (g *Game) handlePlay(dt float32) {
	g.movePlatform(dt)
	g.platform.Draw()
	onPlatform := g.onPlatform

	if rl.IsKeyPressed(pauseKey) {
		g.setState(StatePause)
	}

	if onPlatform {
		g.ball.Pos = g.startBallPos() //todo: sticky ef

		if rl.IsKeyPressed(rl.KeySpace) {
			g.onPlatform = false
			g.ball.Velocity.Y = 300
		}
	}

	vel := g.ball.Velocity
	pos := g.ball.Pos

	if !onPlatform {
		minX := g.ball.Radius
		maxX := gScreenWidth - g.ball.Radius
		minY := topBarHeight + g.ball.Radius
		maxY := gScreenHeight - g.ball.Radius

		// walls
		if pos.X < minX {
			vel.X *= -1
			pos.X = minX
		} else if pos.X > maxX {
			vel.X *= -1
			pos.X = maxX
		}

		if pos.Y < minY {
			vel.Y *= -1
			pos.Y = minY
		} else if pos.Y > maxY && g.efShieldBottom {
			vel.Y *= -1
			pos.Y = maxY
		}

		if pos.Y > gScreenHeight+g.ball.Radius+10 {
			if g.hp <= 1 {
				g.hp--
				vel = rl.Vector2{}
				g.setState(StateGameOver)
			} else {
				g.hp--
				g.comboMultiplier = 1
				g.currentCombo = 0
				vel = rl.Vector2{}
				g.onPlatform = true
				g.setCenterMessage("-1 HP", rl.Red, 2)
			}
		}

		rect := g.platform.Rect()

		side := collisionSideCircleRect(pos, g.ball.Radius, rect)
		switch side {
		case Left:
			pos.X = rect.X - g.ball.Radius
		case Right:
			pos.X = rect.X + rect.Width + g.ball.Radius
		case Top:
			pos.Y = rect.Y - g.ball.Radius
		case Bottom:
			pos.Y = rect.Y + rect.Height + g.ball.Radius
		}

		if side != None {
			vel.Y *= -1
			vel.X = (pos.X - (g.platform.Pos.X + g.platform.Size.X/2)) / (g.platform.Size.X / 2) * 300
		}

		for _, br := range g.bricks {
			if br.HP <= 0 {
				continue
			}

			const depth = 0
			rect = br.Rect()
			radiusForCol := g.ball.Radius - depth
			noDeflect := g.efFireball

			side = collisionSideCircleRect(pos, radiusForCol, rect)
			if !noDeflect {
				switch side {
				case Left:
					vel.X *= -1
					pos.X = rect.X - radiusForCol
				case Right:
					vel.X *= -1
					pos.X = rect.X + rect.Width + radiusForCol
				case Top:
					vel.Y *= -1
					pos.Y = rect.Y - radiusForCol
				case Bottom:
					vel.Y *= -1
					pos.Y = rect.Y + rect.Height + radiusForCol
				}
			}

			if side != None {
				g.hitBrick(br, true, 1)
			}
		}

		pos.X += vel.X * dt
		pos.Y += vel.Y * dt

		g.ball.Pos = pos
		g.ball.Velocity = vel
	}

	hadDestroyed := g.processDestroyedBricks(dt)
	if hadDestroyed && g.noBricksLeft() {
		g.setState(StateChangeLevel)
	}

	g.processCombo(dt)

	g.runBallAnimations(dt)

	for _, br := range g.bricks {
		if br.HP > 0 {
			br.Draw()
		}
	}

	g.runBombAnimations(dt)

	//rl.DrawTexture(g.assets.testTexture, gScreenWidth/2 - g.assets.testTexture.Width/2, gScreenHeight/2 - g.assets.testTexture.Height/2, rl.White)

	g.ball.Draw()

	g.drawTopBar(dt)
	g.drawCenterMessage(dt)
}

func (g *Game) handlePause(dt float32) {
	//normDt := dt
	dt = 0

	g.platform.Draw()

	g.runBallAnimations(dt)

	for _, br := range g.bricks {
		if br.HP > 0 {
			br.Draw()
		}
	}

	// anims
	g.runBombAnimations(dt)

	g.ball.Draw()

	g.drawTopBar(dt)
	//g.drawCenterMessage(dt)
	g.drawModalWindow("PAUSE", []string{"Esc - resume", "A/<- - move left", "D/-> - move right", "Space - action"})

	if rl.IsKeyPressed(pauseKey) {
		g.setState(StatePlay)
	}
}

func (g *Game) handleWin(dt float32) {
	g.platform.Draw()

	g.runBallAnimations(dt)

	for _, br := range g.bricks {
		if br.HP > 0 {
			br.Draw()
		}
	}

	// anims
	g.runBombAnimations(dt)

	g.ball.Draw()

	g.drawTopBar(dt)
	//g.drawCenterMessage(dt)
	g.drawModalWindow("YOU WIN", []string{fmt.Sprintf("Score: %d", g.score), "R - restart", "A/<- - move left", "D/-> - move right", "Space - action"})

	if rl.IsKeyPressed(rl.KeyR) {
		g.changeLevel(0, true)
		g.setState(StatePlay)
	}
}

func (g *Game) handleGameOver(dt float32) {
	g.platform.Draw()

	g.runBallAnimations(dt)

	for _, br := range g.bricks {
		if br.HP > 0 {
			br.Draw()
		}
	}

	// anims
	g.runBombAnimations(dt)

	g.ball.Draw()

	g.drawTopBar(dt)
	//g.drawCenterMessage(dt)
	g.drawModalWindow("GAME OVER", []string{fmt.Sprintf("Score: %d", g.score), "R - restart", "A/<- - move left", "D/-> - move right", "Space - action"})

	if rl.IsKeyPressed(rl.KeyR) {
		g.changeLevel(0, true)
		g.setState(StatePlay)
	}
}

func (g *Game) handleChangeLevel(dt float32) {
	if g.changeLevelWait == nil {
		if g.levelIdx+1 >= len(g.levels) {
			g.setState(StateWin)
		} else {
			g.changeLevelWait = NewAnimation(func(dt float32, progress float32) {
				nextLevelText := fmt.Sprintf("Next level in: %d", int(rl.Lerp(2.9, 0, progress)))
				g.setCenterMessage(nextLevelText, rl.Black, -1)
			}, 3).OnFinish(func() {
				g.changeLevel(g.levelIdx+1, false)
				g.setState(StatePlay)
			})
		}
	} else {
		g.changeLevelWait.Run(dt)
	}

	g.platform.Draw()

	g.runBallAnimations(dt)

	for _, br := range g.bricks {
		if br.HP > 0 {
			br.Draw()
		}
	}

	// anims
	g.runBombAnimations(dt)

	g.ball.Draw()

	g.drawTopBar(dt)
	g.drawCenterMessage(dt)
}

func (g *Game) movePlatform(dt float32) {
	if rl.IsKeyDown(rl.KeyLeft) || rl.IsKeyDown(rl.KeyA) {
		g.platform.MoveLeft(dt)
	}

	if rl.IsKeyDown(rl.KeyRight) || rl.IsKeyDown(rl.KeyD) {
		g.platform.MoveRight(dt)
	}
}

func (g *Game) startBallPos() rl.Vector2 {
	const ballBottomMargin = -1
	return rl.NewVector2(g.platform.Pos.X+g.platform.Size.X/2, g.platform.Pos.Y-g.ball.Radius-ballBottomMargin)
}

func (g *Game) setState(state State) {
	g.state = state
}

func (g *Game) hitBrick(br *Brick, byCollision bool, damage int) {
	br.Hit(byCollision, damage)
	if br.HP <= 0 {
		g.destroyedBricks = append(g.destroyedBricks, br)
	}
}

func (g *Game) processDestroyedBricks(dt float32) bool {
	hadDestroyed := len(g.destroyedBricks) > 0

	for _, br := range g.destroyedBricks {
		g.score += br.Score * g.comboMultiplier
		g.currentCombo++

		if br.Type == Bomb {
			expCenter := br.Center()
			expSize := rl.Vector2Scale(br.Size, 3*0.8)

			waitAnim := NewAnimation(nil, 0.75).OnFinish(func() {
				g.explosion(expCenter, expSize)
			})

			expAnim := NewAnimation(func(dt float32, progress float32) {
				rl.DrawCircleV(expCenter, rl.Lerp(10, expSize.X/2, progress), rl.GetColor(0xFF000055))
			}, 1.5)

			g.bombAnimations = append(g.bombAnimations, waitAnim, expAnim)
			continue
		}
	}

	g.destroyedBricks = nil

	return hadDestroyed
}

func (g *Game) processCombo(dt float32) {
	const (
		maxMultiplier  = 3
		comboToUpgrade = 5
		resetInSec     = 10
	)

	if g.currentCombo >= comboToUpgrade {
		g.currentCombo -= comboToUpgrade

		if g.comboMultiplier < maxMultiplier {
			g.comboMultiplier++
		}

		g.comboWait = NewAnimation(nil, resetInSec).OnFinish(func() {
			g.comboMultiplier = 1
		})
	}

	if g.comboWait != nil {
		g.comboWait.Run(dt)
	}
}

func (g *Game) noBricksLeft() bool {
	for _, br := range g.bricks {
		if br.HP > 0 {
			return false
		}
	}

	return true
}

func (g *Game) explosion(center rl.Vector2, size rl.Vector2) {
	expRect := rl.NewRectangle(center.X-size.X/2, center.Y-size.Y/2, size.X, size.Y)

	for _, br := range g.bricks {
		if br.HP <= 0 {
			continue
		}

		if rl.CheckCollisionRecs(expRect, br.Rect()) {
			g.hitBrick(br, false, 20)
		}
	}
}

func (g *Game) changeLevel(levelIdx int, resetHPAndScore bool) {
	g.levelIdx = levelIdx
	g.bricks = g.levels[levelIdx].Bricks()

	for _, br := range g.bricks {
		br.Pos.Y += topBarHeight // shift all bricks down
	}

	g.removeMessage()
	g.comboMultiplier = 1
	g.currentCombo = 0
	g.comboWait = nil
	g.destroyedBricks = nil

	g.efShieldBottom = false
	g.efGun = false
	g.efFireball = false
	g.efPlatformBoost = false
	g.efPlatformSlow = false
	g.efPlatformSticky = false

	g.bombAnimations = nil
	g.ballParticleWait = nil
	g.ballParticleAnimations = nil
	g.ballColorAnimation = nil
	g.changeLevelWait = nil

	if resetHPAndScore {
		g.hp = 3
		g.score = 0
	}

	g.onPlatform = true
}

const (
	levelFontSize = 18
	hpFontSize    = 18
	fontSize      = 18
)

func (g *Game) drawTopBar(dt float32) {
	rl.DrawRectangle(0, 0, gScreenWidth, topBarHeight, rl.Gray)

	// left text
	const leftTextMargin = 8
	leftTextX := 10.0
	leftTextY := topBarHeight/2.0 - leftTextMargin/2.0 - levelFontSize

	levelText := fmt.Sprintf("Level %d: %s", g.levelIdx+1, g.levels[g.levelIdx].Name())
	rl.DrawText(levelText, int32(leftTextX), int32(leftTextY), levelFontSize, rl.Black)

	leftTextY += levelFontSize + leftTextMargin
	rl.DrawText(fmt.Sprintf("Score (x%d) %d", g.comboMultiplier, g.score), int32(leftTextX), int32(leftTextY), levelFontSize, rl.Black)

	// right text
	const (
		hpMarginRight = 20
		hpIconBallR   = 10
	)

	hpPos := rl.NewVector2(gScreenWidth-hpMarginRight-hpIconBallR, topBarHeight/2)
	rl.DrawCircleV(hpPos, hpIconBallR, rl.Black)
	rl.DrawCircleV(hpPos, hpIconBallR*0.6, rl.RayWhite)

	hpPos.X = hpPos.X - hpIconBallR - 10

	hpText := fmt.Sprintf("%d", g.hp)
	hpTextWidth := rl.MeasureText(hpText, hpFontSize)

	rl.DrawText(hpText, int32(hpPos.X)-hpTextWidth, topBarHeight/2-levelFontSize/2, levelFontSize, rl.Black)
}

func (g *Game) drawModalWindow(title string, textLines []string) {
	const (
		modalW = gScreenWidth / 2
		modalH = gScreenHeight / 2
	)

	rl.DrawRectangle(0, 0, gScreenWidth, gScreenHeight, rl.GetColor(0x18181844))

	modalRec := rl.NewRectangle(gScreenWidth/2-modalW/2, gScreenHeight/2-modalH/2, modalW, modalH)
	rl.DrawRectangleRec(modalRec, rl.White)
	rl.DrawRectangleLinesEx(modalRec, 3, rl.Gray)

	rl.DrawText(title, int32(modalRec.X+modalRec.Width/2)-rl.MeasureText(title, fontSize+2)/2, int32(modalRec.Y)+15, fontSize+2, rl.Black)

	posY := int32(modalRec.Y) + 65

	for _, textLine := range textLines {
		rl.DrawText(textLine, int32(modalRec.X+modalRec.Width/2)-rl.MeasureText(textLine, fontSize)/2, posY, fontSize, rl.Black)
		posY += fontSize + 20
	}
}

func (g *Game) drawCenterMessage(dt float32) {
	if g.centerMessage == "" {
		return
	}

	if g.centerMessageAnimation != nil {
		g.centerMessageAnimation.Run(dt)
		return
	}

	msgTextWidth := rl.MeasureText(g.centerMessage, fontSize)
	rl.DrawText(g.centerMessage, gScreenWidth/2-msgTextWidth/2, gScreenHeight/2-fontSize/2, fontSize, g.centerMessageColor)
}

func (g *Game) setCenterMessage(message string, color color.RGBA, fadeSec float32) {
	g.centerMessage = message
	g.centerMessageColor = color

	if fadeSec <= 0 {
		return
	}

	msgTextWidth := rl.MeasureText(g.centerMessage, fontSize)
	posY := float32(gScreenHeight/2 - fontSize/2)
	const maxDtY = 60

	g.centerMessageAnimation = NewAnimation(func(dt float32, progress float32) {
		rl.DrawText(g.centerMessage, gScreenWidth/2-msgTextWidth/2, int32(posY+maxDtY*easeOutQuad(progress)), fontSize, rl.Fade(g.centerMessageColor, 1-progress))
	}, fadeSec).OnFinish(func() {
		g.removeMessage()
	})
}

func (g *Game) removeMessage() {
	g.centerMessage = ""
	g.centerMessageColor = color.RGBA{}
	g.centerMessageAnimation = nil
}

func (g *Game) runBombAnimations(dt float32) {
	for _, anim := range g.bombAnimations {
		anim.Run(dt)
	}

	g.bombAnimations = slices.DeleteFunc(g.bombAnimations, func(anim *Animation) bool {
		return anim.IsFinished()
	})
}

func (g *Game) runBallAnimations(dt float32) {
	g.ball.BorderColor = rl.Black

	if g.efFireball {
		if g.ballColorAnimation == nil {
			g.ballColorAnimation = NewAnimation(func(dt float32, progress float32) {
				progress = progress*2 - 1

				if progress < 0 {
					progress = -progress
				}

				g.ball.BorderColor = rl.ColorLerp(colorFireLight, colorFire4, progress)
			}, 3).OnFinish(func() {
				g.ballColorAnimation = nil
			})
		}

		if g.ballParticleWait == nil {
			const (
				spawnPeriod   = 1.0 / 60 * 3
				particleCount = 5
				particleSize  = 10
			)

			g.ballParticleWait = NewAnimation(nil, spawnPeriod).OnFinish(func() {
				for range particleCount {
					center := g.ball.Pos

					dx := g.ball.Radius * randFloat(-1, 1)
					dy := g.ball.Radius * randFloat(-1, 1)
					center.X += dx
					center.Y += dy
					pColor := randElementWeighted(colorsFire, 55, 25, 15, 5)

					g.ballParticleAnimations = append(g.ballParticleAnimations, NewAnimation(func(dt float32, progress float32) {
						rd := rl.Lerp(particleSize/2, 2, progress)
						rl.DrawCircleV(center, rd, pColor)
					}, 0.5))
				}

				g.ballParticleWait = nil
			})
		}
	}

	if g.ballColorAnimation != nil {
		g.ballColorAnimation.Run(dt)
	}

	if g.ballParticleWait != nil {
		g.ballParticleWait.Run(dt)
	}

	for _, anim := range g.ballParticleAnimations {
		anim.Run(dt)
	}

	g.ballParticleAnimations = slices.DeleteFunc(g.ballParticleAnimations, func(anim *Animation) bool {
		return anim.IsFinished()
	})
}

func loadTexture2D(fileName string, newWidth, newHeight int32) rl.Texture2D {
	img := rl.LoadImage(fileName)
	defer rl.UnloadImage(img)

	if newWidth > 0 && newHeight > 0 {
		rl.ImageResize(img, newWidth, newHeight)
	}

	return rl.LoadTextureFromImage(img)
}

func easeOutQuad(x float32) float32 {
	return 1 - (1-x)*(1-x)
}

func randFloat(min float32, max float32) float32 {
	return rand.Float32()*(max-min) + min
}

func randElement[Slice ~[]E, E any](s Slice) E {
	return s[rand.Intn(len(s))]
}

func randElementWeighted[Slice ~[]E, E any](s Slice, weights ...int) E {
	if len(weights) != len(s) {
		panic("randElementWeighted: invalid weights")
	}

	sum := 0
	for _, weight := range weights {
		sum += weight
	}

	r := rand.Intn(sum)

	acc := 0
	for i, w := range weights {
		acc += w
		if r < acc {
			return s[i]
		}
	}

	return s[len(s)-1]
}
