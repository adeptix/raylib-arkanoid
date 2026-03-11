package main

import (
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

type LevelOne struct {
}

func (l *LevelOne) Name() string {
	return "Chess"
}

func (l *LevelOne) Bricks() []*Brick {
	const cols = 8

	w := float32(screenWidth) / cols // 800 -> 8 * 100
	h := w / 1.6 / 2

	margin := CmdX(w)
	newLine := CmdXY(-screenWidth, h)

	return BuildWithCommands(rl.NewVector2(w, h),
		margin, BNormal3, margin, BNormal3, margin, BNormal3, margin, BNormal3, newLine,
		BNormal3, margin, BNormal3, margin, BNormal3, margin, BNormal3, margin, newLine,
		margin, BNormal3, margin, BNormal3, margin, BNormal3, margin, BNormal3, newLine,
		BNormal3, margin, BNormal3, margin, BNormal3, margin, BNormal3, margin, newLine,
	)
}

type LevelTwo struct {
}

func (l *LevelTwo) Name() string {
	return "Steel and Bombs"
}

func (l *LevelTwo) Bricks() []*Brick {
	const cols = 8

	w := float32(screenWidth) / cols
	h := w / 1.6 / 2

	//margin := CmdX(w)
	newLine := CmdNewLine(h)

	return BuildWithCommands(rl.NewVector2(w, h),
		BNormal, BGlass, BNormal2, BGlass, BNormal3, BGlass, BNormal, BGlass, newLine,
		BGlass, BNormal, BGlass, BNormal2, BGlass, BNormal3, BGlass, BNormal, newLine,
		BNormal3, BGlass, BNormal, BGlass, BNormal2, BGlass, BNormal3, BGlass, newLine,
	)
}

type LevelThree struct {
}

func (l *LevelThree) Name() string {
	return "Chain reaction"
}

func (l *LevelThree) Bricks() []*Brick {
	const cols = 8

	w := float32(screenWidth) / cols
	h := w / 1.6 / 2

	newLine := CmdNewLine(h)

	return BuildWithCommands(rl.NewVector2(w, h),
		BBomb, BNormal3, BBomb, BNormal3, BBomb, BNormal3, BBomb, BNormal3, newLine,
		BNormal3, BBomb, BNormal3, BBomb, BNormal3, BBomb, BNormal3, BBomb, newLine,
		BBomb, BNormal3, BBomb, BNormal3, BBomb, BNormal3, BBomb, BNormal3, newLine,
		BNormal3, BBomb, BNormal3, BBomb, BNormal3, BBomb, BNormal3, BBomb, newLine,
	)
}
