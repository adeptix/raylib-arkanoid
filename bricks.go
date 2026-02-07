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
	FrontColor       rl.Color
	Text             string
	TextColor        rl.Color
	TextOutlineColor rl.Color
	Animation        *Animation
	BonusTypes       []BonusType
}

var typeToBrick = map[BrickType]Brick{
	BGlass:       {Type: BGlass, Color: colorVanillaCustard, HP: 1, Score: 10},
	BNormal:      {Type: BNormal, Color: colorPearlAqua, HP: 1, Score: 20},
	BNormal2:     {Type: BNormal2, Color: colorDarkCyan, HP: 1, Score: 20},
	BNormal3:     {Type: BNormal3, Color: colorDarkTeal, HP: 1, Score: 20},
	BMedium:      {Type: BMedium, Color: colorBrownRed, HP: 3, Score: 100},
	BBomb:        {Type: BBomb, Color: colorVanillaCustard, FrontColor: colorOxidizedIron, HP: 1, Score: 200},
	BBonus:       {Type: BBonus, Color: colorVanillaCustard, Text: "?", TextColor: colorGoldenOrange, TextOutlineColor: colorBurntCaramel, HP: 1, Score: 200},
	BUnbreakable: {Type: BUnbreakable, Color: colorInkBlack, HP: 5, Score: 500},
}

func NewBrick(t BrickType) *Brick {
	bCopy, ok := typeToBrick[t]
	if !ok {
		panic("invalid brick type")
	}

	b := &bCopy

	switch t {
	case BBomb:
		b.Animation = NewAnimation(func(dt float32, progress float32) {
			progress = progress*2 - 1

			if progress < 0 {
				progress = -progress
			}

			b.FrontColor = rl.ColorLerp(colorOxidizedIron, colorGoldenOrange, progress)
		}, 3).OnFinish(func() {
			b.Animation.Restart()
		})
	}

	return b
}

func (b *Brick) Update(dt float32) {
	if b.Animation != nil {
		b.Animation.Run(dt)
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

	if b.FrontColor.A > 0 {
		rl.DrawRectangleRec(rect, b.FrontColor)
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

func (b *Brick) Hit(damage int) {
	if b.Type == BUnbreakable && damage < b.HP {
		return
	}

	if b.Type == BMedium {
		hp := b.HP - damage
		if hp > 0 {
			b.Color = rl.ColorAlpha(b.Color, rl.Lerp(0.3, 1, float32(hp)/3))
		}
	}

	b.HP -= damage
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

// level builders

func BuildBrickLine(
	brickTypes []BrickType,
	brickWidth float32, brickHeight float32,
	startPos rl.Vector2,
	marginX float32,
	alignment string,
) []*Brick {
	result := make([]*Brick, 0, len(brickTypes))
	tableWidth := float32(screenWidth)
	currentTableWidth := float32(0)
	sumBrickWidth := float32(0)
	if alignment != "right" && alignment != "left" && alignment != "center" {
		alignment = "center"
	}

	for j := 0; j < len(brickTypes); j++ {
		b := NewBrick(brickTypes[j])
		b.Size = rl.NewVector2(brickWidth, brickHeight)

		currentTableWidth += b.Size.X
		if j < len(brickTypes)-1 {
			currentTableWidth += marginX
		}

		if currentTableWidth > tableWidth {
			currentTableWidth = tableWidth
			break
		}

		result = append(result, b)
		sumBrickWidth += b.Size.X
	}

	marginsCount := len(result)
	if alignment == "center" {
		marginsCount++
	}

	finalMarginX := (tableWidth - sumBrickWidth) / float32(marginsCount)

	for i, b := range result {
		if i > 0 || alignment == "center" || alignment == "right" {
			startPos.X += finalMarginX
		}

		b.Pos = startPos
		startPos.X += b.Size.X
	}

	return result
}

// commands - BrickType or *Brick or CmdX, CmdY, CmdXY, CmdNewLine

func BuildWithCommands(defaultSize rl.Vector2, commands ...any) []*Brick {
	var (
		pos    rl.Vector2
		result []*Brick
	)

	for _, command := range commands {
		switch cmd := command.(type) {
		case BrickType:
			b := NewBrick(cmd)
			b.Size = defaultSize
			b.Pos = pos
			pos.X += b.Size.X
			result = append(result, b)
		case *Brick:
			cmd.Pos = pos
			pos.X += cmd.Size.X
			result = append(result, cmd)
		case Command:
			if cmd.cmdType == "move" {
				pos.X += cmd.X
				pos.Y += cmd.Y
			} else if cmd.cmdType == "newline" {
				pos.X = 0
				pos.Y += cmd.Y
			}
		default:
			panic("unknown build command")
		}
	}

	return result
}

type Command struct {
	rl.Vector2
	cmdType string
}

func CmdX(x float32) Command {
	return Command{
		rl.Vector2{X: x, Y: 0},
		"move",
	}
}

func CmdY(y float32) Command {
	return Command{
		rl.Vector2{X: 0, Y: y},
		"move",
	}
}

func CmdXY(x, y float32) Command {
	return Command{
		rl.Vector2{X: x, Y: y},
		"move",
	}
}

func CmdNewLine(y float32) Command {
	return Command{
		rl.Vector2{X: 0, Y: y},
		"newline",
	}
}
