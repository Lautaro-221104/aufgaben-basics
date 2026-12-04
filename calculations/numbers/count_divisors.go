package numbers

// Erwartet eine Zahl n >= 1 und liefert die Anzahl der Teiler dieser Zahl zurück.
func CountDivisors(n int) int {
	// TODO
	var Teiler_Zahl int
	for i := 1; i <= n; i++ {

		if n%i == 0 {
			Teiler_Zahl++
		}

	}
	return Teiler_Zahl
}
