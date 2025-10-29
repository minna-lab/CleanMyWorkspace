package main

import (
	"fmt"

	mw "github.com/Mentor-Paris/CleanMyWorkspace"
	"github.com/minna-lab/CleanMyWorkspace/Clean"
)

func printWorkspace(workspace *[][]*string) {
	for _, row := range *workspace {
		fmt.Print("|")
		for _, cell := range row {
			if cell == nil {
				fmt.Print("nil|")
			} else {
				fmt.Print(*cell + "|")
			}
		}
	}
	fmt.Printf(" ]\n")

}

func main() {

	workspace := mw.GenererateWorkSpace()
	fmt.Println("{ ÉTAT INITIAL DU SOUK (sale) }")
	printWorkspace(workspace)

	Clean.CleanWorkSpace(workspace)
	fmt.Println("\n{ [SOUK APRES NETTOYAGE (propre) }")
	printWorkspace(workspace)
}
