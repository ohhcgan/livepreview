package utils

import (
	"fmt"
)

const (
	Reset = "\033[0m"
	Bold  = "\033[1m"

	Red     = "\033[31m"
	Green   = "\033[32m"
	Yellow  = "\033[33m"
	Blue    = "\033[34m"
	Magenta = "\033[35m"
	Cyan    = "\033[36m"
	White   = "\033[37m"

	BgRed   = "\033[41m"
	BgGreen = "\033[42m"
	BgBlue  = "\033[44m"

	Clear     = "\033[2J\033[H"
	HardClear = "\x1b[3J\x1b[2J\x1b[H"
)

func LineDeletion(line string) {
	fmt.Printf("%s- %s%s\n", Red, line, Reset)
}

func LineAddition(line string) {
	fmt.Printf("%s+ %s%s\n", Green, line, Reset)
}

func LineModification(line string) {
	fmt.Printf("%s  %s%s\n", Blue, line, Reset)
}
