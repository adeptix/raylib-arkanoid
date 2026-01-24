package anim

import (
	"slices"

	rl "github.com/gen2brain/raylib-go/raylib"
)

// draw rectangle 20 20 20 20 -> draw rectangle 20 20 30 30

type Controller struct {
	animations []Animation
}

type Animation struct {
	id         string
	fn         AnimationFn
	fromValues []float32
	toValues   []float32
	sec        float64
	thenFn     func()
	endTime    float64
}

type AnimationFn func(values ...float32)

func New(fn AnimationFn) Animation {
	return Animation{fn: fn}
}

func (a Animation) Unique(id string) Animation {
	a.id = id
	return a
}

func (a Animation) From(values ...float32) Animation {
	a.fromValues = values
	return a
}

func (a Animation) To(values ...float32) Animation {
	a.toValues = values
	return a
}

func (a Animation) Sec(sec float64) Animation {
	a.sec = sec
	return a
}

func (a Animation) Then(fn func()) Animation {
	a.thenFn = fn
	return a
}

// todo: rewrite

// anim -> then -> wait -> then -> then -> wait -> anim

func (c *Controller) Add(a Animation) {
	if a.sec <= 0 {
		panic("animation: sec must be positive")
	}

	if len(a.fromValues) == 0 || len(a.toValues) == 0 || len(a.fromValues) != len(a.toValues) {
		panic("animation: incorrect fromValues or toValues")
	}

	if a.fn == nil {
		panic("animation: fn must be set")
	}

	if a.id != "" {
		for i := range c.animations {
			if c.animations[i].id == a.id {
				c.animations[i] = a
				return
			}
		}
	}

	c.animations = append(c.animations, a)
}


func (c *Controller) AddUnique(a Animation) {

}






func (c *Controller) Remove(id string) {
	c.animations = slices.DeleteFunc(c.animations, func(anim Animation) bool {
		return anim.id == id
	})
}

func (c *Controller) DrawAnimations() {
	tm := rl.GetTime()

	for i := range c.animations {
		if c.animations[i].endTime == 0 {
			c.animations[i].endTime = tm + c.animations[i].sec
		}

		startTime := c.animations[i].endTime - c.animations[i].sec
		secVal := rl.Normalize(float32(tm), float32(startTime), float32(c.animations[i].endTime))

		vals := make([]float32, 0, len(c.animations[i].fromValues))

		for j := range c.animations[i].fromValues {
			fromValue := c.animations[i].fromValues[j]
			toValue := c.animations[i].toValues[j]

			//todo: add ease-out mode and others
			val := rl.Lerp(fromValue, toValue, secVal)
			vals = append(vals, val)
		}

		c.animations[i].fn(vals...)
	}

	var animations []Animation
	var thenFns []func()

	for _, anim := range c.animations {
		if anim.endTime != 0 && tm > anim.endTime {
			if anim.thenFn != nil {
				thenFns = append(thenFns, anim.thenFn)
			}

			continue
		}

		animations = append(animations, anim)
	}

	c.animations = animations

	for _, thenFn := range thenFns {
		thenFn()
	}
}
