package triangles

import (
	"fmt"
)

// Erwartet eine Seitenlänge `length`.
// Zeichnet ein gleichschenkliges, rechtwinkliges Dreieck mit diesen Seitenlängen auf der Konsole.
// Der rechte Winkel soll links unten liegen und die Seiten sollen
// vertikal bzw. horizontal verlaufen.
// Die Zeichen für Rand und Füllung des Rechtecks werden als Parameter erwartet.
func DrawTriangle(length int, inner, outer string) {
	// TODO
	for line := 0; line <= length; line++ {

		if line < 1 || line == length {

			for column := 1; column <= line-1; column++ {
				fmt.Print(outer)
			}

			fmt.Println(outer)
		}

		if line >= 2 && line < length {
			fmt.Print(outer)
			for column := 1; column <= line-2; column++ {
				fmt.Print(inner)
			}
			fmt.Println(outer)
		}

	}
}
