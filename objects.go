package main

import (
	rl "github.com/gen2brain/raylib-go/raylib"
)

type Platform struct {
	Pos       rl.Vector2
	Size      rl.Vector2
	Color     rl.Color
	Roundness float32 // 0..1
	SpeedX    float32
}

func (p *Platform) MoveLeft(dt float32) {
	p.Pos.X = rl.Clamp(p.Pos.X-p.SpeedX*dt, 0, gScreenWidth-p.Size.X)
}

func (p *Platform) MoveRight(dt float32) {
	p.Pos.X = rl.Clamp(p.Pos.X+p.SpeedX*dt, 0, gScreenWidth-p.Size.X)
}

func (p *Platform) Draw() {
	rl.DrawRectangleRounded(
		p.Rect(),
		p.Roundness, 0,
		p.Color,
	)
}

func (p *Platform) Rect() rl.Rectangle {
	return rl.NewRectangle(p.Pos.X, p.Pos.Y, p.Size.X, p.Size.Y)
}

type Ball struct {
	Pos         rl.Vector2
	Radius      float32
	Color       rl.Color
	BorderColor rl.Color
	Velocity    rl.Vector2
}

func (b *Ball) Draw() {
	rl.DrawCircleV(b.Pos, b.Radius, b.BorderColor)
	rl.DrawCircleV(b.Pos, b.Radius*0.6, b.Color)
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
