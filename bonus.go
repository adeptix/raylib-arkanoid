package main

import (
	"fmt"
	"image/color"

	rl "github.com/gen2brain/raylib-go/raylib"
)

type BonusType int

const (
	BonusHpPlus BonusType = iota
	BonusHpMinus
	BonusBallBig
	BonusBallSmall
	BonusBallFire
	BonusBallMagnet
	BonusBallShield
	BonusPlatformFast
	BonusPlatformSlow
	BonusPlatformGun
)

type Bonus struct {
	Pos         rl.Vector2
	Size        rl.Vector2
	Type        BonusType
	Texture     rl.Texture2D
	Name        string
	IsPositive  bool
	DurationSec float32
}

var typeToBonus map[BonusType]Bonus

func InitBonuses() {
	const (
		bonusW = 42
		bonusH = 42
	)

	sizeVec := rl.NewVector2(bonusW, bonusH)

	bonusHpPlusTexture := LoadTexture("bonus_hp_plus256.jpg", bonusW, bonusH)
	bonusHpMinusTexture := LoadTexture("bonus_hp_minus256.jpg", bonusW, bonusH)
	bonusBallBigTexture := LoadTexture("bonus_ball_big256.jpg", bonusW, bonusH)
	bonusBallSmallTexture := LoadTexture("bonus_ball_small256.jpg", bonusW, bonusH)
	bonusBallFireTexture := LoadTexture("bonus_ball_fire256.jpg", bonusW, bonusH)
	bonusBallMagnetTexture := LoadTexture("bonus_ball_magnet256.jpg", bonusW, bonusH)
	bonusBallShieldTexture := LoadTexture("bonus_ball_shield256.jpg", bonusW, bonusH)
	bonusPlatformFastTexture := LoadTexture("bonus_pl_fast256.jpg", bonusW, bonusH)
	bonusPlatformSlowTexture := LoadTexture("bonus_pl_slow256.jpg", bonusW, bonusH)
	bonusPlatformGunTexture := LoadTexture("bonus_pl_gun256.jpg", bonusW, bonusH)

	typeToBonus = map[BonusType]Bonus{
		BonusHpPlus:       {Type: BonusHpPlus, Size: sizeVec, Texture: bonusHpPlusTexture, Name: "+1 HP", IsPositive: true},
		BonusHpMinus:      {Type: BonusHpMinus, Size: sizeVec, Texture: bonusHpMinusTexture, Name: "-1 HP", IsPositive: false},
		BonusBallBig:      {Type: BonusBallBig, Size: sizeVec, Texture: bonusBallBigTexture, Name: "ball +size", IsPositive: true, DurationSec: 10},
		BonusBallSmall:    {Type: BonusBallSmall, Size: sizeVec, Texture: bonusBallSmallTexture, Name: "ball -size", IsPositive: false, DurationSec: 10},
		BonusBallFire:     {Type: BonusBallFire, Size: sizeVec, Texture: bonusBallFireTexture, Name: "fireball", IsPositive: true, DurationSec: 10},
		BonusBallMagnet:   {Type: BonusBallMagnet, Size: sizeVec, Texture: bonusBallMagnetTexture, Name: "platform magnet", IsPositive: true, DurationSec: 10},
		BonusBallShield:   {Type: BonusBallShield, Size: sizeVec, Texture: bonusBallShieldTexture, Name: "shield", IsPositive: true, DurationSec: 20},
		BonusPlatformFast: {Type: BonusPlatformFast, Size: sizeVec, Texture: bonusPlatformFastTexture, Name: "ball +speed", IsPositive: true, DurationSec: 20},
		BonusPlatformSlow: {Type: BonusPlatformSlow, Size: sizeVec, Texture: bonusPlatformSlowTexture, Name: "ball -speed", IsPositive: false, DurationSec: 20},
		BonusPlatformGun:  {Type: BonusPlatformGun, Size: sizeVec, Texture: bonusPlatformGunTexture, Name: "platform gun", IsPositive: true, DurationSec: 10},
	}
}

func NewBonus(t BonusType) *Bonus {
	b, ok := typeToBonus[t]
	if !ok {
		panic("invalid bonus type")
	}

	return &b
}

func AllBonusTypes() []BonusType {
	ts := make([]BonusType, 0, len(typeToBonus))
	for t := range typeToBonus {
		ts = append(ts, t)
	}

	return ts
}

func (b *Bonus) Update(dt float32) {
	const velocityY = 220

	b.Pos.Y += velocityY * dt
}

func (b *Bonus) Draw() {
	rl.DrawTextureV(b.Texture, b.Pos, rl.White)
	rl.DrawRectangleLinesEx(b.Rect(), 2, b.BorderColor())
}

func (b *Bonus) Rect() rl.Rectangle {
	return rl.NewRectangle(b.Pos.X, b.Pos.Y, b.Size.X, b.Size.Y)
}

func (b *Bonus) BorderColor() color.RGBA {
	if b.IsPositive {
		return colorDarkTeal
	} else {
		return colorOxidizedIron
	}
}

type BonusView struct {
	Pos   rl.Vector2
	Size  rl.Vector2
	Bonus *Bonus
	Timer *Timer
}

func NewBonusView(bonus *Bonus) *BonusView {
	return &BonusView{
		Pos:   rl.Vector2{},
		Size:  bonus.Size,
		Bonus: bonus,
		Timer: NewTimer(bonus.DurationSec),
	}
}

func (b *BonusView) Update(dt float32) {
	b.Timer.UpdateSec(dt)
}

func (b *BonusView) Draw() {
	rl.DrawTextureV(b.Bonus.Texture, b.Pos, rl.White)
	rl.DrawRectangleLinesEx(b.Rect(), 3, b.Bonus.BorderColor())

	rl.DrawText(fmt.Sprintf("%f", b.Timer.Progress()), int32(b.Pos.X+5), int32(b.Pos.Y+5), 11, rl.Black)

	//todo: progress rectangle
}

func (b *BonusView) Rect() rl.Rectangle {
	return rl.NewRectangle(b.Pos.X, b.Pos.Y, b.Size.X, b.Size.Y)
}
