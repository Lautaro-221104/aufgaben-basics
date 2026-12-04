package rectangles

import "fmt"

// Erwartet eine Seitenlänge `length`.
// Zeichnet ein Quadrat mit dieser Seitenlänge auf der Konsole.
// Das Quadrat soll komplett mit `#`-Zeichen gefüllt sein.
func DrawSolidSquare(length int) {
	// TODO

	for i := 1; i <= length; i++ {

		for i := 1; i <= length; i++ {
			fmt.Print("#")
		}
		fmt.Println()

	}

}
