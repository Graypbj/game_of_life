package main

import (
	"math/rand"
	"time"

	rl "github.com/gen2brain/raylib-go/raylib"
)

// Conway's Game of Life in Go

const (
	cellSize   = 10
	gridWidth  = 80
	gridHeight = 60
)

func main() {
	// Initialize 2d array grid with random values
	rl.InitWindow(cellSize*gridWidth, cellSize*gridHeight, "Conway's Game of Life")
	defer rl.CloseWindow()

	// Open window with specified width and height
	grid := make([][]bool, gridHeight)
	for y := range grid {
		grid[y] = make([]bool, gridWidth)
	}

	// Randomly populate the grid
	rand.Seed(time.Now().UnixNano())
	for y := range grid {
		for x := range grid[y] {
			grid[y][x] = rand.Float32() < 0.2 // Generate 20% chance of being alive
		}
	}

	// Main game loop
	for !rl.WindowShouldClose() {
		rl.BeginDrawing()
		rl.ClearBackground(rl.Black)

		// Draw cells
		for y := range grid {
			for x := range grid[y] {
				if grid[y][x] {
					rl.DrawRectangle(int32(x*cellSize), int32(y*cellSize), cellSize, cellSize, rl.White)
				}
			}
		}

		rl.EndDrawing()

		// Update grid
		grid = nextGeneration(grid)
		// Control the speed of the simulation
		time.Sleep(100 * time.Millisecond)
	}
}

// nextGeneration computes the next generation of the grid
func nextGeneration(grid [][]bool) [][]bool {
	height := len(grid)
	width := len(grid[0])
	next := make([][]bool, height)
	for y := range next {
		next[y] = make([]bool, width)
		for x := range next[y] {
			alive := grid[y][x]
			neighbors := countNeighbors(grid, x, y)
			if alive {
				next[y][x] = neighbors == 2 || neighbors == 3 // Cell survives if it has 2 or 3 neighbors
			} else {
				next[y][x] = neighbors == 3 // Cell becomes alive if it has exactly 3 neighbors
			}
		}
	}
	return next
}

// countNeighbors counts the number of alive neighbors for a cell at (x, y)
func countNeighbors(grid [][]bool, x, y int) int {
	count := 0
	for dy := -1; dy <= 1; dy++ {
		for dx := -1; dx <= 1; dx++ {
			if dx == 0 && dy == 0 {
				continue // Skip the original cell
			}
			nx, ny := x+dx, y+dy
			if nx >= 0 && nx < len(grid[0]) && ny >= 0 && ny < len(grid) {
				if grid[ny][nx] {
					count++ // Count alive neighbor
				}
			}
		}
	}
	return count
}
