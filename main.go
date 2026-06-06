package main

import (
	"bytes"
	"fmt"
	"image/color"
	"log"

	"github.com/hajimehoshi/ebiten/v2"
	"github.com/hajimehoshi/ebiten/v2/examples/resources/fonts"
	"github.com/hajimehoshi/ebiten/v2/inpututil"
	"github.com/hajimehoshi/ebiten/v2/text/v2"
)

const (
	screenWidth  = 640
	screenHeight = 480
	cellSize     = 16
	mapWidth     = screenWidth / cellSize
	mapHeight    = screenHeight / cellSize
	speed        = 5
)

const (
	_ = iota
	WALL
	PLAYER
	FOOD
)

type GameStatus int

const (
	IN_PROGRESS GameStatus = iota
	WIN
	GAME_OVER
)

var (
	BACKGROUND_COLOR = color.RGBA{136, 131, 133, 255}
	WALL_COLOR       = color.RGBA{66, 66, 66, 255}
	PLAYER_COLOR     = color.RGBA{150, 0, 0, 255}
	FOOD_COLOR       = color.RGBA{0, 150, 0, 255}
)

type Vector2d struct {
	x, y int
}

func isValidCoordinates(p Vector2d, grid [mapHeight][mapWidth]int) bool {
	return 0 <= p.x && p.x < mapWidth &&
		0 <= p.y && p.y < mapHeight &&
		grid[p.y][p.x] != WALL &&
		grid[p.y][p.x] != PLAYER
}

type Game struct {
	grid          [mapHeight][mapWidth]int
	gridImg       *ebiten.Image
	player        Vector2d
	direction     Vector2d
	foodCounter   int
	tick          int
	scoreTextFace *text.GoTextFace
	status        GameStatus
}

func (g *Game) Update() error {
	if g.status != IN_PROGRESS {
		return nil
	}

	if inpututil.IsKeyJustPressed(ebiten.KeyArrowUp) {
		g.direction = Vector2d{x: 0, y: -1}
	} else if inpututil.IsKeyJustPressed(ebiten.KeyArrowRight) {
		g.direction = Vector2d{x: 1, y: 0}
	} else if inpututil.IsKeyJustPressed(ebiten.KeyArrowDown) {
		g.direction = Vector2d{x: 0, y: 1}
	} else if inpututil.IsKeyJustPressed(ebiten.KeyArrowLeft) {
		g.direction = Vector2d{x: -1, y: 0}
	}

	g.tick++
	if g.tick%speed != 0 {
		return nil
	}

	nextPos := Vector2d{x: g.player.x + g.direction.x, y: g.player.y + g.direction.y}
	if !isValidCoordinates(nextPos, g.grid) {
		g.status = GAME_OVER
		return nil
	}

	if g.grid[nextPos.y][nextPos.x] == FOOD {
		g.foodCounter--

		if g.foodCounter == 0 {
			g.status = WIN
		}
	}

	g.grid[nextPos.y][nextPos.x] = g.grid[g.player.y][g.player.x]
	g.gridImg.Set(nextPos.x, nextPos.y, PLAYER_COLOR)
	g.grid[g.player.y][g.player.x] = 0
	g.gridImg.Set(g.player.x, g.player.y, BACKGROUND_COLOR)
	g.player = nextPos

	return nil
}

