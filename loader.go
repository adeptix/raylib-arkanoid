package main

import (
	rl "github.com/gen2brain/raylib-go/raylib"
)

const (
	assetsPath = "assets/"
)

func LoadBonuses() {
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
		BonusBallBig:      {Type: BonusBallBig, Size: sizeVec, Texture: bonusBallBigTexture, Name: "ball +size", IsPositive: true, DurationSec: 20},
		BonusBallSmall:    {Type: BonusBallSmall, Size: sizeVec, Texture: bonusBallSmallTexture, Name: "ball -size", IsPositive: false, DurationSec: 20},
		BonusBallFire:     {Type: BonusBallFire, Size: sizeVec, Texture: bonusBallFireTexture, Name: "fireball", IsPositive: true, DurationSec: 10},
		BonusBallMagnet:   {Type: BonusBallMagnet, Size: sizeVec, Texture: bonusBallMagnetTexture, Name: "platform magnet", IsPositive: true, DurationSec: 20},
		BonusBallShield:   {Type: BonusBallShield, Size: sizeVec, Texture: bonusBallShieldTexture, Name: "shield", IsPositive: true, DurationSec: 50},
		BonusPlatformFast: {Type: BonusPlatformFast, Size: sizeVec, Texture: bonusPlatformFastTexture, Name: "ball +speed", IsPositive: true, DurationSec: 20},
		BonusPlatformSlow: {Type: BonusPlatformSlow, Size: sizeVec, Texture: bonusPlatformSlowTexture, Name: "ball -speed", IsPositive: false, DurationSec: 20},
		BonusPlatformGun:  {Type: BonusPlatformGun, Size: sizeVec, Texture: bonusPlatformGunTexture, Name: "platform gun", IsPositive: true, DurationSec: 20},
	}
}

func LoadTexture(fileName string, newWidth, newHeight int32) rl.Texture2D {
	fileName = assetsPath + fileName

	img := rl.LoadImage(fileName)
	defer rl.UnloadImage(img)

	if newWidth > 0 && newHeight > 0 {
		rl.ImageResize(img, newWidth, newHeight)
	}

	texture := rl.LoadTextureFromImage(img)
	if texture.ID == 0 {
		panic("LoadTexture failed, fileName: " + fileName)
	}

	return texture
}
