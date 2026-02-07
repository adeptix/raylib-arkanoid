package main

import (
	rl "github.com/gen2brain/raylib-go/raylib"
)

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

	//margin := CmdX(w)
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

	var bricks []*Brick

	for i := range 8 {
		br := NewBrick(BBonus)
		br.Size.X = w
		br.Size.Y = h
		br.BonusTypes = append(br.BonusTypes, bonusForTest[i%len(bonusForTest)])

		bricks = append(bricks, br)
	}

	var commands []any
	for _, b := range bricks {
		commands = append(commands, b)
	}
	commands = append(commands, newLine)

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