func (g *Game) Draw(screen *ebiten.Image) {
	opts := &ebiten.DrawImageOptions{}
	if g.status != IN_PROGRESS {
		opts.ColorScale.ScaleAlpha(0.4)
	}
	opts.GeoM.Scale(float64(cellSize), float64(cellSize))
	screen.DrawImage(g.gridImg, opts)

	switch g.status {
	case IN_PROGRESS:
		scoreMsg := fmt.Sprintf("Food: %d", g.foodCounter)
		textWidth, _ := text.Measure(scoreMsg, g.scoreTextFace, 0)
		textOpts := &text.DrawOptions{}
		textOpts.GeoM.Translate(float64(screenWidth)-textWidth-20, 20)
		textOpts.ColorScale.ScaleWithColor(color.Black)
		text.Draw(screen, scoreMsg, g.scoreTextFace, textOpts)
	case GAME_OVER:
		msg := "Game Over"
		textWidth, textHeight := text.Measure(msg, g.scoreTextFace, 0)
		textOpts := &text.DrawOptions{}
		textOpts.GeoM.Translate(float64(screenWidth)/2-textWidth/2, screenHeight/2-textHeight/2)
		textOpts.ColorScale.ScaleWithColor(color.RGBA{255, 0, 0, 255})
		text.Draw(screen, msg, g.scoreTextFace, textOpts)
	case WIN:
		msg := "Win"
		textWidth, textHeight := text.Measure(msg, g.scoreTextFace, 0)
		textOpts := &text.DrawOptions{}
		textOpts.GeoM.Translate(float64(screenWidth)/2-textWidth/2, screenHeight/2-textHeight/2)
		textOpts.ColorScale.ScaleWithColor(color.RGBA{48, 200, 43, 255})
		text.Draw(screen, msg, g.scoreTextFace, textOpts)
	}

}

func (g *Game) Layout(outsideWidth, outsideHeight int) (int, int) {
	return screenWidth, screenHeight
}

