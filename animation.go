package main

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
		a.finished = true

		if a.finishFn != nil {
			a.finishFn()
		}
	} else {
		if a.fn != nil {
			a.fn(dt, a.Progress())
		}
	}

	a.currentSec += dt
}

func (a *Animation) Progress() float32 {
	return a.currentSec / a.maxSec
}

func (a *Animation) Restart() {
	a.finished = false
	a.currentSec = 0
}
