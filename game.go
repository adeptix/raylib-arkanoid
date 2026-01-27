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

	topBarHeight = gScreenHeight/12 + 10

	//gScreenWidth  = 1200
	//gScreenHeight = 720
)

// todo:
// - icons
// - change text anim to text in the center of window (with fade)
// - sounds
// - gradient to the bricks
// - bonuses (new game object + waits + icons + animations on icon)
// - pause menu + controls hints (override esc button)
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

	message          string
	messageAnimation *Animation

	bombAnimations         []*Animation
	ballParticleWait       *Animation
	ballParticleAnimations []*Animation
	ballColorAnimation     *Animation
	changeLevelWait        *Animation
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
		state:      StatePlay,
		hp:         3,
		ball:       ball,
		platform:   pl,
		levelIdx:   0,
		levels:     levels,
		onPlatform: true,
		efFireball: true,
	}
}

func (g *Game) SetLevelIdx(levelIdx int) {
	g.levelIdx = levelIdx
}

func (g *Game) SetStartHp(hp int) {
	g.hp = hp
}

func (g *Game) Run() {
	g.SetBricks(g.levels[g.levelIdx].Bricks())

	rl.InitWindow(gScreenWidth, gScreenHeight, "Arkanoid")
	defer rl.CloseWindow()

	rl.SetTargetFPS(60)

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
	g.drawTopBar(dt)
	g.movePlatform(dt)
	g.platform.Draw()
	onPlatform := g.onPlatform

	if rl.IsKeyPressed(rl.KeyP) {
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
				vel = rl.Vector2{}
				g.setMessage("game over")
				g.setState(StateGameOver)
			} else {
				g.hp--
				vel = rl.Vector2{}
				g.onPlatform = true
				g.setMessageTemporary("you lose 1hp", 3)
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

	g.runBallAnimations(dt)

	for _, br := range g.bricks {
		if br.HP > 0 {
			br.Draw()
		}
	}

	g.runBombAnimations(dt)

	g.ball.Draw() // must be the last draw call
}

func (g *Game) handlePause(dt float32) {
	//normDt := dt
	dt = 0

	if rl.IsKeyPressed(rl.KeyP) {
		g.setState(StatePlay)
	}

	g.drawTopBar(dt) // pause top bar animations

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
}

func (g *Game) handleWin(dt float32) {
	g.drawTopBar(dt)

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
}

func (g *Game) handleGameOver(dt float32) {
	g.drawTopBar(dt)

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
}

func (g *Game) handleChangeLevel(dt float32) {
	g.drawTopBar(dt)

	if g.changeLevelWait == nil {
		if g.levelIdx+1 >= len(g.levels) {
			g.setMessage("YOU WIN")
			g.setState(StateWin)
		} else {
			g.changeLevelWait = NewAnimation(func(dt float32, progress float32) {
				nextLevelText := fmt.Sprintf("Next level in: %d", int(rl.Lerp(2.9, 0, progress)))
				g.setMessage(nextLevelText)
			}, 3).OnFinish(func() {
				g.changeLevelWait = nil
				g.removeMessage()

				// todo: remove all effects, etc

				g.levelIdx++
				g.SetBricks(g.levels[g.levelIdx].Bricks())
				g.onPlatform = true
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

func (g *Game) SetBricks(bricks []*Brick) {
	g.bricks = bricks

	for _, br := range g.bricks {
		br.Pos.Y += topBarHeight // shift all bricks down
	}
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
	rl.DrawText(fmt.Sprintf("Score: %d", g.score), int32(leftTextX), int32(leftTextY), levelFontSize, rl.Black)

	const hpRad = 18
	const hpLineW = 20
	const hpLineH = 6
	const hpMargin = 20

	rl.DrawCircle(gScreenWidth-hpMargin-hpRad, topBarHeight/2, hpRad, rl.White)
	rl.DrawRectangle(gScreenWidth-hpMargin-hpRad-hpLineW/2, topBarHeight/2-hpLineH/2, hpLineW, hpLineH, rl.Red)
	rl.DrawRectangle(gScreenWidth-hpMargin-hpRad-hpLineH/2, topBarHeight/2-hpLineW/2, hpLineH, hpLineW, rl.Red)

	hpText := fmt.Sprintf("%d", g.hp)
	hpTextWidth := rl.MeasureText(hpText, hpFontSize)

	rl.DrawText(hpText, gScreenWidth-hpMargin-2*hpRad-10-hpTextWidth, topBarHeight/2-levelFontSize/2, levelFontSize, rl.Black)

	if g.message != "" && g.messageAnimation == nil {
		msgTextWidth := rl.MeasureText(g.message, fontSize)
		rl.DrawText(g.message, gScreenWidth/2-msgTextWidth/2, int32(topBarHeight/2-fontSize/2), fontSize, rl.Black)
	}

	if g.message != "" && g.messageAnimation != nil {
		g.messageAnimation.Run(dt)
	}
}

func (g *Game) setMessage(msg string) {
	g.message = msg
	g.messageAnimation = nil
}

func (g *Game) setMessageTemporary(msg string, sec float32) {
	g.message = msg

	const animSpeed = 24
	const maxDtY = 6
	startPosY := float32(topBarHeight/2 - fontSize/2)
	posY := startPosY
	direction := float32(-1)

	g.messageAnimation = NewAnimation(func(dt float32, progress float32) {
		if posY < startPosY-maxDtY || posY > startPosY+maxDtY {
			direction = -direction
		}

		posY += animSpeed * dt * direction

		msgTextWidth := rl.MeasureText(g.message, fontSize)
		rl.DrawText(g.message, gScreenWidth/2-msgTextWidth/2, int32(posY), fontSize, rl.Black)
	}, sec).
		OnFinish(func() {
			g.messageAnimation = nil
			g.message = ""
		})
}

func (g *Game) removeMessage() {
	g.message = ""
	g.messageAnimation = nil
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
