package main

func main() {

	game := NewGame([]Level{
		&LevelThree{},
		&LevelOne{},
		&LevelTwo{},
		&LevelThree{},
	})

	game.SetLevelIdx(0)

	game.Run()
}
