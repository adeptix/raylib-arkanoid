package main

import (
	"fmt"
	"image/color"
	"slices"

	rl "github.com/gen2brain/raylib-go/raylib"
)

type State int

const (
	StatePlay State = iota
	StateGameOver
	StateWin
	StateChangeLevel
	StatePause
)

const ballBottomMargin = 1

type Game struct {
	state           State
	levelIdx        int
	levels          []Level
	hp              int
	score           int
	scoreOnDisplay  int
	comboMultiplier int
	currentCombo    int
	ball            *Ball
	platform        *Platform
	onPlatform      bool
	ballRelativePos rl.Vector2
	bricks          []*Brick
	destroyedBricks []*Brick
	fallingBonuses  []*Bonus
	activeBonuses   []*BonusView
	bullets         []*Bullet

	centerMessage         string
	centerMessageColor    color.RGBA
	tempMessageAnimations []*TempMessageAnimation

	explosionAnimations    []*ExplosionAnimation
	ballColorTimer         *Timer
	ballParticleTimer      *Timer
	ballParticleAnimations []*BallParticleAnimation
	changeLevelTimer       *Timer
	comboTimer             *Timer
	gunDelayTimer          *Timer

	knockBrickSound    *MultiSound
	knockPlatformSound *MultiSound
	gunShotSound       *MultiSound
	loseHPSound        *MultiSound
	gameOverSound      *MultiSound
	nextLevelSound     *MultiSound
	applyBonusSound    *MultiSound
	explosionSound     *MultiSound
	knockFireball      *MultiSound
}

type Level interface {
	Name() string
	Bricks() []*Brick
}

// NewGame initialized game and assets.
// rl.InitWindow is required
func NewGame() *Game {
	g := &Game{
		ball:          NewBall(),
		platform:      NewPlatform(),
		gunDelayTimer: NewTimer(0.5),

		levels: []Level{
			&LevelQuickStart{},
			&LevelBarricade{},
			&LevelChainReaction{},
			&LevelTreasure{},
			&LevelShootingRange{},
		},
	}

	InitBonuses()
	g.LoadSounds()

	g.ChangeLevel(g.levelIdx, true)
	g.setState(StatePlay)

	return g
}

func (g *Game) LoadSounds() {
	g.knockBrickSound = LoadMultiSound("knock_brick.mp3", 3)
	g.knockPlatformSound = LoadMultiSound("knock_platform.mp3", 3)
	g.gunShotSound = LoadMultiSound("gun_shot.mp3", 1)
	g.loseHPSound = LoadMultiSound("lose_hp.mp3", 1)
	g.gameOverSound = LoadMultiSound("game_over.mp3", 1)
	g.nextLevelSound = LoadMultiSound("next_level.mp3", 1)
	g.applyBonusSound = LoadMultiSound("apply_bonus.mp3", 1)
	g.explosionSound = LoadMultiSound("explosion.mp3", 3, 0.5)
	g.knockFireball = LoadMultiSound("knock_fireball.mp3", 3)
}

func (g *Game) UnloadAssets() {
	for _, bTemplate := range typeToBonus {
		rl.UnloadTexture(bTemplate.Texture)
	}

	UnloadMultiSound(g.knockBrickSound)
	UnloadMultiSound(g.knockPlatformSound)
	UnloadMultiSound(g.gunShotSound)
	UnloadMultiSound(g.loseHPSound)
	UnloadMultiSound(g.gameOverSound)
	UnloadMultiSound(g.nextLevelSound)
	UnloadMultiSound(g.applyBonusSound)
	UnloadMultiSound(g.explosionSound)
	UnloadMultiSound(g.knockFireball)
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
	g.bullets = nil

	g.explosionAnimations = nil
	g.ballParticleTimer = nil
	g.ballParticleAnimations = nil
	g.ballColorTimer = nil
	g.changeLevelTimer = nil
	g.platform.Reset()
	g.ball.BorderColor = rl.Black
	g.ball.ResetRadius()
	g.resetBallPosition()
	g.ball.Velocity = rl.Vector2{}

	if resetHPAndScore {
		g.hp = 3
		g.score = 0
		g.scoreOnDisplay = 0
	}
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
		g.ball.Pos = rl.NewVector2(g.platform.Pos.X+g.ballRelativePos.X, g.platform.Pos.Y+g.ballRelativePos.Y)

		if rl.IsKeyPressed(rl.KeySpace) {
			g.onPlatform = false
			g.ball.Velocity.Y = -300
		}
	} else {
		g.ball.Update(dt)

		vel := g.ball.Velocity
		pos := g.ball.Pos

		minX := g.ball.Radius
		maxX := screenWidth - g.ball.Radius
		minY := topBarHeight + g.ball.Radius
		maxY := screenHeight - g.ball.Radius
		isCollided := false

		// walls
		if pos.X < minX {
			vel.X *= -1
			pos.X = minX
			isCollided = true
		} else if pos.X > maxX {
			vel.X *= -1
			pos.X = maxX
			isCollided = true
		}

		if pos.Y < minY {
			vel.Y *= -1
			pos.Y = minY
			isCollided = true
		} else if pos.Y > maxY && g.isBonusActive(BonusBallShield) {
			vel.Y *= -1
			pos.Y = maxY
			isCollided = true
		}

		if pos.Y > screenHeight+g.ball.Radius+10 {
			if g.hp <= 1 {
				g.hp--
				vel = rl.Vector2{}
				g.setState(StateGameOver)
				PlayMultiSound(g.gameOverSound)
			} else {
				g.hp--
				g.comboMultiplier = 1
				g.currentCombo = 0
				vel = rl.Vector2{}
				g.resetBallPosition()
				g.setCenterMessageTemp("-1 HP", colorOxidizedIron, 2)
				PlayMultiSound(g.loseHPSound)
			}
		}

		// platform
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

			if g.isBonusActive(BonusBallMagnet) {
				g.onPlatform = true
				g.ballRelativePos = rl.NewVector2(pos.X-g.platform.Pos.X, -g.ball.Radius-ballBottomMargin)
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
			isCollided = true
		}

		if isCollided {
			PlayMultiSound(g.knockPlatformSound)
		}

		// bricks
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
				if g.isBonusActive(BonusBallFire) {
					g.hitBrick(br, 5, true, true)
				} else {
					g.hitBrick(br, 1, true, false)
				}
			}
		}

		g.ball.Pos = pos
		g.ball.Velocity = vel
	}

	hadDestroyed := g.updateDestroyedBricks(dt)
	if hadDestroyed && g.noBricksLeft() {
		g.setState(StateChangeLevel)
		PlayMultiSound(g.nextLevelSound)
	}

	g.updateCombo(dt)
	g.updateScoreOnDisplay(dt)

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

	for i := len(g.bullets) - 1; i >= 0; i-- {
		bullet := g.bullets[i]

		bullet.Update(dt)

		if bullet.Pos.Y < -10 {
			g.bullets = slices.Delete(g.bullets, i, i+1)
			continue
		}

		for _, br := range g.bricks {
			if br.HP <= 0 {
				continue
			}

			if rl.CheckCollisionCircleRec(bullet.Pos, bullet.Radius, br.Rect()) {
				g.hitBrick(br, 1, true, false)
				g.bullets = slices.Delete(g.bullets, i, i+1)
				break
			}
		}
	}

	if g.isBonusActive(BonusPlatformGun) && rl.IsKeyPressed(rl.KeySpace) {
		if g.gunDelayTimer.IsFinished() {
			for _, spawnPt := range g.platform.GetBulletSpawnPoints() {
				g.bullets = append(g.bullets, &Bullet{
					Pos:    spawnPt,
					Color:  randElement(colorsFire),
					Radius: 4,
				})
			}

			PlayMultiSound(g.gunShotSound)

			g.gunDelayTimer.Restart()
		}
	}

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

	if g.gunDelayTimer != nil {
		g.gunDelayTimer.UpdateSec(dt)
	}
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

	g.updateScoreOnDisplay(dt)
}

