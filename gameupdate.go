package main

import (
	"fmt"
	"image/color"
	"slices"

	rl "github.com/gen2brain/raylib-go/raylib"
)

// todo:
// - sounds
// - levels

// коллизия с bricks (шар ставится в чуть смещенную позицию)
// реализация всех бонусов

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
	fallingBonuses  []*Bonus
	activeBonuses   []*BonusView

	centerMessage         string
	centerMessageColor    color.RGBA
	tempMessageAnimations []*TempMessageAnimation

	explosionAnimations    []*ExplosionAnimation
	ballColorTimer         *Timer
	ballParticleTimer      *Timer
	ballParticleAnimations []*BallParticleAnimation
	changeLevelTimer       *Timer
	comboTimer             *Timer
}

type Level interface {
	Name() string
	Bricks() []*Brick
}

// NewGame initialized game and assets.
// rl.InitWindow is required
func NewGame() *Game {
	g := &Game{
		ball:     NewBall(),
		platform: NewPlatform(),
		levels: []Level{
			//&LevelTest{},
			&LevelTestBonuses{},
		},
	}

	InitBonuses()

	g.ChangeLevel(g.levelIdx, true)
	g.setState(StatePlay)

	return g
}

func (g *Game) UnloadAssets() {
	for _, bTemplate := range typeToBonus {
		rl.UnloadTexture(bTemplate.Texture)
	}
}

func (g *Game) ChangeLevel(levelIdx int, resetHPAndScore bool) {
	g.levelIdx = levelIdx
	g.bricks = g.levels[levelIdx].Bricks()

	g.centerMessage = ""
	g.centerMessageColor = color.RGBA{}
	g.tempMessageAnimations = nil
	g.comboMultiplier = 1
	g.currentCombo = 0
	g.comboTimer = nil
	g.destroyedBricks = nil
	g.fallingBonuses = nil
	g.activeBonuses = nil

	g.explosionAnimations = nil
	g.ballParticleTimer = nil
	g.ballParticleAnimations = nil
	g.ballColorTimer = nil
	g.changeLevelTimer = nil
	g.ball.BorderColor = rl.Black
	g.ball.ResetRadius()

	if resetHPAndScore {
		g.hp = 3
		g.score = 0
	}

	g.onPlatform = true
}

func (g *Game) Update() {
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
}

