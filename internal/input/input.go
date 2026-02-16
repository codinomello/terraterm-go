package input

type Input chan byte

func New() Input {
	return make(Input, 32)
}

func (i Input) Poll() (byte, bool) {
	select {
	case key := <-i:
		return key, true
	default:
		return 0, false
	}
}
