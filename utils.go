package main

import (
	"math/rand"

	rl "github.com/gen2brain/raylib-go/raylib"
)

const (
	assetsPath   = "assets/"
	texturesPath = assetsPath + "textures/"
	soundsPath   = assetsPath + "sounds/"
)

func LoadTexture(fileName string, newWidth, newHeight int32) rl.Texture2D {
	fileName = texturesPath + fileName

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

type MultiSound struct {
	currentSound int
	maxSounds    int
	sounds       []rl.Sound
}

func LoadMultiSound(fileName string, maxSounds int, volume ...float32) *MultiSound {
	if maxSounds < 1 {
		maxSounds = 1
	}

	sounds := make([]rl.Sound, 0, maxSounds)
	sounds = append(sounds, rl.LoadSound(soundsPath+fileName))

	if len(volume) > 0 {
		rl.SetSoundVolume(sounds[0], volume[0])
	}

	for range maxSounds - 1 {
		sounds = append(sounds, rl.LoadSoundAlias(sounds[0]))
	}

	return &MultiSound{
		currentSound: 0,
		maxSounds:    maxSounds,
		sounds:       sounds,
	}
}

func PlayMultiSound(ms *MultiSound) {
	rl.PlaySound(ms.sounds[ms.currentSound])
	ms.currentSound++

	if ms.currentSound >= ms.maxSounds {
		ms.currentSound = 0
	}
}

func UnloadMultiSound(ms *MultiSound) {
	for i := len(ms.sounds) - 1; i >= 0; i-- {
		if i == 0 {
			rl.UnloadSound(ms.sounds[i])
		} else {
			rl.UnloadSoundAlias(ms.sounds[i])
		}
	}
}

func easeOutQuad(x float32) float32 {
	return 1 - (1-x)*(1-x)
}

func easeInOutCubic(x float32) float32 {
	if x < 0.5 {
		return 4 * x * x * x
	} else {
		return 1 - (-2*x+2)*(-2*x+2)*(-2*x+2)/2
	}
}

func randFloat(min float32, max float32) float32 {
	return rand.Float32()*(max-min) + min
}

func randElement[Slice ~[]E, E any](s Slice) E {
	return s[rand.Intn(len(s))]
}

func randElementWeighted[Slice ~[]E, E any](s Slice, weights ...int) E {
	if len(weights) != len(s) {
		panic("randElementWeighted: invalid weights")
	}

	sum := 0
	for _, weight := range weights {
		sum += weight
	}

	r := rand.Intn(sum)

	acc := 0
	for i, w := range weights {
		acc += w
		if r < acc {
			return s[i]
		}
	}

	return s[len(s)-1]
}