func (g *Game) handleGameOver(dt float32) {
	if rl.IsKeyPressed(rl.KeyR) {
		g.ChangeLevel(0, true)
		g.setState(StatePlay)
	}

	g.updateScoreOnDisplay(dt)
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

	g.updateScoreOnDisplay(dt)
}

func (g *Game) resetBallPosition() {
	g.onPlatform = true
	g.ballRelativePos = rl.NewVector2(g.platform.Size.X/2, -g.ball.Radius-ballBottomMargin)
}

func (g *Game) setState(state State) {
	g.state = state
}

func (g *Game) hitBrick(br *Brick, damage int, byCollision bool, byFireball bool) {
	if byCollision {
		if byFireball {
			PlayMultiSound(g.knockFireball)
		} else {
			PlayMultiSound(g.knockBrickSound)
		}
	}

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
			PlayMultiSound(g.explosionSound)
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

func (g *Game) updateScoreOnDisplay(dt float32) {
	const minStep = 2

	diff := g.score - g.scoreOnDisplay
	if diff <= 0 {
		return
	}

	g.scoreOnDisplay += min(diff, minStep*(diff/50+1))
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
			g.hitBrick(br, 20, false, false)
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
	PlayMultiSound(g.applyBonusSound)

	if bonus.Type == BonusHpPlus {
		g.hp++
		return
	}

	if bonus.Type == BonusHpMinus {
		g.hp--
		return
	}

	isNew := g.addOrRestartBonus(bonus)
	if !isNew {
		return
	}

	switch bonus.Type {
	case BonusBallBig:
		g.ball.Radius += 3
	case BonusBallSmall:
		g.ball.Radius -= 3
	case BonusBallFire:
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
	case BonusPlatformFast:
		g.platform.Velocity.X += 100
	case BonusPlatformSlow:
		g.platform.Velocity.X -= 100
	}
}

func (g *Game) addOrRestartBonus(bonus *Bonus) (isNew bool) {
	for _, bView := range g.activeBonuses {
		if bView.Bonus.Type == bonus.Type {
			bView.Timer.Restart()
			return false
		}
	}

	g.activeBonuses = append(g.activeBonuses, NewBonusView(bonus))
	return true
}

func (g *Game) updateActiveBonuses(dt float32) {
	for _, bView := range g.activeBonuses {
		bView.Update(dt)

		if bView.Timer.IsFinished() {
			switch bView.Bonus.Type {
			case BonusBallBig:
				g.ball.Radius -= 3
			case BonusBallSmall:
				g.ball.Radius += 3
			case BonusBallFire:
				g.ball.BorderColor = rl.Black
				g.ballColorTimer = nil
				g.ballParticleTimer = nil
			case BonusPlatformFast:
				g.platform.Velocity.X -= 100
			case BonusPlatformSlow:
				g.platform.Velocity.X += 100
			}
		}
	}

	g.activeBonuses = slices.DeleteFunc(g.activeBonuses, func(bView *BonusView) bool {
		return bView.Timer.IsFinished()
	})
}
