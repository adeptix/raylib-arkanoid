package main

import (
	"image/color"

	rl "github.com/gen2brain/raylib-go/raylib"
)

type Timer struct {
	finishFn   func()
	currentSec float32
	sec        float32
	isFinished bool
	isInfinite bool
}

func NewTimer(sec float32) *Timer {
	return &Timer{
		sec: sec,
	}
}

func (t *Timer) Infinite() *Timer {
	t.isInfinite = true
	return t
}

func (t *Timer) OnFinish(fn func()) *Timer {
	t.finishFn = fn
	return t
}

func (t *Timer) UpdateSec(dt float32) {
	if t.isFinished {
		return
	}

	t.currentSec += dt
	if t.currentSec > t.sec {
		if t.finishFn != nil {
			t.finishFn()
		}

		t.isFinished = true

		if t.isInfinite {
			t.Restart()
		}
	}
}

func (t *Timer) Progress() float32 {
	return t.currentSec / t.sec // 0..1
}

func (t *Timer) Restart() {
	t.isFinished = false
	t.currentSec = 0
}

func (t *Timer) IsFinished() bool {
	return t.isFinished
}

// Animations

type TempMessageAnimation struct {
	*Timer
	Message string
	Color   color.RGBA
}

type ExplosionAnimation struct {
	*Timer
	Center        rl.Vector2
	ExpSize       rl.Vector2
	Radius        float32
	IsExpFinished bool
}

func NewExplosionAnimation(center rl.Vector2, brickSize rl.Vector2, brickCountHorizontal, brickCountVertical int, duration float32) *ExplosionAnimation {
	expSize := rl.NewVector2(brickSize.X*float32(brickCountHorizontal)*0.9, brickSize.Y*float32(brickCountVertical)*0.9)
	radius := expSize.X / 2.5

	return &ExplosionAnimation{
		Timer:         NewTimer(duration),
		Center:        center,
		ExpSize:       expSize,
		Radius:        radius,
		IsExpFinished: false,
	}
}

type BallParticleAnimation struct {
	*Timer
	Center rl.Vector2
	Color  color.RGBA
}
