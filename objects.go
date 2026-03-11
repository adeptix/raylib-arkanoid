package main

import (
	rl "github.com/gen2brain/raylib-go/raylib"
)

type Platform struct {
	Pos      rl.Vector2
	Size     rl.Vector2
	Velocity rl.Vector2
	Color    rl.Color
}

func NewPlatform() *Platform {
	const (
		platformW = 160
		platformH = 20
	)

	pl := &Platform{
		Size:  rl.NewVector2(platformW, platformH),
		Color: rl.DarkGreen,
	}

	pl.Reset()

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

func (p *Platform) Reset() {
	const platformBottomMargin = 40

	p.Pos = rl.NewVector2(screenWidth/2-p.Size.X/2, screenHeight-platformBottomMargin-p.Size.Y)
	p.Velocity = rl.NewVector2(400, 0)
}

func (p *Platform) Draw(magnetEnabled bool, gunEnabled bool) {
	rl.DrawRectangleRec(p.Rect(), p.Color)

	if magnetEnabled {
		magnetSize := rl.NewVector2(p.Size.X/2, p.Size.Y/5)

		rl.DrawRectangleV(p.Pos, magnetSize, rl.Blue)
		rl.DrawRectangleV(rl.NewVector2(p.Pos.X+magnetSize.X, p.Pos.Y), magnetSize, rl.Red)
	}

	if gunEnabled {
		gunColor := rl.Fade(p.Color, 0.5)

		for _, gun := range p.calcGunInfo() {
			rl.DrawRectangleV(gun.gunPos, gun.gunSize, gunColor)
			rl.DrawRectangleV(gun.gunTopPos, gun.gunTopSize, gunColor)
		}
	}
}

func (p *Platform) GetBulletSpawnPoints() []rl.Vector2 {
	var points []rl.Vector2

	for _, gun := range p.calcGunInfo() {
		points = append(points, rl.Vector2{X: gun.gunTopPos.X + gun.gunTopSize.X/2, Y: gun.gunTopPos.Y + gun.gunTopSize.Y/2})
	}

	return points
}

func (p *Platform) Rect() rl.Rectangle {
	return rl.NewRectangle(p.Pos.X, p.Pos.Y, p.Size.X, p.Size.Y)
}

type gunInfo struct {
	gunSize    rl.Vector2
	gunPos     rl.Vector2
	gunTopSize rl.Vector2
	gunTopPos  rl.Vector2
}

func (p *Platform) calcGunInfo() []gunInfo {
	gunSize := rl.NewVector2(p.Size.X/25, p.Size.Y*1.5)
	gunTopSize := rl.NewVector2(p.Size.X/20, p.Size.Y/2)
	marginFromSide := gunSize.X * 2.5

	gunPos := rl.NewVector2(p.Pos.X+marginFromSide-gunSize.X/2, p.Pos.Y-gunSize.Y)
	gunTopPos := rl.NewVector2(p.Pos.X+marginFromSide-gunTopSize.X/2, gunPos.Y-gunTopSize.Y)

	gunPos2 := rl.NewVector2(p.Pos.X+p.Size.X-marginFromSide-gunSize.X/2, p.Pos.Y-gunSize.Y)
	gunTopPos2 := rl.NewVector2(p.Pos.X+p.Size.X-marginFromSide-gunTopSize.X/2, gunPos.Y-gunTopSize.Y)

	return []gunInfo{
		{gunSize, gunPos, gunTopSize, gunTopPos},
		{gunSize, gunPos2, gunTopSize, gunTopPos2},
	}
}

type Ball struct {
	Pos         rl.Vector2
	Radius      float32
	Velocity    rl.Vector2
	Color       rl.Color
	BorderColor rl.Color
}

func NewBall() *Ball {
	b := &Ball{
		Color:       rl.RayWhite,
		BorderColor: rl.Black,
		Velocity:    rl.NewVector2(0, 0),
	}

	b.ResetRadius()
	return b
}

func (b *Ball) ResetRadius() {
	const ballR = 10
	b.Radius = ballR
}

func (b *Ball) Update(dt float32) {
	b.Pos.X += b.Velocity.X * dt
	b.Pos.Y += b.Velocity.Y * dt
}

func (b *Ball) Draw() {
	rl.DrawCircleV(b.Pos, b.Radius, b.BorderColor)
	rl.DrawCircleV(b.Pos, b.Radius*0.6, b.Color)
}

type Bullet struct {
	Pos    rl.Vector2
	Color  rl.Color
	Radius float32
}

func (b *Bullet) Update(dt float32) {
	const velocityY = -260

	b.Pos.Y += velocityY * dt
}

func (b *Bullet) Draw() {
	rl.DrawCircleV(b.Pos, b.Radius, b.Color)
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
