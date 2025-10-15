package piscine

import (
	"github.com/01-edu/z01"
	"math"
)

func PrintNbrBase(nbr int, base string) {
	if !isValidBase(base) {
		printString("NV")
		r
