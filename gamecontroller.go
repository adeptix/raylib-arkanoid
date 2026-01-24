package main

import (
	"fmt"
	"slices"

	rl "github.com/gen2brain/raylib-go/raylib"

	"testraylib/anim"
)

type State int

const (
	StateStart State = iota
	StatePlay
	StateGameOver
	StateWin
)

type GameController struct {
	state          State
	nextState      State
	levels         []Level
	currentLevel   int
	hp             int
	shieldBottom   bool
	topBarHeight   float32
	displayMessage struct {
		msg         string
		posY        float32
		animDataPx  float32
		animDataDir int
		noAnim      bool
	}
	timeouts       []Timeout
	animController *anim.Controller

	ball            *Ball
	bat             *Bat
	bricks          []*Brick
	destroyedBricks []*Brick
}

type Timeout struct {
	id     string
	execAt float64
	fn     func()
}

type Level interface {
	Name() string
	Bricks() []*Brick
}

func NewGameController(
	levels []Level,
	currentLevel int,
	hp int,
) *GameController {
	if len(levels) == 0 {
		panic("levels must not be empty")
	}

	if currentLevel < 0 || currentLevel > len(levels) {
		panic("invalid currentLevel")
	}

	if hp == 0 {
		hp = 1
	}

	level := levels[currentLevel]

	const batW = 160
	const batH = 20
	const batBottomMargin = batH * 2

	bat := &Bat{
		Pos:       rl.NewVector2(screenWidth/2-batW/2, screenHeight-batBottomMargin-batH),
		Size:      rl.NewVector2(batW, batH),
		Color:     rl.DarkGreen,
		Roundness: 0.5,
		SpeedX:    400,
	}

	const ballR = 10

	ball := &Ball{
		Radius:      ballR,
		Color:       rl.RayWhite,
		BorderColor: rl.Black,
		Velocity:    rl.NewVector2(0, 0),
	}

	ctr := &GameController{
		state:          StateStart,
		levels:         levels,
		currentLevel:   currentLevel,
		hp:             hp,
		bat:            bat,
		ball:           ball,
		shieldBottom:   false,
		topBarHeight:   50,
		animController: &anim.Controller{},
	}

	ctr.SetBricks(level.Bricks())

	return ctr
}

