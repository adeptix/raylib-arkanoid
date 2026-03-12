package main

import (
	"math"

	rl "github.com/gen2brain/raylib-go/raylib"
)

// level builders
// commands - BrickType or *Brick or CmdX, CmdY, CmdXY, CmdNewLine

func BuildWithCommands(defaultSize rl.Vector2, commands ...any) []*Brick {
	var (
		pos    = rl.Vector2{X: 0, Y: topBarHeight}
		result []*Brick
	)

	for _, command := range commands {
		switch cmd := command.(type) {
		case BrickType:
			b := NewBrick(cmd)
			b.Size = defaultSize
			b.Pos = pos
			pos.X += b.Size.X
			result = append(result, b)
		case *Brick:
			cmd.Pos = pos
			pos.X += cmd.Size.X
			result = append(result, cmd)
		case Command:
			if cmd.cmdType == "move" {
				pos.X += cmd.X
				pos.Y += cmd.Y
			} else if cmd.cmdType == "newline" {
				pos.X = 0
				pos.Y += cmd.Y
			}
		default:
			panic("unknown build command")
		}
	}

	return result
}

type Command struct {
	rl.Vector2
	cmdType string
}

func CmdX(x float32) Command {
	return Command{
		rl.Vector2{X: x, Y: 0},
		"move",
	}
}

func CmdY(y float32) Command {
	return Command{
		rl.Vector2{X: 0, Y: y},
		"move",
	}
}

func CmdXY(x, y float32) Command {
	return Command{
		rl.Vector2{X: x, Y: y},
		"move",
	}
}

func CmdNewLine(y float32) Command {
	return Command{
		rl.Vector2{X: 0, Y: y},
		"newline",
	}
}

// test levels

type LevelTest struct {
}

func (l *LevelTest) Name() string {
	return "Test Brick Types"
}

func (l *LevelTest) Bricks() []*Brick {
	const cols = 8

	w := float32(screenWidth) / cols
	h := w / 1.6 / 2

	//margin := CmdX(w)
	newLine := CmdNewLine(h)

	return BuildWithCommands(rl.NewVector2(w, h),
		BGlass, BNormal, BNormal2, BNormal3, BMedium, BBomb, BBonus, BUnbreakable, newLine,
		newLine,
	)
}

type LevelTestBonuses struct {
}

func (l *LevelTestBonuses) Name() string {
	return "Test Bonuses"
}

func (l *LevelTestBonuses) Bricks() []*Brick {
	const cols = 8

	w := float32(screenWidth) / cols
	h := w / 1.6 / 2

	margin := CmdX(w)
	newLine := CmdNewLine(h)

	bonusForTest := []BonusType{
		BonusHpPlus,
		BonusHpMinus,
		BonusBallBig,
		BonusBallSmall,
		BonusBallFire,
		BonusBallMagnet,
		BonusBallShield,
		BonusPlatformFast,
		BonusPlatformSlow,
		BonusPlatformGun,
	}

	var commands []any

	bricksInRow := 0
	rowsCount := 0

	for _, bonusT := range bonusForTest {
		br := NewBrick(BBonus)
		br.Size.X = w
		br.Size.Y = h
		br.BonusTypes = append(br.BonusTypes, bonusT)

		if rowsCount%2 == 0 {
			commands = append(commands, br, margin)
		} else {
			commands = append(commands, margin, br)
		}

		bricksInRow++
		if bricksInRow == 4 {
			commands = append(commands, newLine)
			bricksInRow = 0
			rowsCount++
		}
	}

	return BuildWithCommands(rl.NewVector2(w, h), commands...)
}

// levels

type LevelQuickStart struct {
}

func (l *LevelQuickStart) Name() string {
	return "Quick start"
}

func (l *LevelQuickStart) Bricks() []*Brick {
	const cols = 8

	w := float32(screenWidth) / cols // 800 -> 8 * 100
	h := w / 1.6 / 2

	margin := CmdX(w)
	newLine := CmdNewLine(h)

	return BuildWithCommands(rl.NewVector2(w, h),
		newLine,
		margin, margin, margin, BMedium, BMedium, newLine,
		BGlass, BNormal, BNormal2, BNormal3, BNormal3, BNormal2, BNormal, BGlass, newLine,
		BGlass, BGlass, BGlass, BGlass, BGlass, BGlass, BGlass, BGlass, newLine,
	)
}

type LevelBarricade struct {
}

func (l *LevelBarricade) Name() string {
	return "Barricade"
}

func (l *LevelBarricade) Bricks() []*Brick {
	const cols = 8

	w := float32(screenWidth) / cols
	h := w / 1.6 / 2

	margin := CmdX(w)
	newLine := CmdNewLine(h)

	return BuildWithCommands(rl.NewVector2(w, h),
		BNormal, BBomb, BNormal, margin, margin, BNormal, BBomb, BNormal, newLine,
		BNormal3, BNormal, BNormal3, margin, margin, BNormal, BNormal3, BNormal, newLine,
		BUnbreakable, BBomb, BUnbreakable, BUnbreakable, BUnbreakable, BUnbreakable, BBomb, BUnbreakable, newLine,
	)
}

type LevelChainReaction struct {
}

func (l *LevelChainReaction) Name() string {
	return "Chain reaction"
}

