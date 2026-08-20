package units

// Pressure unit conversions. The repository's native pressure unit is the
// kilopascal (kPa); every conversion below maps to or from kPa so that the
// saturation and state relations never see anything but kPa.
const (
	PaPerKPa  = 1000.0
	BarPerKPa = 0.01
	AtmPerKPa = 1.0 / 101.325
	MmHgPerKPa = 7.5006168
	PsiPerKPa  = 0.14503774
)

// KPaToPa converts kilopascals to pascals.
func KPaToPa(kpa float64) float64 { return kpa * PaPerKPa }

// PaToKPa converts pascals to kilopascals.
func PaToKPa(pa float64) float64 { return pa / PaPerKPa }

// KPaToBar converts kilopascals to bars.
func KPaToBar(kpa float64) float64 { return kpa * BarPerKPa }

// BarToKPa converts bars to kilopascals.
func BarToKPa(bar float64) float64 { return bar / BarPerKPa }

// KPaToAtm converts kilopascals to standard atmospheres.
func KPaToAtm(kpa float64) float64 { return kpa * AtmPerKPa }

// AtmToKPa converts standard atmospheres to kilopascals.
func AtmToKPa(atm float64) float64 { return atm / AtmPerKPa }

// KPaToMmHg converts kilopascals to millimetres of mercury.
func KPaToMmHg(kpa float64) float64 { return kpa * MmHgPerKPa }

// MmHgToKPa converts millimetres of mercury to kilopascals.
func MmHgToKPa(mmhg float64) float64 { return mmhg / MmHgPerKPa }

// KPaToPsi converts kilopascals to pounds per square inch.
func KPaToPsi(kpa float64) float64 { return kpa * PsiPerKPa }

// PsiToKPa converts pounds per square inch to kilopascals.
func PsiToKPa(psi float64) float64 { return psi / PsiPerKPa }
