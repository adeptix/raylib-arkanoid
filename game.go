package main

import (
	"fmt"
	"image/color"
	"math/rand"
	"slices"

	rl "github.com/gen2brain/raylib-go/raylib"
)

// todo:
// - sounds
// - levels

// туду фиксы
// мерцание у fireball
// коллизия с bricks (шар ставится в чуть смещенную позицию)
// оформление bonus (добавить round angle)
// оформление bonus view (progress rectangle)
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

	centerMessage      string
	centerMessageColor color.RGBA
	tempCenterMessages []*Animation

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

// rl.InitWindow is required
func NewGame(levels []Level) *Game {
	LoadBonuses()

	g := &Game{
		ball:     NewBall(),
		platform: NewPlatform(),
		levels:   levels,
	}

	g.ChangeLevel(g.levelIdx, true)
	g.setState(StatePlay)

	return g
}

func (g *Game) ChangeLevel(levelIdx int, resetHPAndScore bool) {
	g.levelIdx = levelIdx
	g.bricks = g.levels[levelIdx].Bricks()

	for _, br := range g.bricks {
		br.Pos.Y += topBarHeight // shift all bricks down
	}

	g.centerMessage = ""
	g.centerMessageColor = color.RGBA{}
	g.tempCenterMessages = nil
	g.comboMultiplier = 1
	g.currentCombo = 0
	g.comboWait = nil
	g.destroyedBricks = nil
	g.fallingBonuses = nil
	g.activeBonuses = nil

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

func (g *Game) Update(dt float32) {
	rl.ClearBackground(rl.White)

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
	g.platform.Update(dt)
	g.platform.Draw()
	onPlatform := g.onPlatform

	if onPlatform {
		g.ball.Pos = g.startBallPos() //todo: sticky ef

		if rl.IsKeyPressed(rl.KeySpace) {
			g.onPlatform = false
			g.ball.Velocity.Y = 300
		}
	}

	if rl.IsKeyPressed(pauseKey) {
		g.setState(StatePause)
	}

	if !onPlatform {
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
			pos.X = plRect.X - g.ball.Radius
		case Right:
			pos.X = plRect.X + plRect.Width + g.ball.Radius
		case Top:
			pos.Y = plRect.Y - g.ball.Radius
		case Bottom:
			pos.Y = plRect.Y + plRect.Height + g.ball.Radius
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
					vel.Y *= -1
					pos.Y = brRect.Y - radiusForCol
				case Bottom:
					vel.Y *= -1
					pos.Y = brRect.Y + brRect.Height + radiusForCol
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

	hadDestroyed := g.processDestroyedBricks(dt)
	if hadDestroyed && g.noBricksLeft() {
		g.setState(StateChangeLevel)
	}

	g.processCombo(dt)

	g.runBallAnimations(dt)

	for _, br := range g.bricks {
		if br.HP > 0 {
			br.Draw()
			br.Update(dt)
		}
	}

	var newFallingBonuses []*Bonus
	for _, bonus := range g.fallingBonuses {
		bonus.Draw()
		bonus.Update(dt)

		if bonus.Pos.Y > screenHeight {
			continue
		}

		if rl.CheckCollisionRecs(g.platform.Rect(), bonus.Rect()) {
			g.applyBonus(bonus)
			continue
		}

		newFallingBonuses = append(newFallingBonuses, bonus)
	}
	g.fallingBonuses = newFallingBonuses

	g.runBombAnimations(dt)

	g.ball.Draw()

	g.drawTopBar(dt)
	g.drawCenterMessage(dt)
	g.processBonuses(dt)
}

func (g *Game) handlePause(dt float32) {
	//normDt := dt
	dt = 0

	g.platform.Draw()

	g.runBallAnimations(dt)

	for _, br := range g.bricks {
		if br.HP > 0 {
			br.Draw()
			br.Update(dt)
		}
	}

	for _, bonus := range g.fallingBonuses {
		bonus.Draw()
	}

	// anims
	g.runBombAnimations(dt)

	g.ball.Draw()

	g.drawTopBar(dt)
	g.drawCenterMessage(dt)
	g.drawModalWindow("PAUSE", []string{"Esc - resume", "A/<- - move left", "D/-> - move right", "Space - action"})

	if rl.IsKeyPressed(pauseKey) {
		g.setState(StatePlay)
	}

	if debugMode && rl.IsKeyPressed(rl.KeyU) {
		g.ChangeLevel(0, true)
		g.setState(StatePlay)
	}

	g.processBonuses(dt)
}

func (g *Game) handleWin(dt float32) {
	g.platform.Draw()

	g.runBallAnimations(dt)

	for _, br := range g.bricks {
		if br.HP > 0 {
			br.Draw()
			br.Update(dt)
		}
	}

	// anims
	g.runBombAnimations(dt)

	g.ball.Draw()

	g.drawTopBar(dt)
	//g.drawCenterMessage(dt)
	g.drawModalWindow("YOU WIN", []string{fmt.Sprintf("Score: %d", g.score), "R - restart", "A/<- - move left", "D/-> - move right", "Space - action"})

	if rl.IsKeyPressed(rl.KeyR) {
		g.ChangeLevel(0, true)
		g.setState(StatePlay)
	}

	g.processBonuses(dt)
}

func (g *Game) handleGameOver(dt float32) {
	g.platform.Draw()

	g.runBallAnimations(dt)

	for _, br := range g.bricks {
		if br.HP > 0 {
			br.Draw()
			br.Update(dt)
		}
	}

	// anims
	g.runBombAnimations(dt)

	g.ball.Draw()

	g.drawTopBar(dt)
	//g.drawCenterMessage(dt)
	g.drawModalWindow("GAME OVER", []string{fmt.Sprintf("Score: %d", g.score), "R - restart", "A/<- - move left", "D/-> - move right", "Space - action"})

	if rl.IsKeyPressed(rl.KeyR) {
		g.ChangeLevel(0, true)
		g.setState(StatePlay)
	}

	g.processBonuses(dt)
}

func (g *Game) handleChangeLevel(dt float32) {
	if g.changeLevelWait == nil {
		if g.levelIdx+1 >= len(g.levels) {
			g.setState(StateWin)
		} else {
			g.changeLevelWait = NewAnimation(func(dt float32, progress float32) {
				nextLevelText := fmt.Sprintf("Next level in: %d", int(rl.Lerp(2.9, 0, progress)))
				g.setCenterMessage(nextLevelText, rl.Black)
			}, 3).OnFinish(func() {
				g.ChangeLevel(g.levelIdx+1, false)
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
	g.processBonuses(dt)
}

func (g *Game) startBallPos() rl.Vector2 {
	const ballBottomMargin = -1
	return rl.NewVector2(g.platform.Pos.X+g.platform.Size.X/2, g.platform.Pos.Y-g.ball.Radius-ballBottomMargin)
}

func (g *Game) setState(state State) {
	g.state = state
}

func (g *Game) hitBrick(br *Brick, damage int) {
	br.Hit(damage)

	if br.HP <= 0 {
		g.destroyedBricks = append(g.destroyedBricks, br)
	}
}

func (g *Game) processDestroyedBricks(dt float32) bool {
	hadDestroyed := len(g.destroyedBricks) > 0

	for _, br := range g.destroyedBricks {
		g.score += br.Score * g.comboMultiplier
		g.currentCombo++

		if br.Type == BBomb {
			expCenter := br.Center()
			expSize := rl.Vector2Scale(br.Size, 3*0.8)

			waitAnim := NewAnimation(nil, 0.75).OnFinish(func() {
				g.explosion(expCenter, expSize)
			})

			expAnim := NewAnimation(func(dt float32, progress float32) {
				rl.DrawCircleV(expCenter, rl.Lerp(10, expSize.X/2.5, progress), rl.ColorAlpha(rl.ColorLerp(colorGoldenOrange, colorOxidizedIron, rl.Lerp(0, 1, progress)), 0.5))
			}, 1.5)

			g.bombAnimations = append(g.bombAnimations, waitAnim, expAnim)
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
			g.hitBrick(br, 20)
		}
	}
}

const (
	levelFontSize = 18
	hpFontSize    = 18
	fontSize      = 18
)

func (g *Game) drawTopBar(dt float32) {
	rl.DrawRectangle(0, 0, screenWidth, topBarHeight, rl.Gray)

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

	hpPos := rl.NewVector2(screenWidth-hpMarginRight-hpIconBallR, topBarHeight/2)
	rl.DrawCircleV(hpPos, hpIconBallR, rl.Black)
	rl.DrawCircleV(hpPos, hpIconBallR*0.6, rl.RayWhite)

	hpPos.X = hpPos.X - hpIconBallR - 10

	hpText := fmt.Sprintf("%d", g.hp)
	hpTextWidth := rl.MeasureText(hpText, hpFontSize)

	rl.DrawText(hpText, int32(hpPos.X)-hpTextWidth, topBarHeight/2-levelFontSize/2, levelFontSize, rl.Black)

	// bonuses
	const (
		bonusPanelMarginRight = 20
		bonusPanelGap         = 10
	)

	bonusPanelPosX := float32(int32(hpPos.X) - hpTextWidth - bonusPanelMarginRight)

	for _, bView := range g.activeBonuses {
		bView.Pos.X = bonusPanelPosX - bView.Size.X
		bView.Pos.Y = topBarHeight/2 - bView.Size.Y/2

		bonusPanelPosX -= bView.Size.X + bonusPanelGap

		bView.Draw()
	}
}

func (g *Game) drawModalWindow(title string, textLines []string) {
	const (
		modalW = screenWidth / 2
		modalH = screenHeight / 2
	)

	rl.DrawRectangle(0, 0, screenWidth, screenHeight, rl.GetColor(0x18181844))

	modalRec := rl.NewRectangle(screenWidth/2-modalW/2, screenHeight/2-modalH/2, modalW, modalH)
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
	for _, tempMessageAnim := range g.tempCenterMessages {
		tempMessageAnim.Run(dt)
	}

	if g.centerMessage != "" {
		msgTextWidth := rl.MeasureText(g.centerMessage, fontSize)
		rl.DrawText(g.centerMessage, screenWidth/2-msgTextWidth/2, screenHeight/2-fontSize/2, fontSize, g.centerMessageColor)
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

	msgTextWidth := rl.MeasureText(message, fontSize)
	posY := float32(screenHeight/2 - fontSize/2)
	const maxDtY = 60

	// the animations cleared between levels
	g.tempCenterMessages = append(g.tempCenterMessages, NewAnimation(func(dt float32, progress float32) {
		rl.DrawText(message, screenWidth/2-msgTextWidth/2, int32(posY+maxDtY*easeOutQuad(progress)), fontSize, rl.Fade(color, 1-progress))
	}, fadeSec))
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

	if g.isBonusActive(BonusBallFire) {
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
	default:
		if bonus.DurationSec > 0 {
			g.activeBonuses = append(g.activeBonuses, NewBonusView(bonus))
		}
	}
}

func (g *Game) processBonuses(dt float32) {
	for _, bView := range g.activeBonuses {
		bView.Update(dt)
	}

	g.activeBonuses = slices.DeleteFunc(g.activeBonuses, func(bView *BonusView) bool {
		return bView.Wait.IsFinished()
	})
}

func easeOutQuad(x float32) float32 {
	return 1 - (1-x)*(1-x)
}

func easeInOutCubic(x float32) float32 {
	if x < 0.5 {
		return 4 * x * x * x
	} else {
		return 1 - (-2*x+2)*(-2*x+2)*(-2*x+2)/2
	}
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
