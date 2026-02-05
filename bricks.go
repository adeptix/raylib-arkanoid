package main

import (
	"fmt"

	rl "github.com/gen2brain/raylib-go/raylib"
)

type BrickType string

const (
	Glass  BrickType = "glass"
	Wood   BrickType = "wood"
	Stone  BrickType = "stone"
	Iron   BrickType = "iron"
	Steel  BrickType = "steel"
	Silver BrickType = "silver"
	Gold   BrickType = "gold"
	Bomb   BrickType = "bomb"
)

type Brick struct {
	Type         BrickType
	Pos          rl.Vector2
	Size         rl.Vector2
	Color        rl.Color
	Color2       rl.Color
	Border       float32
	CircleRadius float32
	HP           int
	Score        int
}

var typeToBrick = map[BrickType]Brick{
	Glass: {Color: rl.GetColor(0xD8E4E9FF), Color2: rl.GetColor(0xA7C7CBFF), Border: 1, HP: 1, Score: 10},
	Wood:  {Color: rl.GetColor(0x84240cFF), Color2: rl.White, Border: 1, HP: 1, Score: 20},
	Stone: {Color: rl.GetColor(0xd9d7ddFF), Color2: rl.White, Border: 1, HP: 2, Score: 30},
	Iron:  {Color: rl.GetColor(0x8c8c90FF), Color2: rl.White, Border: 1, HP: 3, Score: 50},
	Steel: {Color: rl.GetColor(0x8c8c90FF), Color2: rl.GetColor(0x4d4d4fFF), Border: 2, HP: 4, Score: 100},
	Bomb:  {Color: rl.GetColor(0xD8E4E9FF), Color2: rl.GetColor(0xDC143CFF), CircleRadius: 10, HP: 1, Score: 200},
}

func NewBrick(t BrickType) *Brick {
	b, ok := typeToBrick[t]
	if !ok {
		panic("invalid brick type")
	}

	b.Type = t
	return &b
}

func (b *Brick) Draw() {
	rec := b.Rect()
	rl.DrawRectangleRec(rec, b.Color)

	if b.Border > 0 && b.Color2.A > 0 {
		rl.DrawRectangleLinesEx(rec, b.Border, b.Color2)
	}

	if b.HP > 1 {
		hpText := fmt.Sprintf("%d", b.HP)

		const brickFontSize = 18

		rl.DrawText(hpText, int32(b.Pos.X)+int32(b.Size.X)/2-rl.MeasureText(hpText, brickFontSize)/2, int32(b.Pos.Y)+int32(b.Size.Y)/2-brickFontSize/2, brickFontSize, rl.Black)
	}

	if b.CircleRadius > 0 {
		rl.DrawCircleV(b.Center(), b.CircleRadius, b.Color2)
	}
}

func (b *Brick) Rect() rl.Rectangle {
	return rl.NewRectangle(b.Pos.X, b.Pos.Y, b.Size.X, b.Size.Y)
}

func (b *Brick) Center() rl.Vector2 {
	return rl.NewVector2(b.Pos.X+b.Size.X/2, b.Pos.Y+b.Size.Y/2)
}

func (b *Brick) Hit(byCollision bool, damage int) {
	b.HP -= damage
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
	tableWidth := float32(gScreenWidth)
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

// commands - BrickType or *Brick or MX, MY, MXY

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
		case rl.Vector2:
			pos.X += cmd.X
			pos.Y += cmd.Y
		default:
			panic("unknown build command")
		}
	}

	return result
}

func MX(x float32) rl.Vector2 {
	return rl.Vector2{X: x, Y: 0}
}

func MY(y float32) rl.Vector2 {
	return rl.Vector2{X: 0, Y: y}
}

func MXY(x, y float32) rl.Vector2 {
	return rl.Vector2{X: x, Y: y}
}