func (c *GameController) Update(dt float32) {
	c.nextState = c.state
	c.destroyedBricks = []*Brick{}

	if c.state == StateStart || c.state == StatePlay {
		// moving bat
		if rl.IsKeyDown(rl.KeyLeft) || rl.IsKeyDown(rl.KeyA) {
			c.bat.MoveLeft(dt)
		}

		if rl.IsKeyDown(rl.KeyRight) || rl.IsKeyDown(rl.KeyD) {
			c.bat.MoveRight(dt)
		}
	}

	if c.state == StateStart {
		c.ball.Velocity = rl.NewVector2(0, 0)
		c.ball.Pos = c.startBallPos()

		if rl.IsKeyPressed(rl.KeySpace) {
			c.ball.Velocity.Y = -300
			c.changeState(StatePlay)
		}
	}

	// todo: remove, or rewrite
	if c.state == StateWin {
		if rl.IsKeyPressed(rl.KeyR) {
			c.SetBricks(c.levels[c.currentLevel].Bricks())
			c.hp = 3
			c.changeState(StateStart)
		}
	}

	if c.state == StatePlay {
		minX := c.ball.Radius
		maxX := screenWidth - c.ball.Radius
		minY := c.topBarHeight + c.ball.Radius
		maxY := screenHeight - c.ball.Radius

		vel := c.ball.Velocity
		pos := c.ball.Pos

		pos.X += vel.X * dt
		pos.Y += vel.Y * dt

		// walls
		if pos.X < minX {
			vel.X *= -1
			pos.X = minX
		} else if pos.X > maxX {
			vel.X *= -1
			pos.X = maxX
		}

		if pos.Y < minY {
			vel.Y *= -1
			pos.Y = minY
		} else if pos.Y > maxY && c.shieldBottom {
			// bottom
			vel.Y *= -1
			pos.Y = maxY
		}

		if pos.Y > screenHeight+c.ball.Radius+10 {
			if c.hp <= 0 {
				vel.X = 0
				vel.Y = 0
				c.setMessage("game over")
				c.changeState(StateGameOver)
			} else {
				c.hp--
				c.setMessageTemporary("you lose 1hp", 3)
				c.changeState(StateStart)

				//todo: for test

				anim1 := anim.New(func(values ...float32) { rl.DrawCircleV(rl.Vector2{150, 150}, values[0], rl.GetColor(0xFF00FF99)) }).
					From(20).
					To(320).
					Sec(2)

				anim2 := anim.New(func(values ...float32) { rl.DrawCircleV(rl.Vector2{150, 150}, values[0], rl.GetColor(0xFF00FF99)) }).
					From(320).
					To(20).
					Sec(2)

				anim2 = anim2.Then(func() { c.animController.Add(anim1) })
				//anim1 = anim1.Then(func() { c.animController.Add(anim2) })

				c.animController.Add(anim1.Then(func() { c.animController.Add(anim2) }))
			}
		}

		rect := c.bat.Rect()

		side := collisionSideCircleRect(pos, c.ball.Radius, rect)
		switch side {
		case Left:
			pos.X = rect.X - c.ball.Radius
		case Right:
			pos.X = rect.X + rect.Width + c.ball.Radius
		case Top:
			pos.Y = rect.Y - c.ball.Radius
		case Bottom:
			pos.Y = rect.Y + rect.Height + c.ball.Radius
		}

		if side != None {
			vel.Y *= -1
			vel.X = (pos.X - (c.bat.Pos.X + c.bat.Size.X/2)) / (c.bat.Size.X / 2) * 300
		}

		brokenCount := 0

		for _, br := range c.bricks {
			if br.HP <= 0 {
				brokenCount++
				continue
			}

			rect = br.Rect()
			const depth = 0
			radiusForCol := c.ball.Radius - depth

			side = collisionSideCircleRect(pos, radiusForCol, rect)
			switch side {
			case Left:
				vel.X *= -1
				pos.X = rect.X - radiusForCol
			case Right:
				vel.X *= -1
				pos.X = rect.X + rect.Width + radiusForCol
			case Top:
				vel.Y *= -1
				pos.Y = rect.Y - radiusForCol
			case Bottom:
				vel.Y *= -1
				pos.Y = rect.Y + rect.Height + radiusForCol
			}

			if side != None {
				c.hitBrick(br, true, 1)
			}
		}

		c.ball.Pos = pos
		c.ball.Velocity = vel
	}

	c.drawTopBar()

	for _, br := range c.bricks {
		br.Draw()
	}

	c.ball.Draw()
	c.bat.Draw()

	c.animController.DrawAnimations()
	c.execTimeouts()

	c.handleDestroyed()
	if len(c.destroyedBricks) > 0 {
		if c.noBricksLeft() {
			c.setMessage("you win!")
			c.changeState(StateWin) // todo: for now // change lvl somehow
		}
	}

	c.state = c.nextState
}

func (c *GameController) changeState(state State) {
	c.nextState = state
}

func (c *GameController) hitBrick(br *Brick, byCollision bool, damage int) {
	br.Hit(byCollision, damage)
	if br.HP <= 0 {
		c.destroyedBricks = append(c.destroyedBricks, br)
	}
}

func (c *GameController) handleDestroyed() {
	for _, br := range c.destroyedBricks {
		if br.Type == Bomb {
			c.setTimeout(func() {
				c.explosion(br.Center(), rl.Vector2Scale(br.Size, 3*0.8))
			}, 0.5)

		}
	}
}

func (c *GameController) noBricksLeft() bool {
	for _, br := range c.bricks {
		if br.HP > 0 {
			return false
		}
	}

	return true
}

func (c *GameController) explosion(center rl.Vector2, size rl.Vector2) {
	expRect := rl.NewRectangle(center.X-size.X/2, center.Y-size.Y/2, size.X, size.Y)

	c.animController.Add(
		anim.New(func(values ...float32) { rl.DrawCircleV(center, values[0], rl.GetColor(0xFF000055)) }).
			From(10).
			To(size.X / 2.5).
			Sec(0.5),
	)

	for _, br := range c.bricks {
		if br.HP <= 0 {
			continue
		}

		if rl.CheckCollisionRecs(expRect, br.Rect()) {
			c.hitBrick(br, false, 20)
		}
	}
}

func (c *GameController) SetBricks(bricks []*Brick) {
	c.bricks = bricks

	for _, br := range c.bricks {
		br.Pos.Y += c.topBarHeight // shift all bricks down
	}
}