func main() {
	grid := [mapHeight][mapWidth]int{
		{1, 1, 1, 1, 1, 1, 1, 1, 1, 1, 1, 1, 1, 1, 1, 1, 1, 1, 1, 1, 1, 1, 1, 1, 1, 1, 1, 1, 1, 1, 1, 1, 1, 1, 1, 1, 1, 1, 1, 1},
		{1, 0, 0, 0, 0, 0, 0, 0, 0, 0, 0, 0, 0, 0, 0, 0, 0, 0, 0, 0, 0, 0, 0, 0, 0, 0, 0, 0, 0, 0, 0, 0, 0, 0, 0, 0, 0, 0, 0, 1},
		{1, 0, 0, 2, 0, 0, 0, 0, 0, 0, 0, 0, 0, 0, 0, 0, 0, 0, 0, 0, 0, 0, 0, 0, 0, 0, 0, 0, 0, 0, 0, 0, 0, 0, 0, 0, 0, 0, 0, 1},
		{1, 0, 0, 0, 0, 0, 0, 0, 0, 0, 0, 0, 0, 0, 0, 0, 0, 0, 0, 0, 0, 0, 0, 0, 0, 0, 0, 0, 0, 0, 0, 0, 0, 0, 0, 0, 0, 0, 0, 1},
		{1, 0, 0, 0, 0, 0, 0, 0, 0, 0, 0, 0, 0, 3, 0, 0, 0, 0, 0, 0, 0, 0, 0, 0, 0, 0, 0, 0, 0, 0, 0, 0, 0, 0, 0, 0, 0, 0, 0, 1},
		{1, 0, 0, 0, 0, 1, 1, 1, 1, 0, 0, 0, 0, 0, 0, 0, 0, 0, 0, 0, 0, 0, 0, 0, 0, 0, 0, 1, 1, 0, 0, 0, 0, 0, 1, 1, 1, 1, 0, 1},
		{1, 0, 0, 0, 0, 0, 0, 0, 0, 1, 0, 0, 0, 0, 0, 0, 0, 0, 0, 0, 0, 0, 0, 0, 0, 0, 0, 1, 1, 0, 0, 0, 0, 0, 0, 0, 0, 1, 0, 1},
		{1, 0, 0, 0, 0, 1, 0, 3, 0, 1, 0, 0, 0, 0, 0, 0, 0, 0, 0, 0, 0, 0, 0, 0, 0, 0, 0, 0, 0, 0, 0, 3, 0, 0, 0, 0, 0, 1, 0, 1},
		{1, 0, 0, 0, 0, 1, 1, 1, 0, 1, 0, 0, 0, 0, 0, 0, 0, 0, 0, 0, 0, 0, 0, 0, 0, 0, 0, 0, 0, 0, 0, 0, 0, 0, 0, 0, 0, 1, 0, 1},
		{1, 0, 0, 0, 0, 0, 0, 0, 0, 0, 0, 0, 0, 0, 0, 0, 0, 0, 0, 0, 0, 0, 0, 0, 0, 0, 0, 0, 0, 0, 0, 0, 0, 0, 1, 1, 1, 1, 0, 1},
		{1, 0, 0, 0, 0, 0, 0, 0, 0, 0, 0, 0, 0, 0, 0, 3, 0, 0, 0, 0, 0, 0, 0, 0, 0, 0, 0, 0, 0, 0, 0, 0, 0, 0, 0, 0, 0, 0, 0, 1},
		{1, 0, 0, 0, 0, 0, 0, 0, 0, 0, 0, 0, 0, 0, 0, 0, 0, 0, 0, 0, 0, 0, 0, 0, 0, 0, 0, 0, 0, 0, 0, 0, 0, 0, 0, 0, 0, 0, 0, 1},
		{1, 0, 0, 0, 0, 0, 0, 0, 0, 0, 0, 0, 0, 0, 0, 0, 0, 0, 0, 1, 1, 0, 0, 0, 0, 0, 0, 0, 0, 0, 0, 0, 0, 0, 0, 0, 0, 0, 0, 1},
		{1, 0, 0, 0, 0, 0, 0, 0, 0, 0, 0, 0, 0, 0, 0, 0, 0, 0, 0, 1, 1, 0, 0, 0, 0, 0, 0, 0, 0, 0, 0, 0, 0, 0, 0, 0, 0, 0, 0, 1},
		{1, 0, 0, 0, 0, 0, 0, 0, 0, 0, 0, 0, 0, 0, 0, 1, 1, 1, 1, 1, 1, 1, 1, 1, 1, 0, 0, 0, 0, 0, 0, 0, 0, 0, 0, 0, 0, 0, 0, 1},
		{1, 0, 0, 0, 0, 0, 0, 0, 0, 0, 0, 0, 0, 0, 0, 0, 0, 0, 0, 1, 1, 0, 0, 0, 0, 0, 0, 0, 0, 0, 0, 0, 0, 0, 0, 0, 0, 0, 0, 1},
		{1, 0, 0, 0, 0, 0, 1, 1, 1, 1, 0, 0, 0, 0, 0, 0, 0, 0, 0, 1, 1, 0, 0, 0, 0, 0, 0, 0, 0, 0, 0, 0, 0, 0, 0, 0, 0, 0, 0, 1},
		{1, 0, 3, 0, 0, 0, 1, 0, 0, 0, 0, 0, 0, 0, 0, 0, 0, 0, 0, 0, 0, 0, 0, 0, 0, 0, 3, 0, 0, 0, 0, 0, 0, 0, 0, 0, 0, 0, 0, 1},
		{1, 0, 0, 0, 0, 0, 1, 0, 0, 0, 0, 0, 0, 0, 0, 0, 0, 0, 0, 0, 0, 0, 0, 0, 0, 0, 0, 0, 0, 0, 0, 0, 0, 0, 0, 0, 0, 0, 0, 1},
		{1, 0, 0, 0, 0, 0, 1, 0, 0, 0, 0, 0, 0, 0, 0, 0, 0, 0, 0, 0, 0, 0, 0, 0, 0, 0, 0, 0, 0, 0, 0, 0, 0, 0, 0, 0, 0, 0, 0, 1},
		{1, 0, 0, 0, 0, 0, 0, 0, 0, 0, 0, 0, 0, 0, 0, 0, 0, 0, 0, 0, 0, 0, 0, 0, 0, 0, 1, 1, 1, 0, 0, 0, 0, 0, 0, 0, 0, 0, 0, 1},
		{1, 0, 0, 0, 0, 0, 0, 0, 0, 0, 0, 0, 1, 1, 0, 0, 0, 0, 0, 0, 0, 0, 0, 0, 0, 0, 0, 0, 0, 0, 0, 0, 0, 0, 0, 0, 3, 0, 0, 1},
		{1, 0, 0, 0, 0, 0, 0, 0, 0, 0, 0, 0, 1, 1, 0, 0, 0, 0, 0, 0, 0, 0, 0, 0, 1, 0, 3, 0, 0, 0, 0, 0, 0, 0, 0, 0, 0, 0, 0, 1},
		{1, 0, 0, 0, 0, 0, 0, 0, 0, 0, 0, 0, 0, 0, 0, 0, 0, 0, 0, 0, 0, 0, 0, 0, 1, 1, 0, 1, 1, 0, 0, 0, 0, 0, 0, 0, 0, 0, 0, 1},
		{1, 0, 0, 0, 0, 0, 0, 0, 3, 0, 0, 0, 0, 0, 0, 0, 0, 0, 0, 0, 0, 0, 0, 0, 0, 0, 0, 0, 0, 0, 0, 0, 0, 0, 0, 0, 0, 0, 0, 1},
		{1, 0, 0, 0, 0, 0, 0, 0, 0, 0, 0, 0, 0, 0, 0, 0, 0, 0, 0, 0, 0, 0, 0, 0, 0, 0, 0, 0, 0, 0, 0, 0, 0, 0, 0, 0, 0, 0, 0, 1},
		{1, 0, 0, 0, 0, 0, 0, 0, 0, 0, 0, 0, 0, 0, 0, 0, 0, 0, 0, 0, 0, 0, 0, 0, 0, 0, 0, 0, 0, 0, 0, 0, 0, 3, 0, 0, 0, 0, 0, 1},
		{1, 0, 0, 0, 0, 0, 0, 0, 0, 0, 0, 0, 0, 0, 0, 0, 0, 0, 0, 0, 0, 0, 0, 0, 0, 0, 0, 0, 0, 0, 0, 0, 0, 0, 0, 0, 0, 0, 0, 1},
		{1, 0, 0, 0, 0, 0, 0, 0, 0, 0, 0, 0, 0, 0, 0, 0, 0, 0, 0, 0, 0, 0, 0, 0, 0, 0, 0, 0, 0, 0, 0, 0, 0, 0, 0, 0, 0, 0, 0, 1},
		{1, 1, 1, 1, 1, 1, 1, 1, 1, 1, 1, 1, 1, 1, 1, 1, 1, 1, 1, 1, 1, 1, 1, 1, 1, 1, 1, 1, 1, 1, 1, 1, 1, 1, 1, 1, 1, 1, 1, 1},
	}
	playerX, playerY := 0, 0
	foodCounter := 0
	gridImg := ebiten.NewImage(mapWidth, mapHeight)
	gridImg.Fill(BACKGROUND_COLOR)
	for y := range mapHeight {
		for x := range mapWidth {
			switch grid[y][x] {
			case WALL:
				gridImg.Set(x, y, WALL_COLOR)
			case PLAYER:
				gridImg.Set(x, y, PLAYER_COLOR)
				playerX = x
				playerY = y
			case FOOD:
				gridImg.Set(x, y, FOOD_COLOR)
				foodCounter++
			}
		}
	}

	faceSource, err := text.NewGoTextFaceSource(bytes.NewReader(fonts.MPlus1pRegular_ttf))
	if err != nil {
		log.Fatal(err)
	}
	scoreTextFace := &text.GoTextFace{
		Source: faceSource,
		Size:   32,
	}

	game := &Game{
		gridImg:       gridImg,
		grid:          grid,
		player:        Vector2d{x: playerX, y: playerY},
		direction:     Vector2d{x: 1, y: 0},
		foodCounter:   foodCounter,
		scoreTextFace: scoreTextFace,
	}

	ebiten.SetWindowSize(screenWidth, screenHeight)

	if err := ebiten.RunGame(game); err != nil {
		log.Fatal(err)
	}
}
