package sat

import "testing"

func TestNumericVsAnalyticSlope(t *testing.T) {
	for _, T := range []float64{0, 10, 25, 40} {
		num := NumericPsatSlope(T)
		ana := MagnusSlope(T)
		if num <= 0 || ana <= 0 {
			t.Fatalf("slope must be positive at T=%v", T)
		}
		rel := (num - ana) / ana
		if rel > 0.01 || rel < -0.01 {
			t.Errorf("numeric and analytic slope differ >1%% at T=%v: num=%v ana=%v", T, num, ana)
		}
	}
}

func TestInverseCrossCheck(t *testing.T) {
	pv := MagnusPsat(18.0)
	ok, err := InverseCrossCheck(pv, 18.0, 1e-4)
	if err != nil {
		t.Fatalf("cross check error: %v", err)
	}
	if !ok {
		t.Errorf("closed-form and numeric inverse should agree")
	}
}