func (c *GameController) drawTopBar() {
	rl.DrawRectangle(0, 0, screenWidth, int32(c.topBarHeight), rl.Gray)

	levelText := fmt.Sprintf("Level %d: %s", c.currentLevel+1, c.levels[c.currentLevel].Name())
	const levelTextSize = 22

	rl.DrawText(levelText, 20, int32(c.topBarHeight)/2-levelTextSize/2, levelTextSize, rl.Black)

	const hpRad = 18
	const hpLineW = 20
	const hpLineH = 6
	const hpMargin = 20

	rl.DrawCircle(screenWidth-hpMargin-hpRad, int32(c.topBarHeight)/2, hpRad, rl.White)
	rl.DrawRectangle(screenWidth-hpMargin-hpRad-hpLineW/2, int32(c.topBarHeight)/2-hpLineH/2, hpLineW, hpLineH, rl.Red)
	rl.DrawRectangle(screenWidth-hpMargin-hpRad-hpLineH/2, int32(c.topBarHeight)/2-hpLineW/2, hpLineH, hpLineW, rl.Red)

	hpText := fmt.Sprintf("%d", c.hp)
	hpTextWidth := rl.MeasureText(hpText, 20)

	rl.DrawText(hpText, screenWidth-hpMargin-2*hpRad-10-hpTextWidth, int32(c.topBarHeight)/2-levelTextSize/2, levelTextSize, rl.Black)

	if c.displayMessage.msg != "" {
		msgTextWidth := rl.MeasureText(c.displayMessage.msg, fontSize)

		rl.DrawText(c.displayMessage.msg, screenWidth/2-msgTextWidth/2, int32(c.displayMessage.posY), fontSize, rl.Black)

		if !c.displayMessage.noAnim {
			if c.displayMessage.animDataPx <= 0 {
				c.displayMessage.animDataDir *= -1
				c.displayMessage.animDataPx = animMaxPx
			} else {
				diff := float32(0.30)
				c.displayMessage.posY += diff * float32(c.displayMessage.animDataDir)
				c.displayMessage.animDataPx -= diff
			}
		}
	}
}

const (
	fontSize  = 22
	animMaxPx = 12
)

func (c *GameController) setMessage(msg string) {
	c.displayMessage.msg = msg
	c.displayMessage.posY = c.topBarHeight/2 - fontSize/2
	c.displayMessage.animDataPx = animMaxPx / 2
	c.displayMessage.animDataDir = -1
	c.displayMessage.noAnim = true

	c.removeTimeout("remove_message")
}

func (c *GameController) setMessageTemporary(msg string, sec float64) {
	c.displayMessage.msg = msg
	c.displayMessage.posY = c.topBarHeight/2 - fontSize/2
	c.displayMessage.animDataPx = animMaxPx / 2
	c.displayMessage.animDataDir = -1
	c.displayMessage.noAnim = false

	c.setTimeoutWithID(func() { c.removeMessage() }, sec, "remove_message")
}

func (c *GameController) removeMessage() {
	c.displayMessage.msg = ""
	c.displayMessage.posY = 0
	c.displayMessage.animDataPx = animMaxPx / 2
	c.displayMessage.animDataDir = -1
	c.displayMessage.noAnim = false
}

func (c *GameController) startBallPos() rl.Vector2 {
	const ballBottomMargin = 5
	return rl.NewVector2(c.bat.Pos.X+c.bat.Size.X/2, c.bat.Pos.Y-c.ball.Radius-ballBottomMargin)
}

func (c *GameController) setTimeout(fn func(), sec float64) {
	c.timeouts = append(c.timeouts, Timeout{
		id:     "",
		execAt: rl.GetTime() + sec,
		fn:     fn,
	})
}

func (c *GameController) setTimeoutWithID(fn func(), sec float64, id string) {
	for i := range c.timeouts {
		if c.timeouts[i].id == id {
			c.timeouts[i].execAt = rl.GetTime() + sec
			c.timeouts[i].fn = fn
			return
		}
	}

	c.timeouts = append(c.timeouts, Timeout{
		id:     id,
		execAt: rl.GetTime() + sec,
		fn:     fn,
	})
}

func (c *GameController) removeTimeout(id string) {
	c.timeouts = slices.DeleteFunc(c.timeouts, func(t Timeout) bool {
		return t.id == id
	})
}

func (c *GameController) execTimeouts() {
	if len(c.timeouts) == 0 {
		return
	}

	tm := rl.GetTime()
	var newTimeouts []Timeout

	for _, t := range c.timeouts {
		if t.execAt > tm {
			newTimeouts = append(newTimeouts, t)
			continue
		}

		t.fn()
	}

	c.timeouts = newTimeouts
}
