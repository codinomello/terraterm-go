package game

import (
	"bufio"
	"fmt"
	"os"
	"strings"
	"time"

	"golang.org/x/term"

	"github.com/codinomello/terraterm-go/internal/entities/player"
	"github.com/codinomello/terraterm-go/internal/input"
	"github.com/codinomello/terraterm-go/internal/world"
	"github.com/codinomello/terraterm-go/pkg/theme"
)

type Game struct {
	isRunning   bool
	world       *world.World
	player      *player.Player
	input       input.Input
	lastPlayerX int
	lastPlayerY int
}

func New() *Game {
	w := world.New()
	p := player.New(w.Width/2, (w.Height/3)-1)
	i := input.New()
	return &Game{
		isRunning:   true,
		world:       w,
		player:      p,
		input:       i, // pequeno buffer pra não perder teclas
		lastPlayerX: -1,
		lastPlayerY: -1,
	}
}

func (g *Game) Run() {
	oldState, err := term.MakeRaw(int(os.Stdin.Fd()))
	if err != nil {
		fmt.Println("Erro ao entrar em modo raw:", err)
		return
	}
	defer term.Restore(int(os.Stdin.Fd()), oldState)

	// Início: esconde cursor + limpa tela + move para topo
	fmt.Print("\033[?25l\033[2J\033[H")

	go g.listenInput()

	for g.isRunning {
		g.handleInput()

		if g.player.X != g.lastPlayerX || g.player.Y != g.lastPlayerY {
			g.render()
			g.lastPlayerX = g.player.X
			g.lastPlayerY = g.player.Y
		}

		time.Sleep(16 * time.Millisecond)
	}
}

func (g *Game) Shutdown() {
	g.isRunning = false

	fmt.Print("\033[?25h\033[2J\033[H")
	fmt.Println("Jogo encerrado. Até a próxima!")
}

func (g *Game) listenInput() {
	reader := bufio.NewReader(os.Stdin)
	for g.isRunning {
		b, err := reader.ReadByte()
		if err != nil {
			return
		}
		select {
		case g.input <- b:
		default:
			// canal cheio → descarta (raro)
		}
	}
}

func (g *Game) handleInput() {
	if key, ok := g.input.Poll(); ok {
		switch key {
		case 'q', 'Q', 3:
			g.isRunning = false

		case 'a', 'A':
			if g.player.X > 1 {
				g.player.X--
			}

		case 'd', 'D':
			if g.player.X < g.world.Width-2 {
				g.player.X++
			}
		}
	}
}

func (g *Game) render() {
	var sb strings.Builder
	sb.Grow(4096) // pré-aloca ~4KB (ajuste conforme tamanho do mapa)

	sb.WriteString("\033[2J\033[H") // limpa + cursor topo

	sb.WriteString(fmt.Sprintf("%s=== TERRATERM ===%s\r\n", theme.Yellow, theme.Reset))

	for y := 0; y < g.world.Height; y++ {
		for x := 0; x < g.world.Width; x++ {
			if g.player.X == x && g.player.Y == y {
				sb.WriteString(theme.Yellow + "🙂" + theme.Reset)
				continue
			}
			t := g.world.Grid[y][x]
			sb.WriteString(world.TileColors[t] + string(t) + theme.Reset)
		}
		sb.WriteString("\r\n")
	}

	sb.WriteString(fmt.Sprintf("\r\n%sCONTROLES: [A][D] Mover | [Q] Sair%s   ", theme.Bold, theme.Reset))

	// Escreve tudo de uma vez
	fmt.Print(sb.String())

}
