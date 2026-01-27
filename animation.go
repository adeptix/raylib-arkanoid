package main

import rl "github.com/gen2brain/raylib-go/raylib"

type Animation struct {
	fn         func(dt float32, progress float32) // progress = 0..1
	finishFn   func()
	currentSec float32
	maxSec     float32
	finished   bool
}

func NewAnimation(fn func(dt float32, progress float32), sec float32) *Animation {
	return &Animation{
		fn:         fn,
		currentSec: 0,
		maxSec:     sec,
	}
}

func (a *Animation) IsFinished() bool {
	return a.finished
}

func (a *Animation) OnFinish(fn func()) *Animation {
	a.finishFn = fn
	return a
}

func (a *Animation) Run(dt float32) {
	if a.IsFinished() {
		return
	}

	if a.currentSec >= a.maxSec {
		if a.finishFn != nil {
			a.finishFn()
		}

		a.finished = true
	} else {
		if a.fn != nil {
			a.fn(dt, rl.Normalize(a.currentSec, 0, a.maxSec))
		}
	}

	a.currentSec += dt
}

// TryRun return false if finished
func (a *Animation) TryRun(dt float32) bool {
	a.Run(dt)
	return !a.IsFinished()
}