func (g *Game) handlePlay(dt float32) {
	if rl.IsKeyPressed(pauseKey) {
		g.setState(StatePause)
	}

	g.platform.Update(dt)

	if g.onPlatform {
		g.ball.Pos = g.startBallPos() //todo: sticky ef

		if rl.IsKeyPressed(rl.KeySpace) {
			g.onPlatform = false
			g.ball.Velocity.Y = 300
		}
	} else {
		g.ball.Update(dt)

		vel := g.ball.Velocity
		pos := g.ball.Pos

		minX := g.ball.Radius
		maxX := screenWidth - g.ball.Radius
		minY := topBarHeight + g.ball.Radius
		maxY := screenHeight - g.ball.Radius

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
		} else if pos.Y > maxY && g.isBonusActive(BonusBallShield) {
			vel.Y *= -1
			pos.Y = maxY
		}

		if pos.Y > screenHeight+g.ball.Radius+10 {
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
				g.setCenterMessageTemp("-1 HP", colorOxidizedIron, 2)
			}
		}

		plRect := g.platform.Rect()

		side := collisionSideCircleRect(pos, g.ball.Radius, plRect)
		switch side {
		case Left:
			pos.X = plRect.X - g.ball.Radius - 1
			if vel.Y > 0 {
				vel.Y *= -1
			}
		case Right:
			pos.X = plRect.X + plRect.Width + g.ball.Radius + 1
			if vel.Y > 0 {
				vel.Y *= -1
			}
		case Top:
			pos.Y = plRect.Y - g.ball.Radius
			if vel.Y > 0 {
				vel.Y *= -1
			}
		case Bottom:
			pos.Y = plRect.Y + plRect.Height + g.ball.Radius
			if vel.Y < 0 {
				vel.Y *= -1
			}
		}

		if side != None {
			posOnPlatformNormalized := (pos.X - (g.platform.Pos.X + g.platform.Size.X/2)) / (g.platform.Size.X / 2) // -1 - max left, 1 - max right
			vel.X = posOnPlatformNormalized * 300
		}

		for _, br := range g.bricks {
			if br.HP <= 0 {
				continue
			}

			const depth = 0
			brRect := br.Rect()
			radiusForCol := g.ball.Radius - depth
			noDeflect := g.isBonusActive(BonusBallFire) || br.Type == BGlass

			side = collisionSideCircleRect(pos, radiusForCol, brRect)
			if !noDeflect {
				switch side {
				case Left:
					vel.X *= -1
					pos.X = brRect.X - radiusForCol
				case Right:
					vel.X *= -1
					pos.X = brRect.X + brRect.Width + radiusForCol
				case Top:
					pos.Y = brRect.Y - radiusForCol
					if vel.Y > 0 {
						vel.Y *= -1
					}
				case Bottom:
					pos.Y = brRect.Y + brRect.Height + radiusForCol
					if vel.Y < 0 {
						vel.Y *= -1
					}
				}
			}

			if side != None {
				damage := 1
				if g.isBonusActive(BonusBallFire) {
					damage = 5
				}

				g.hitBrick(br, damage)
			}
		}

		g.ball.Pos = pos
		g.ball.Velocity = vel
	}

	hadDestroyed := g.updateDestroyedBricks(dt)
	if hadDestroyed && g.noBricksLeft() {
		g.setState(StateChangeLevel)
	}

	g.updateCombo(dt)

	for _, br := range g.bricks {
		if br.HP > 0 {
			br.Update(dt)
		}
	}

	for i := len(g.fallingBonuses) - 1; i >= 0; i-- {
		bonus := g.fallingBonuses[i]

		bonus.Update(dt)

		if bonus.Pos.Y > screenHeight {
			g.fallingBonuses = slices.Delete(g.fallingBonuses, i, i+1)
			continue
		}

		if rl.CheckCollisionRecs(g.platform.Rect(), bonus.Rect()) {
			g.applyBonus(bonus)
			g.fallingBonuses = slices.Delete(g.fallingBonuses, i, i+1)
			continue
		}
	}

	g.updateActiveBonuses(dt)

	// update anims and timers
	for _, anim := range g.tempMessageAnimations {
		anim.UpdateSec(dt)
	}

	for _, anim := range g.explosionAnimations {
		anim.UpdateSec(dt)

		if !anim.IsExpFinished && anim.Progress() >= 0.5 {
			g.explosion(anim.Center, anim.ExpSize)
			anim.IsExpFinished = true
		}
	}

	g.explosionAnimations = slices.DeleteFunc(g.explosionAnimations, func(anim *ExplosionAnimation) bool {
		return anim.IsFinished()
	})

	if g.ballColorTimer != nil {
		g.ballColorTimer.UpdateSec(dt)

		// 1..0..1
		progress := 1 - 2*g.ballColorTimer.Progress()
		if progress < 0 {
			progress = -progress
		}

		g.ball.BorderColor = rl.ColorLerp(colorFireLight, colorFire4, progress)
	}

	if g.ballParticleTimer != nil {
		g.ballParticleTimer.UpdateSec(dt)
	}

	for _, anim := range g.ballParticleAnimations {
		anim.UpdateSec(dt)
	}

	g.ballParticleAnimations = slices.DeleteFunc(g.ballParticleAnimations, func(anim *BallParticleAnimation) bool {
		return anim.IsFinished()
	})
}

func (g *Game) handlePause(dt float32) {
	if rl.IsKeyPressed(pauseKey) {
		g.setState(StatePlay)
	}

	if debugMode && rl.IsKeyPressed(rl.KeyU) {
		g.ChangeLevel(0, true)
		g.setState(StatePlay)
	}
}

func (g *Game) handleWin(dt float32) {
	if rl.IsKeyPressed(rl.KeyR) {
		g.ChangeLevel(0, true)
		g.setState(StatePlay)
	}
}

func (g *Game) handleGameOver(dt float32) {
	if rl.IsKeyPressed(rl.KeyR) {
		g.ChangeLevel(0, true)
		g.setState(StatePlay)
	}
}

func (g *Game) handleChangeLevel(dt float32) {
	if g.changeLevelTimer == nil {
		if g.levelIdx+1 >= len(g.levels) {
			g.setState(StateWin)
		} else {
			g.changeLevelTimer = NewTimer(3)
		}
	} else {
		g.changeLevelTimer.UpdateSec(dt)

		nextLevelText := fmt.Sprintf("Next level in: %d", int(rl.Lerp(2.9, 0, g.changeLevelTimer.Progress())))
		g.setCenterMessage(nextLevelText, rl.Black)

		if g.changeLevelTimer.IsFinished() {
			g.changeLevelTimer = nil
			g.ChangeLevel(g.levelIdx+1, false)
			g.setState(StatePlay)
		}
	}

}

func (g *Game) startBallPos() rl.Vector2 {
	const ballBottomMargin = -1
	return rl.NewVector2(g.platform.Pos.X+g.platform.Size.X/2, g.platform.Pos.Y-g.ball.Radius-ballBottomMargin)
}

func (g *Game) setState(state State) {
	g.state = state
}

