package main

import (
	"fmt"

	rl "github.com/gen2brain/raylib-go/raylib"
)

const (
	levelFontSize = 18
	hpFontSize    = 18
	fontSize      = 18
)

func (g *Game) Draw() {
	rl.BeginDrawing()
	rl.ClearBackground(rl.White)

	// from bottom layer to top

	for _, br := range g.bricks {
		if br.HP > 0 {
			br.Draw()
		}
	}

	for _, bonus := range g.fallingBonuses {
		bonus.Draw()
	}

	for _, bl := range g.bullets {
		bl.Draw()
	}

	g.platform.Draw(g.isBonusActive(BonusBallMagnet), g.isBonusActive(BonusPlatformGun))

	for _, anim := range g.ballParticleAnimations {
		if anim.IsFinished() {
			continue
		}

		rl.DrawCircleV(anim.Center, rl.Lerp(5, 2, anim.Progress()), anim.Color)
	}

	g.ball.Draw()

	for _, anim := range g.explosionAnimations {
		if anim.IsFinished() {
			continue
		}

		progress := anim.Progress()
		rl.DrawCircleV(anim.Center, rl.Lerp(10, anim.Radius, progress), rl.ColorAlpha(rl.ColorLerp(colorGoldenOrange, colorOxidizedIron, progress), 0.5))
	}

	if g.isBonusActive(BonusBallShield) {
		rl.DrawRectangleGradientV(0, screenHeight-15, screenWidth, 15, rl.Fade(rl.DarkGreen, 0.2), rl.DarkGreen)
	}

	g.drawTopBar()
	g.drawCenterMessage()

	switch g.state {
	case StateGameOver:
		g.drawModalWindow("GAME OVER", []string{fmt.Sprintf("Score: %d", g.score), "R - restart", "A/<- - move left", "D/-> - move right", "Space - action"})
	case StateWin:
		g.drawModalWindow("YOU WIN", []string{fmt.Sprintf("Score: %d", g.score), "R - restart", "A/<- - move left", "D/-> - move right", "Space - action"})
	case StatePause:
		g.drawModalWindow("PAUSE", []string{"Esc - resume", "A/<- - move left", "D/-> - move right", "Space - action"})
	}

	//if debugMode {
	//	mousePos := rl.GetMousePosition()
	//	rl.DrawText(fmt.Sprintf("mouse X: %d Y: %d", int(mousePos.X), int(mousePos.Y)), 50, 200, 20, rl.DarkGreen)
	//}

	rl.EndDrawing()
}

func (g *Game) drawTopBar() {
	rl.DrawRectangle(0, 0, screenWidth, topBarHeight, rl.Gray)

	// left text
	const leftTextMargin = 8
	leftTextX := 10.0
	leftTextY := topBarHeight/2.0 - leftTextMargin/2.0 - levelFontSize

	levelText := fmt.Sprintf("Level %d: %s", g.levelIdx+1, g.levels[g.levelIdx].Name())
	rl.DrawText(levelText, int32(leftTextX), int32(leftTextY), levelFontSize, rl.Black)

	leftTextY += levelFontSize + leftTextMargin
	rl.DrawText(fmt.Sprintf("Score (x%d) %d", g.comboMultiplier, g.scoreOnDisplay), int32(leftTextX), int32(leftTextY), levelFontSize, rl.Black)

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

func (g *Game) drawCenterMessage() {
	posY := float32(screenHeight/2 - fontSize/2)
	const maxDtY = 60

	// the animations cleared only between levels
	for _, anim := range g.tempMessageAnimations {
		if anim.IsFinished() {
			continue
		}

		msgTextWidth := rl.MeasureText(anim.Message, fontSize)
		progress := anim.Progress()
		rl.DrawText(anim.Message, screenWidth/2-msgTextWidth/2, int32(posY+maxDtY*easeOutQuad(progress)), fontSize, rl.Fade(anim.Color, 1-progress))
	}

	if g.centerMessage != "" {
		msgTextWidth := rl.MeasureText(g.centerMessage, fontSize)
		rl.DrawText(g.centerMessage, screenWidth/2-msgTextWidth/2, screenHeight/2-fontSize/2, fontSize, g.centerMessageColor)
	}
}
