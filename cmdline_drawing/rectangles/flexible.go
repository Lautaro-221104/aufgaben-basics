package rectangles

import (
	"fmt"
)

// Erwartet zwei Seitenlängen `height` und `width`.
// Zeichnet ein Rechteck mit diesen Seitenlängen auf der Konsole.
// Die Zeichen für Rand und Füllung des Rechtecks werden als Parameter erwartet.
func DrawRectangle(height, width int, inner, outer string) {
	// TODO
	for line := 0; line <= height; line++ {

		if line == 0 || line == height {

			for k := 1; k <= width; k++ {
				fmt.Print(outer)
			}

			fmt.Println()
		}

		if line > 1 && line < height {
			fmt.Print(outer)
			for k := 1; k <= width-2; k++ {
				fmt.Print(inner)
			}
			fmt.Println(outer)
		}
	}

}

// REMARKS
// - Wenn Sie diese Aufgabe gelöst haben, können Sie die Aufgaben
//   für das Zeichnen von leeren und gefüllten Rechtecken sehr viel einfacher lösen.
