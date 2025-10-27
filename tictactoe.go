package main

import (
	"bufio"
	"fmt"
	"os"
	"strconv"
	"strings"
)

type Board [3][3]string

type Game struct {
	board         Board
	currentPlayer string
}

func NewGame() *Game {
	game := &Game{
		currentPlayer: "X",
	}
	// Initialize empty board
	for i := 0; i < 3; i++ {
		for j := 0; j < 3; j++ {
			game.board[i][j] = " "
		}
	}
	return game
}

func (g *Game) PrintBoard() {
	fmt.Println("\n  1   2   3")
	for i := 0; i < 3; i++ {
		fmt.Printf("%d ", i+1)
		for j := 0; j < 3; j++ {
			fmt.Printf(" %s ", g.board[i][j])
			if j < 2 {
				fmt.Print("|")
			}
		}
		fmt.Println()
		if i < 2 {
			fmt.Println("  -----------")
		}
	}
	fmt.Println()
}

func (g *Game) MakeMove(row, col int) bool {
	if row < 0 || row > 2 || col < 0 || col > 2 {
		return false
	}
	if g.board[row][col] != " " {
		return false
	}
	g.board[row][col] = g.currentPlayer
	return true
}

func (g *Game) CheckWin() bool {
	// Check rows
	for i := 0; i < 3; i++ {
		if g.board[i][0] == g.currentPlayer &&
			g.board[i][1] == g.currentPlayer &&
			g.board[i][2] == g.currentPlayer {
			return true
		}
	}

	// Check columns
	for j := 0; j < 3; j++ {
		if g.board[0][j] == g.currentPlayer &&
			g.board[1][j] == g.currentPlayer &&
			g.board[2][j] == g.currentPlayer {
			return true
		}
	}

	// Check diagonals
	if g.board[0][0] == g.currentPlayer &&
		g.board[1][1] == g.currentPlayer &&
		g.board[2][2] == g.currentPlayer {
		return true
	}
	if g.board[0][2] == g.currentPlayer &&
		g.board[1][1] == g.currentPlayer &&
		g.board[2][0] == g.currentPlayer {
		return true
	}

	return false
}

func (g *Game) CheckDraw() bool {
	for i := 0; i < 3; i++ {
		for j := 0; j < 3; j++ {
			if g.board[i][j] == " " {
				return false
			}
		}
	}
	return true
}

func (g *Game) SwitchPlayer() {
	if g.currentPlayer == "X" {
		g.currentPlayer = "O"
	} else {
		g.currentPlayer = "X"
	}
}

func main() {
	reader := bufio.NewReader(os.Stdin)

	fmt.Println("=================================")
	fmt.Println("   三目並べ (Tic-Tac-Toe)")
	fmt.Println("=================================")
	fmt.Println("プレイヤー X と O が交互に打ちます")
	fmt.Println("座標を「行 列」の形式で入力してください (例: 1 2)")
	fmt.Println()

	game := NewGame()

	for {
		game.PrintBoard()
		fmt.Printf("プレイヤー %s のターン\n", game.currentPlayer)
		fmt.Print("行と列を入力してください (例: 1 2): ")

		input, _ := reader.ReadString('\n')
		input = strings.TrimSpace(input)
		parts := strings.Split(input, " ")

		if len(parts) != 2 {
			fmt.Println("エラー: 「行 列」の形式で入力してください")
			continue
		}

		row, err1 := strconv.Atoi(parts[0])
		col, err2 := strconv.Atoi(parts[1])

		if err1 != nil || err2 != nil {
			fmt.Println("エラー: 数字を入力してください")
			continue
		}

		// Convert to 0-indexed
		row--
		col--

		if !game.MakeMove(row, col) {
			fmt.Println("エラー: 無効な位置です。もう一度試してください")
			continue
		}

		if game.CheckWin() {
			game.PrintBoard()
			fmt.Printf("🎉 プレイヤー %s の勝利！\n", game.currentPlayer)
			break
		}

		if game.CheckDraw() {
			game.PrintBoard()
			fmt.Println("引き分けです！")
			break
		}

		game.SwitchPlayer()
	}

	fmt.Println("\nゲーム終了。ありがとうございました！")
}
