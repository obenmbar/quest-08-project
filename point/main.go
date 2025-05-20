package main

import (
	"strconv"

	"github.com/01-edu/z01"
)

type point struct {
	x int
	y int
}

func setPoint(ptr *point) {
	ptr.x = 33
	ptr.y = 34
}

func main() {
	points := &point{}

	setPoint(points)

	s := "x = " + strconv.Itoa(points.x) + ", y = " + strconv.Itoa(points.y)

	for _, v := range s {
		z01.PrintRune(v)
	}
	z01.PrintRune('\n')
}