func (g *Game) hitBrick(br *Brick, damage int) {
	if br.Type == BUnbreakable && damage < br.HP {
		return
	}

	br.HP -= damage

	if br.Type == BMedium {
		if br.HP > 0 {
			br.Color = rl.ColorAlpha(br.Color, rl.Lerp(0.3, 1, float32(br.HP)/3))
		}
	}

	if br.HP <= 0 {
		g.destroyedBricks = append(g.destroyedBricks, br)
	}
}

func (g *Game) updateDestroyedBricks(dt float32) bool {
	hadDestroyed := len(g.destroyedBricks) > 0

	for _, br := range g.destroyedBricks {
		g.score += br.Score * g.comboMultiplier
		g.currentCombo++

		if br.Type == BBomb {
			g.explosionAnimations = append(g.explosionAnimations, NewExplosionAnimation(br.Center(), br.Size, 3, 3, 1.5))
			continue
		}

		if br.Type == BBonus {
			if len(br.BonusTypes) == 0 {
				continue
			}

			bonus := NewBonus(randElement(br.BonusTypes))
			bonus.Pos = rl.NewVector2(
				randFloat(br.Pos.X, br.Pos.X+br.Size.X-bonus.Size.X),
				randFloat(br.Pos.Y, br.Pos.Y+br.Size.Y),
			)

			g.fallingBonuses = append(g.fallingBonuses, bonus)
			continue
		}
	}

	g.destroyedBricks = nil

	return hadDestroyed
}

func (g *Game) updateCombo(dt float32) {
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

		g.comboTimer = NewTimer(resetInSec).OnFinish(func() {
			g.comboMultiplier = 1
		})
	}

	if g.comboTimer != nil {
		g.comboTimer.UpdateSec(dt)
	}
}

func (g *Game) noBricksLeft() bool {
	for _, br := range g.bricks {
		if br.HP > 0 && br.Type != BUnbreakable {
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
			g.hitBrick(br, 20)
		}
	}
}

func (g *Game) setCenterMessage(message string, color color.RGBA) {
	g.centerMessage = message
	g.centerMessageColor = color
}

func (g *Game) setCenterMessageTemp(message string, color color.RGBA, fadeSec float32) {
	if fadeSec <= 0 {
		return
	}

	g.tempMessageAnimations = append(g.tempMessageAnimations, &TempMessageAnimation{
		Timer:   NewTimer(fadeSec),
		Message: message,
		Color:   color,
	})
}

func (g *Game) isBonusActive(t BonusType) bool {
	for _, bView := range g.activeBonuses {
		if bView.Bonus.Type == t {
			return true
		}
	}

	return false
}

func (g *Game) applyBonus(bonus *Bonus) {
	g.setCenterMessageTemp(bonus.Name, bonus.BorderColor(), 3)

	switch bonus.Type {
	case BonusHpPlus:
		g.hp++
	case BonusHpMinus:
		g.hp--
	case BonusBallFire:
		g.activeBonuses = append(g.activeBonuses, NewBonusView(bonus))

		const (
			spawnPeriod   = 1.0 / 60 * 3
			particleCount = 5
		)

		g.ballColorTimer = NewTimer(3).Infinite()
		g.ballParticleTimer = NewTimer(spawnPeriod).Infinite().OnFinish(func() {
			for range particleCount {
				center := g.ball.Pos

				dx := g.ball.Radius * randFloat(-1, 1)
				dy := g.ball.Radius * randFloat(-1, 1)
				center.X += dx
				center.Y += dy
				pColor := randElementWeighted(colorsFire, 55, 25, 15, 5)

				g.ballParticleAnimations = append(g.ballParticleAnimations, &BallParticleAnimation{
					Timer:  NewTimer(0.5),
					Center: center,
					Color:  pColor,
				})
			}
		})
	case BonusBallSmall:
		if g.ball.Radius < 5 {
			return
		}

		g.activeBonuses = append(g.activeBonuses, NewBonusView(bonus))
		g.ball.Radius -= 2
	case BonusBallBig:
		g.activeBonuses = append(g.activeBonuses, NewBonusView(bonus))
		g.ball.Radius += 2
	default:
		if bonus.DurationSec <= 0 {
			return
		}

		g.activeBonuses = append(g.activeBonuses, NewBonusView(bonus))
	}
}

func (g *Game) updateActiveBonuses(dt float32) {
	for _, bView := range g.activeBonuses {
		bView.Update(dt)

		if bView.Timer.IsFinished() {
			switch bView.Bonus.Type {
			case BonusBallFire:
				g.ball.BorderColor = rl.Black
				g.ballColorTimer = nil
				g.ballParticleTimer = nil
			case BonusBallSmall:
				g.ball.Radius += 2
			case BonusBallBig:
				g.ball.Radius -= 2
			}
		}
	}

	g.activeBonuses = slices.DeleteFunc(g.activeBonuses, func(bView *BonusView) bool {
		return bView.Timer.IsFinished()
	})
}
