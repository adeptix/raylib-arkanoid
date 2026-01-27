package main

func main() {
	game := NewGame([]Level{
		&LevelOne{},
		&LevelTwo{},
		&LevelThree{},
	})

	game.SetLevelIdx(0)

	game.Run()
}
