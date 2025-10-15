package piscine

import "unicode"

func Capitalize(s string) string {
    result := []rune{}   // use rune slice for Unicode safety
    inWord := false      // tracks if we are inside a word

    for _, ch := range s {
        if unicode.IsLetter(ch) || unicode.IsDigit(ch) {
            if !inWord {
                // first char of word
                inWord = true
                // capitalize if letter
                if unicode.IsLetter(ch) {
                    ch = unicode.ToUpper(ch)
                }
                // digits stay the same
            } else {
                // inside a word: lowerca
