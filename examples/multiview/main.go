package main

import (
	spotraygo "github.com/chetan0402/SpotRay-go"
	rl "github.com/gen2brain/raylib-go/raylib"
)

var view1 = spotraygo.State{
	Options: []spotraygo.Item{
		{Key: "key1", Value: "value1"},
	},
	Keybinds:      map[int32]func(*spotraygo.App){},
	SearchTerm:    "",
	SelectedIndex: 0,
}

var view2 = spotraygo.State{
	Options: []spotraygo.Item{
		{Key: "key1", Value: "value1"},
		{Key: "key2", Value: "value2"},
	},
	Keybinds:      map[int32]func(*spotraygo.App){},
	SearchTerm:    "",
	SelectedIndex: 0,
}

func main() {
	view1.Keybinds[rl.KeyEnter] = func(a *spotraygo.App) {
		a.SetState(&view2)
	}
	view2.Keybinds[rl.KeyEnter] = func(a *spotraygo.App) {
		a.SetState(&view1)
	}
	a := spotraygo.NewApp()
	a.SetState(&view1)
	a.Start()
}
