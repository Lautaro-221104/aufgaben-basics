package numbers

// Erwartet eine Zahl n und prüft, ob n eine Primzahl ist.
func IsPrime(n int) bool {
	// TODO

	Teiler_Zahl := CountDivisors(n)
	if Teiler_Zahl == 2 {
		return true
	}
	return false
}
