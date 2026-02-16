package player

type Player struct {
	X int
	Y int
}

func New(x, y int) *Player {
	return &Player{X: x, Y: y}
}
