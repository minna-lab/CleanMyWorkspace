package main

import (
	"fmt"

	mw "github.com/Mentor-Paris/CleanMyWorkspace"
)

func main() {

	workspace := mw.GenererateWorkSpace()

	for _, row := range *workspace {
		// row est []*string
		fmt.Print("|")
		for _, cell := range row {
			if cell == nil {
				fmt.Print("nil|")
			} else {
				fmt.Print(*cell + "|")
			}
		}
		fmt.Println()
	}
}
