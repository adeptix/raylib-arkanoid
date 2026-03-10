package main

import (
	rl "github.com/gen2brain/raylib-go/raylib"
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
		platformW = 160
		platformH = 20
	)

	pl := &Platform{
		Size:          rl.NewVector2(platformW, platformH),
		Velocity:      rl.NewVector2(400, 0),
		StartVelocity: rl.NewVector2(400, 0),
		Color:         rl.DarkGreen,
		Roundness:     0.5,
	}

	pl.ResetPos()
	return pl
}

func (p *Platform) Update(dt float32) {
	if rl.IsKeyDown(rl.KeyLeft) || rl.IsKeyDown(rl.KeyA) {
		p.Pos.X = rl.Clamp(p.Pos.X-p.Velocity.X*dt, 0, screenWidth-p.Size.X)
	}

	if rl.IsKeyDown(rl.KeyRight) || rl.IsKeyDown(rl.KeyD) {
		p.Pos.X = rl.Clamp(p.Pos.X+p.Velocity.X*dt, 0, screenWidth-p.Size.X)
	}
}

func (p *Platform) ResetPos() {
	const platformBottomMargin = 40

	p.Pos = rl.NewVector2(screenWidth/2-p.Size.X/2, screenHeight-platformBottomMargin-p.Size.Y)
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
