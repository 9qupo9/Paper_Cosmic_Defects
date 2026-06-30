package main

import (
	"fmt"
	"log"
	"math"

	"gonum.org/v1/plot"
	"gonum.org/v1/plot/plotter"
	"gonum.org/v1/plot/plotutil"
	"gonum.org/v1/plot/vg"
)

// Spherical Bessel function of the second order j_2(x)
func j2(x float64) float64 {
	if x == 0 {
		return 0
	}
	term1 := (3.0/(x*x) - 1.0) * math.Sin(x) / x
	term2 := 3.0 * math.Cos(x) / (x * x)
	return term1 - term2
}

func main() {
	p := plot.New()

	p.Title.Text = "CMB Polarization: B-mode Power Spectrum from Cosmic Strings"
	p.X.Label.Text = "Multipole moment (l)"
	p.Y.Label.Text = "D_l^BB [muK^2] (Log Scale)"

	p.Y.Scale = plot.LogScale{}
	p.Y.Tick.Marker = plot.LogTicks{}

	ptsInflation := make(plotter.XYs, 500)
	ptsStrings := make(plotter.XYs, 500)

	G_mu := 1e-7

	for i := 0; i < 500; i++ {
		l := 2.0 + float64(i)*(1500.0/499.0)

		// 1. Inflationary B-modes (approx peak at l=80)
		inflation := 0.05 * math.Exp(-math.Pow((l-80)/40, 2)) * (l * (l + 1))
		if inflation < 1e-10 {
			inflation = 1e-10
		}
		
		// 2. Cosmic Strings B-modes via Kaiser-Stebbins (Bessel function projection)
		x := l / 100.0
		j_l := j2(x)
		stringsAmp := math.Pow(G_mu*1e7, 2) * (l * (l + 1) * j_l * j_l) / (2 * math.Pi)
		
		// Normalize to make it visible against inflation
		stringsAmp = stringsAmp * 0.1
		if stringsAmp < 1e-10 {
			stringsAmp = 1e-10
		}

		ptsInflation[i].X = l
		ptsInflation[i].Y = inflation

		ptsStrings[i].X = l
		ptsStrings[i].Y = stringsAmp
	}

	err := plotutil.AddLinePoints(p,
		"Inflationary Tensor B-modes (r=0.01)", ptsInflation,
		"Cosmic Strings B-modes (G_mu=10^-7)", ptsStrings,
	)
	if err != nil {
		log.Fatal(err)
	}

	p.X.Min = 2
	p.X.Max = 1500
	p.Y.Min = 1e-4
	p.Y.Max = 100

	filename := "cmb_b_modes.pdf"
	if err := p.Save(8*vg.Inch, 6*vg.Inch, filename); err != nil {
		log.Fatal(err)
	}
	fmt.Printf("Plot saved as %s\n", filename)
}
