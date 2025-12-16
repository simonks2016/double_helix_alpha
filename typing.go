package DoubleHelixAlpha

type TradeTick struct {
	Symbol string
	Price  float64
	Size   float64 // 本笔成交量
	TS     int64   // 毫秒时间戳（交易所成交时间）
}

type Agg1s struct {
	Symbol string
	SecTS  int64   // 该秒起始时间戳（毫秒）：floor(ts/1000)*1000
	LastPx float64 // 该秒最后成交价
	VolSum float64 // 该秒累计成交量
	Count  int64   // 该秒成交笔数
}

type DoubleHelixOutput struct {
	Symbol string
	TS     int64 // 1s bar 的 SecTS（毫秒）

	Price  float64
	Volume float64
	Count  int64

	RealSpeed    float64 // ln(p_t/p_{t-1})
	AbsRealSpeed float64 // |RealSpeed|

	EmaVol        float64 // 成交量基准 EMA
	VolRatio      float64 // Volume / EmaVol
	Force         float64 // ln(1+VolRatio)
	ExpectedAbsV  float64 // 预期 |V| 的 EMA
	Gap           float64 // |V| - ExpectedAbsV
	Tol           float64 // sqrt(gapVar)+eps
	DoubleHelixZ  float64 // Gap/Tol
	IsValidUpdate bool
}
