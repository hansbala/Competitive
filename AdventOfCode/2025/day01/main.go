package main

import (
	"fmt"
	"os"
	"strconv"
	"strings"
)

func main() {
	part2()
}

func part2() {
	fileBytes, err := os.ReadFile("./input.txt")
	if err != nil {
		panic(err)
	}
	lines := strings.Split(string(fileBytes), "\n")

	pos := 50
	ans := 0
	for _, move := range lines {
		if len(move) == 0 {
			continue
		}
		dir := move[0]
		strAmt := move[1:]
		amt, err := strconv.Atoi(strAmt)
		if err != nil {
			panic(err)
		}

		if amt >= 100 {
			ans += (amt / 100)
			amt = amt % 100
		}

		switch dir {
		case 'L':
			if amt > pos {
				ans += 1
				pos = 100 - (amt - pos)
			} else {
				pos -= amt
			}
		case 'R':
			if amt + pos >= 100 {
				ans += 1
				pos = pos - 100 + amt
			} else {
				pos += amt
			}
		default:
			panic("unknown move")
		}
		fmt.Printf("after move %s pos %d ans %d\n", move, pos, ans)
	}
	fmt.Printf("ans: %d\n", ans)
}

func _part1() {
	fileBytes, err := os.ReadFile("./input.txt")
	if err != nil {
		panic(err)
	}
	lines := strings.Split(string(fileBytes), "\n")

	pos := 50
	ans := 0
	for _, move := range lines {
		if len(move) == 0 {
			continue
		}
		dir := move[0]
		strAmt := move[1:]
		amt, err := strconv.Atoi(strAmt)
		if err != nil {
			panic(err)
		}
		switch dir {
		case 'L':
			pos = (pos - amt) % 100
		case 'R':
			pos = (pos + amt) % 100
		default:
			panic("unknown move")
		}
		if pos == 0 {
			ans += 1
		}
	}
	fmt.Printf("ans: %d\n", ans)
}
