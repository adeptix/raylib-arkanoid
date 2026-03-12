package main

import (
	rl "github.com/gen2brain/raylib-go/raylib"
)

type BrickType int

const (
	BGlass BrickType = iota
	BNormal
	BNormal2
	BNormal3
	BMedium
	BBomb
	BBonus
	BUnbreakable
)

const thickness = 6 // px

type Brick struct {
	Type             BrickType
	Pos              rl.Vector2
	Size             rl.Vector2
	Color            rl.Color
	HP               int
	Score            int
	Text             string
	TextColor        rl.Color
	TextOutlineColor rl.Color
	Timer            *Timer
	BonusTypes       []BonusType
}

var typeToBrick = map[BrickType]Brick{
	BGlass:       {Type: BGlass, Color: colorVanillaCustard, HP: 1, Score: 10},
	BNormal:      {Type: BNormal, Color: colorPearlAqua, HP: 1, Score: 20},
	BNormal2:     {Type: BNormal2, Color: colorDarkCyan, HP: 1, Score: 20},
	BNormal3:     {Type: BNormal3, Color: colorDarkTeal, HP: 1, Score: 20},
	BMedium:      {Type: BMedium, Color: colorBrownRed, HP: 3, Score: 100},
	BBomb:        {Type: BBomb, Color: colorVanillaCustard, HP: 1, Score: 200},
	BBonus:       {Type: BBonus, Color: colorVanillaCustard, Text: "?", TextColor: colorGoldenOrange, TextOutlineColor: colorBurntCaramel, HP: 1, Score: 200},
	BUnbreakable: {Type: BUnbreakable, Color: colorInkBlack, HP: 5, Score: 500},
}

func NewBrick(t BrickType) *Brick {
	bCopy, ok := typeToBrick[t]
	if !ok {
		panic("invalid brick type")
	}

	b := &bCopy

	if t == BBomb {
		b.Timer = NewTimer(3).Infinite()
	}

	return b
}

func NewBrickEx(t BrickType, w, h float32, bonusTypes []BonusType) *Brick {
	b := NewBrick(t)
	b.Size = rl.NewVector2(w, h)
	b.BonusTypes = bonusTypes

	return b
}

func (b *Brick) Update(dt float32) {
	if b.Timer != nil {
		b.Timer.UpdateSec(dt)
	}
}

func (b *Brick) Draw() {
	colorLight := rl.ColorBrightness(b.Color, 0.1)
	colorDark := rl.ColorBrightness(b.Color, -0.1)

	rectLight := b.Rect()
	rectDark := rl.NewRectangle(rectLight.X+thickness, rectLight.Y+thickness, rectLight.Width-thickness, rectLight.Height-thickness)
	rect := rl.NewRectangle(rectLight.X+thickness, rectLight.Y+thickness, rectLight.Width-2*thickness, rectLight.Height-2*thickness)

	rl.DrawRectangleRec(rectLight, colorLight)
	rl.DrawRectangleRec(rectDark, colorDark)

	_, p2, p3, _ := rectToPoints(rectLight)
	_, p22, p23, _ := rectToPoints(rectDark)
	_, p32, p33, _ := rectToPoints(rect)
	rl.DrawTriangle(p2, p32, p22, colorDark)
	rl.DrawTriangle(p33, p3, p23, colorDark)

	if b.Type == BBomb && b.Timer != nil {
		// 1..0..1
		progress := 1 - 2*b.Timer.Progress()
		if progress < 0 {
			progress = -progress
		}
		rl.DrawRectangleRec(rect, rl.ColorLerp(colorOxidizedIron, colorGoldenOrange, progress))
	} else {
		rl.DrawRectangleRec(rect, b.Color)
	}

	if b.Text != "" {
		const (
			brickFontSize = 22
			outlineX      = 1
			outlineY      = 1
		)

		posX := b.Pos.X + b.Size.X/2 - float32(rl.MeasureText(b.Text, brickFontSize))/2
		posY := b.Pos.Y + b.Size.Y/2 - brickFontSize/2

		if b.TextOutlineColor.A > 0 {
			rl.DrawText(b.Text, int32(posX+outlineX), int32(posY+outlineY), brickFontSize, b.TextOutlineColor)
		}

		rl.DrawText(b.Text, int32(posX), int32(posY), brickFontSize, b.TextColor)
	}
}

func rectToPoints(rect rl.Rectangle) (p1 rl.Vector2, p2 rl.Vector2, p3 rl.Vector2, p4 rl.Vector2) {
	// 1---------2
	// |         |
	// 3---------4
	p1 = rl.Vector2{X: rect.X, Y: rect.Y}
	p2 = rl.Vector2{X: rect.X + rect.Width, Y: rect.Y}
	p3 = rl.Vector2{X: rect.X, Y: rect.Y + rect.Height}
	p4 = rl.Vector2{X: rect.X + rect.Width, Y: rect.Y + rect.Height}
	return
}

func (b *Brick) Rect() rl.Rectangle {
	return rl.NewRectangle(b.Pos.X, b.Pos.Y, b.Size.X, b.Size.Y)
}

func (b *Brick) Center() rl.Vector2 {
	return rl.NewVector2(b.Pos.X+b.Size.X/2, b.Pos.Y+b.Size.Y/2)
}
