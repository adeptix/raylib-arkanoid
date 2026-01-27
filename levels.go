package main

import (
	rl "github.com/gen2brain/raylib-go/raylib"
)

type LevelOne struct {
}

func (l *LevelOne) Name() string {
	return "Chess"
}

func (l *LevelOne) Bricks() []*Brick {
	const cols = 8

	w := float32(gScreenWidth) / cols // 800 -> 8 * 100
	h := w / 1.6 / 2

	margin := MX(w)
	newLine := MXY(-gScreenWidth, h)

	return BuildWithCommands(rl.NewVector2(w, h),
		margin, Wood, margin, Wood, margin, Wood, margin, Wood, newLine,
		Wood, margin, Wood, margin, Wood, margin, Wood, margin, newLine,
		margin, Wood, margin, Wood, margin, Wood, margin, Wood, newLine,
		Stone, margin, Stone, margin, Stone, margin, Stone, margin, newLine,
	)
}

type LevelTwo struct {
}

func (l *LevelTwo) Name() string {
	return "Steel and Bombs"
}

func (l *LevelTwo) Bricks() []*Brick {
	const cols = 8

	w := float32(gScreenWidth) / cols
	h := w / 1.6 / 2

	//margin := MX(w)
	newLine := MXY(-gScreenWidth, h)

	return BuildWithCommands(rl.NewVector2(w, h),
		Glass, Glass, Glass, Glass, Glass, Glass, Glass, Glass, newLine,
		Steel, Steel, Steel, Bomb, Bomb, Steel, Steel, Steel, newLine,
		Steel, Bomb, Steel, Steel, Steel, Steel, Bomb, Steel, newLine,
	)
}

type LevelThree struct {
}

func (l *LevelThree) Name() string {
	return "Chain reaction"
}

func (l *LevelThree) Bricks() []*Brick {
	const cols = 8

	w := float32(gScreenWidth) / cols
	h := w / 1.6 / 2

	newLine := MXY(-gScreenWidth, h)

	return BuildWithCommands(rl.NewVector2(w, h),
		Bomb, Wood, Bomb, Wood, Bomb, Wood, Bomb, Wood, newLine,
		Wood, Bomb, Wood, Bomb, Wood, Bomb, Wood, Bomb, newLine,
		Bomb, Wood, Bomb, Wood, Bomb, Wood, Bomb, Wood, newLine,
		Stone, Bomb, Stone, Bomb, Stone, Bomb, Stone, Bomb, newLine,
	)
}
