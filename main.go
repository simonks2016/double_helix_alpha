package DoubleHelixAlpha

import "math"

type DoubleHelixAlpha struct {
	Symbol string

	// params (seconds)
	WVolSec int // vol EMA window, e.g. 60
	WRefSec int // expected |V| EMA window, e.g. 300
	WTolSec int // gap EWMA var window, e.g. 120

	Eps float64

	// state
	lastTS  int64
	prevPx  float64
	emaVol  float64
	expAbsV float64 // EMA(|V|)

	gapMean float64
	gapVar  float64

	inited bool
}

func NewDoubleHelixAlpha(symbol string, wVol, wRef, wTol int) *DoubleHelixAlpha {
	return &DoubleHelixAlpha{
		Symbol:  symbol,
		WVolSec: wVol,
		WRefSec: wRef,
		WTolSec: wTol,
		Eps:     1e-9,
	}
}

func emaAlpha(wSec int) float64 {
	if wSec <= 1 {
		return 1.0
	}
	return 2.0 / (float64(wSec) + 1.0)
}

func (a *DoubleHelixAlpha) Update(bar Agg1s) DoubleHelixOutput {
	out := DoubleHelixOutput{
		Symbol: bar.Symbol,
		TS:     bar.SecTS,
		Price:  bar.LastPx,
		Volume: bar.VolSum,
		Count:  bar.Count,
	}

	if bar.LastPx <= 0 || bar.VolSum < 0 || bar.SecTS <= 0 {
		return out
	}

	// 防乱序/重复：只接受严格递增的 bar 秒
	if a.inited && bar.SecTS <= a.lastTS {
		return out
	}
	a.lastTS = bar.SecTS

	αVol := emaAlpha(a.WVolSec)
	αRef := emaAlpha(a.WRefSec)
	αTol := emaAlpha(a.WTolSec)

	// init
	if !a.inited {
		a.prevPx = bar.LastPx
		a.emaVol = bar.VolSum
		a.expAbsV = 0
		a.gapMean = 0
		a.gapVar = 0
		a.inited = true
		out.IsValidUpdate = false
		return out
	}

	// real speed: log return
	v := math.Log(bar.LastPx / a.prevPx)
	absV := math.Abs(v)

	// emaVol baseline (do NOT replace real volume; only use as reference)
	a.emaVol = a.emaVol + αVol*(bar.VolSum-a.emaVol)

	volRatio := 0.0
	if a.emaVol > 0 {
		volRatio = bar.VolSum / a.emaVol
	}

	// force shaping
	force := 0.0
	if volRatio > 0 {
		force = math.Log(1.0 + volRatio)
	}

	// expected abs speed baseline
	a.expAbsV = a.expAbsV + αRef*(absV-a.expAbsV)
	expectedAbsV := a.expAbsV

	// gap & tol
	gap := absV - expectedAbsV
	a.gapMean = a.gapMean + αTol*(gap-a.gapMean)
	diff := gap - a.gapMean
	a.gapVar = (1.0-αTol)*a.gapVar + αTol*diff*diff

	tol := math.Sqrt(a.gapVar) + a.Eps
	z := gap / tol

	// update prev
	a.prevPx = bar.LastPx

	out.RealSpeed = v
	out.AbsRealSpeed = absV
	out.EmaVol = a.emaVol
	out.VolRatio = volRatio
	out.Force = force
	out.ExpectedAbsV = expectedAbsV
	out.Gap = gap
	out.Tol = tol
	out.DoubleHelixZ = z
	out.IsValidUpdate = true
	return out
}
