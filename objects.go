package main

import (
	"fmt"
	"image/color"

	rl "github.com/gen2brain/raylib-go/raylib"
)

type MinimalObject interface {
	Update(dt float32)
	Draw()
	Rect() rl.Rectangle
}

var (
	_ MinimalObject = &Platform{}
	_ MinimalObject = &Ball{}
	_ MinimalObject = &Bonus{}
	_ MinimalObject = &Brick{}
)

type Platform struct {
	Pos           rl.Vector2
	Size          rl.Vector2
	Velocity      rl.Vector2
	StartVelocity rl.Vector2
	Color         rl.Color
	Roundness     float32 // 0..1
}

func NewPlatform() *Platform {
	const (
		platformW            = 160
		platformH            = 20
		platformBottomMargin = platformH * 2
	)

	return &Platform{
		Pos:           rl.NewVector2(screenWidth/2-platformW/2, screenHeight-platformBottomMargin-platformH),
		Size:          rl.NewVector2(platformW, platformH),
		Velocity:      rl.NewVector2(400, 0),
		StartVelocity: rl.NewVector2(400, 0),
		Color:         rl.DarkGreen,
		Roundness:     0.5,
	}
}

func (p *Platform) Update(dt float32) {
	if rl.IsKeyDown(rl.KeyLeft) || rl.IsKeyDown(rl.KeyA) {
		p.Pos.X = rl.Clamp(p.Pos.X-p.Velocity.X*dt, 0, screenWidth-p.Size.X)
	}

	if rl.IsKeyDown(rl.KeyRight) || rl.IsKeyDown(rl.KeyD) {
		p.Pos.X = rl.Clamp(p.Pos.X+p.Velocity.X*dt, 0, screenWidth-p.Size.X)
	}
}

func (p *Platform) Draw() {
	rl.DrawRectangleRounded(p.Rect(), p.Roundness, 0, p.Color)
}

func (p *Platform) Rect() rl.Rectangle {
	return rl.NewRectangle(p.Pos.X, p.Pos.Y, p.Size.X, p.Size.Y)
}

type Ball struct {
	Pos         rl.Vector2
	Radius      float32
	Velocity    rl.Vector2
	Color       rl.Color
	BorderColor rl.Color
}

func NewBall() *Ball {
	const ballR = 10

	return &Ball{
		Radius:      ballR,
		Color:       rl.RayWhite,
		BorderColor: rl.Black,
		Velocity:    rl.NewVector2(0, 0),
	}
}

func (b *Ball) Update(dt float32) {
	b.Pos.X += b.Velocity.X * dt
	b.Pos.Y += b.Velocity.Y * dt
}

func (b *Ball) Draw() {
	rl.DrawCircleV(b.Pos, b.Radius, b.BorderColor)
	rl.DrawCircleV(b.Pos, b.Radius*0.6, b.Color)
}

func (b *Ball) Rect() rl.Rectangle {
	panic("unreachable")
}

type BonusType int

const (
	BonusHpPlus BonusType = iota
	BonusHpMinus
	BonusBallBig
	BonusBallSmall
	BonusBallFire
	BonusBallMagnet
	BonusBallShield
	BonusPlatformFast
	BonusPlatformSlow
	BonusPlatformGun
)

type Bonus struct {
	Pos         rl.Vector2
	Size        rl.Vector2
	Type        BonusType
	Texture     rl.Texture2D
	Name        string
	IsPositive  bool
	DurationSec float32
}

var typeToBonus map[BonusType]Bonus

func NewBonus(t BonusType) *Bonus {
	b, ok := typeToBonus[t]
	if !ok {
		panic("invalid bonus type")
	}

	return &b
}

func (b *Bonus) Update(dt float32) {
	const velocityY = 220

	b.Pos.Y += velocityY * dt
}

func (b *Bonus) Draw() {
	rl.DrawTextureV(b.Texture, b.Pos, rl.White)
	rl.DrawRectangleLinesEx(b.Rect(), 2, b.BorderColor())
}

func (b *Bonus) Rect() rl.Rectangle {
	return rl.NewRectangle(b.Pos.X, b.Pos.Y, b.Size.X, b.Size.Y)
}

func (b *Bonus) BorderColor() color.RGBA {
	if b.IsPositive {
		return colorDarkTeal
	} else {
		return colorOxidizedIron
	}
}

type BonusView struct {
	Pos   rl.Vector2
	Size  rl.Vector2
	Bonus *Bonus
	Wait  *Animation
}

func NewBonusView(bonus *Bonus) *BonusView {
	return &BonusView{
		Pos:   rl.Vector2{},
		Size:  bonus.Size,
		Bonus: bonus,
		Wait:  NewAnimation(nil, bonus.DurationSec),
	}
}

func (b *BonusView) Update(dt float32) {
	b.Wait.Run(dt)
}

func (b *BonusView) Draw() {
	rl.DrawTextureV(b.Bonus.Texture, b.Pos, rl.White)
	rl.DrawRectangleLinesEx(b.Rect(), 3, b.Bonus.BorderColor())

	rl.DrawText(fmt.Sprintf("%f", b.Wait.Progress()), int32(b.Pos.X+5), int32(b.Pos.Y+5), 11, rl.Black)

	//todo: progress rectangle
}

func (b *BonusView) Rect() rl.Rectangle {
	return rl.NewRectangle(b.Pos.X, b.Pos.Y, b.Size.X, b.Size.Y)
}

func AllBonusTypes() []BonusType {
	ts := make([]BonusType, 0, len(typeToBonus))
	for t := range typeToBonus {
		ts = append(ts, t)
	}

	return ts
}

type Side int

const (
	None Side = iota
	Left
	Right
	Top
	Bottom
)

// o [] left
// [] o right
func collisionSideCircleRect(
	center rl.Vector2,
	radius float32,
	rect rl.Rectangle,
) Side {
	closestX := rl.Clamp(center.X, rect.X, rect.X+rect.Width)
	closestY := rl.Clamp(center.Y, rect.Y, rect.Y+rect.Height)

	dx := center.X - closestX
	dy := center.Y - closestY

	if dx*dx+dy*dy > radius*radius {
		return None
	}

	absDx := dx
	if absDx < 0 {
		absDx = -absDx
	}
	absDy := dy
	if absDy < 0 {
		absDy = -absDy
	}

	if absDx > absDy {
		if dx > 0 {
			return Right
		}
		return Left
	} else {
		if dy > 0 {
			return Bottom
		}
		return Top
	}
}
