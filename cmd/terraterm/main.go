package main

import "github.com/codinomello/terraterm-go/internal/game"

func main() {
	g := game.New()
	g.Run()
	g.Shutdown()
}
