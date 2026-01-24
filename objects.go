package main

import (
	rl "github.com/gen2brain/raylib-go/raylib"
)

type Bat struct {
	Pos       rl.Vector2
	Size      rl.Vector2
	Color     rl.Color
	Roundness float32 // 0..1
	SpeedX    float32
}

func (b *Bat) MoveLeft(dt float32) {
	b.Pos.X = rl.Clamp(b.Pos.X-b.SpeedX*dt, 0, screenWidth-b.Size.X)
}

func (b *Bat) MoveRight(dt float32) {
	b.Pos.X = rl.Clamp(b.Pos.X+b.SpeedX*dt, 0, screenWidth-b.Size.X)
}

func (b *Bat) Draw() {
	rl.DrawRectangleRounded(
		rl.NewRectangle(b.Pos.X, b.Pos.Y, b.Size.X, b.Size.Y),
		b.Roundness, 0,
		b.Color,
	)
}

func (b *Bat) Rect() rl.Rectangle {
	return rl.NewRectangle(b.Pos.X, b.Pos.Y, b.Size.X, b.Size.Y)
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