func (l *LevelChainReaction) Bricks() []*Brick {
	const cols = 8

	w := float32(screenWidth) / cols
	h := w / 1.6 / 2

	newLine := CmdNewLine(h)

	return BuildWithCommands(rl.NewVector2(w, h),
		BBomb, BNormal2, BBomb, BNormal2, BBomb, BNormal2, BBomb, BNormal2, newLine,
		BNormal2, BBomb, BNormal2, BBomb, BNormal2, BBomb, BNormal2, BBomb, newLine,
		BBomb, BNormal3, BBomb, BNormal3, BBomb, BNormal3, BBomb, BNormal3, newLine,
		BNormal3, BBomb, BNormal3, BBomb, BNormal3, BBomb, BNormal3, BBomb, newLine,
	)
}

type LevelTreasure struct {
}

func (l *LevelTreasure) Name() string {
	return "Treasure"
}

func (l *LevelTreasure) Bricks() []*Brick {
	const cols = 8

	w := float32(screenWidth) / cols
	h := w / 1.6 / 2

	cubicW := h
	cubicH := cubicW

	halfW := w / 2

	// square
	bricks := BuildWithCommands(rl.NewVector2(w, h),
		CmdX(5*w), BNormal, BNormal, BNormal,
		CmdNewLine(h+w*2),
		CmdX(5*w), BNormal, BNormal, BNormal,
	)

	// square walls
	bricks = append(bricks, BuildWithCommands(rl.NewVector2(h, w),
		CmdNewLine(h),
		CmdX(5*w), BNormal, CmdX(3*w-2*h), BNormal, CmdNewLine(w),
		CmdX(5*w), BNormal, CmdX(3*w-2*h), BNormal, CmdNewLine(w),
	)...)

	innerMargin := CmdX(w)
	allBonus := AllBonusTypes()

	bricks = append(bricks, BuildWithCommands(rl.NewVector2(halfW, h),
		CmdNewLine(w),
		CmdX(5*w), innerMargin, NewBrickEx(BBonus, halfW, h, allBonus), NewBrickEx(BBonus, halfW, h, allBonus), CmdNewLine(h),
		CmdX(5*w), innerMargin, NewBrickEx(BBonus, halfW, h, allBonus), NewBrickEx(BBonus, halfW, h, allBonus), CmdNewLine(h),
	)...)

	const circleParts = 30
	circleCenter := rl.Vector2{2 * w, topBarHeight + 2*w}
	radius := 1.6 * w

	for i := 0; i < circleParts; i++ {
		ang := 2 * math.Pi / circleParts * float64(i)

		b := NewBrickEx(BNormal2, cubicW, cubicH, nil)
		b.Pos.X = circleCenter.X + float32(math.Cos(ang))*radius - cubicW/2
		b.Pos.Y = circleCenter.Y + float32(math.Sin(ang))*radius - cubicH/2

		bricks = append(bricks, b)
	}

	b := NewBrickEx(BBonus, w, h, []BonusType{BonusBallFire})
	b.Pos.X = circleCenter.X - w/2
	b.Pos.Y = circleCenter.Y - h
	bricks = append(bricks, b)

	b = NewBrickEx(BBonus, w, h, []BonusType{BonusBallFire})
	b.Pos.X = circleCenter.X - w/2
	b.Pos.Y = circleCenter.Y
	bricks = append(bricks, b)

	return bricks
}

type LevelShootingRange struct {
}

func (l *LevelShootingRange) Name() string {
	return "Shoot!"
}

func (l *LevelShootingRange) Bricks() []*Brick {
	const cols = 8

	w := float32(screenWidth) / cols
	h := w / 1.6 / 2

	halfW := w / 2

	bricks := BuildWithCommands(rl.NewVector2(halfW, halfW),
		BNormal3, CmdX(14*halfW), BNormal2, CmdNewLine(halfW),
		BNormal2, CmdX(14*halfW), BNormal3, CmdNewLine(halfW),
		BNormal3, CmdX(14*halfW), BNormal2, CmdNewLine(halfW),
		BNormal2, CmdX(14*halfW), BNormal3, CmdNewLine(halfW),
	)

	pos := rl.Vector2{halfW, topBarHeight}
	colorFlipFlop := true

	for i := 0; i < 7; i++ {
		for j := 0; j < 14; j++ {
			var b *Brick

			if colorFlipFlop {
				b = NewBrick(BNormal)
			} else {
				b = NewBrick(BNormal2)
			}

			switch {
			case
				i == 0 && j == 4,
				i == 0 && j == 5,
				i == 0 && j == 4+4,
				i == 0 && j == 5+4,
				i == 1 && j == 4,
				i == 1 && j == 5,
				i == 1 && j == 4+4,
				i == 1 && j == 5+4:
				b = NewBrick(BBomb)
			case
				i == 2 && j == 6,
				i == 2 && j == 7,
				i == 3 && j >= 5 && j <= 8,
				i == 4 && j >= 5 && j <= 8,
				i == 5 && j == 5,
				i == 5 && j == 8:
				b = NewBrick(BNormal3)
			case
				i == 6 && j == 1,
				i == 6 && j == 2,
				i == 6 && j == 11,
				i == 6 && j == 12:
				b = NewBrick(BBonus)
				b.BonusTypes = []BonusType{BonusPlatformGun}
			}

			b.Size.X = halfW
			b.Size.Y = h
			b.Pos = pos
			pos.X += b.Size.X
			colorFlipFlop = !colorFlipFlop

			bricks = append(bricks, b)
		}

		colorFlipFlop = !colorFlipFlop
		pos.Y += h
		pos.X = halfW
	}

	return bricks
}
