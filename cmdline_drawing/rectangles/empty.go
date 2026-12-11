package rectangles

import (
	"fmt"
)

// Erwartet zwei Seitenlängen `height` und `width`.
// Zeichnet ein Rechteck mit diesen Seitenlängen auf der Konsole.
// Der Rand des Rechtecks soll aus `#`-Zeichen bestehen, der Innenraum soll leer sein.
func DrawEmptyRectangle(height, width int) {
	// TODO

	for line := 0; line <= height; line++ {

		if line == 0 || line == height {

			for k := 1; k <= width; k++ {
				fmt.Print("#")
			}

			fmt.Println()
		}

		if line > 1 && line < height {
			fmt.Print("#")
			for k := 1; k <= width-2; k++ {
				fmt.Print(" ")
			}
			fmt.Println("#")
		}
	}

}

// REMARKS
// - Diese Aufgabe ist eine etwas komplexere Variante der Aufgabe "Gefülltes Rechteck zeichnen".
//   Man geht dabei ähnlich vor, muss allerdings zusätzlich prüfen, ob man sich am Rand des Rechtecks befindet.
