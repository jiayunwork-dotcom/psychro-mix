package state

import (
	"math"
	"testing"
)

func TestRigorousVsCarrierWetBulb(t *testing.T) {
	r, err := DeriveRH(25, 101.325, 0.5)
	if err != nil {
		t.Fatalf("derive error: %v", err)
	}
	ok, err := RigorousVsCarrier(r.T, r.W, r.P, 0.5)
	if err != nil {
		t.Fatalf("cross check error: %v", err)
	}
	if !ok {
		t.Errorf("rigorous and Carrier wet bulbs should agree within 0.5C")
	}
}

func TestRigorousWetBulbBetween(t *testing.T) {
	r, err := DeriveRH(25, 101.325, 0.5)
	if err != nil {
		t.Fatalf("derive error: %v", err)
	}
	twb, err := RigorousWetBulb(r.T, r.W, r.P)
	if err != nil {
		t.Fatalf("rigorous wet bulb error: %v", err)
	}
	if twb <= r.Tdew || twb >= r.T {
		t.Errorf("rigorous wet bulb must lie between dew point and dry bulb: %v", twb)
	}
}

func TestSaturationTable(t *testing.T) {
	rows := SaturationTable(0, 30, 10, 101.325)
	if len(rows) != 4 {
		t.Fatalf("expected 4 table rows, got %v", len(rows))
	}
	if rows[0].Ws >= rows[len(rows)-1].Ws {
		t.Errorf("saturation humidity ratio must increase with temperature")
	}
	interp := rows.WsAt(5)
	if math.IsNaN(interp) {
		t.Errorf("interpolation returned NaN")
	}
}
