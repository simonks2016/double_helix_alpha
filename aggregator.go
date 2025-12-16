package DoubleHelixAlpha

type TradeAggregator struct {
	Symbol string

	curSecTS int64
	lastPx   float64
	volSum   float64
	count    int64

	inited bool
}

func NewTradeAggregator(symbol string) *TradeAggregator {
	return &TradeAggregator{Symbol: symbol}
}

func floorTo1s(tsMillis int64) int64 {
	return (tsMillis / 1000) * 1000
}

// AddTick：逐笔 -> 1秒聚合。跨秒时 flush 上一秒 bar。
func (a *TradeAggregator) AddTick(t TradeTick) (flushed bool, bar Agg1s) {
	if t.Price <= 0 || t.Size < 0 || t.TS <= 0 {
		return false, Agg1s{}
	}
	secTS := floorTo1s(t.TS)

	if !a.inited {
		a.curSecTS = secTS
		a.lastPx = t.Price
		a.volSum = t.Size
		a.count = 1
		a.inited = true
		return false, Agg1s{}
	}

	// 同一秒：累加
	if secTS == a.curSecTS {
		a.lastPx = t.Price
		a.volSum += t.Size
		a.count++
		return false, Agg1s{}
	}

	// 新的一秒：flush 旧桶，开启新桶
	if secTS > a.curSecTS {
		bar = Agg1s{
			Symbol: a.Symbol,
			SecTS:  a.curSecTS,
			LastPx: a.lastPx,
			VolSum: a.volSum,
			Count:  a.count,
		}
		a.curSecTS = secTS
		a.lastPx = t.Price
		a.volSum = t.Size
		a.count = 1
		return true, bar
	}

	// 乱序 tick（secTS < curSecTS）：先丢弃（后续需要可加小缓存重排）
	return false, Agg1s{}
}

// Flush：停止/断流时把最后一个桶吐出来（可选）
func (a *TradeAggregator) Flush() (ok bool, bar Agg1s) {
	if !a.inited || a.count == 0 {
		return false, Agg1s{}
	}
	bar = Agg1s{
		Symbol: a.Symbol,
		SecTS:  a.curSecTS,
		LastPx: a.lastPx,
		VolSum: a.volSum,
		Count:  a.count,
	}
	a.count = 0
	a.volSum = 0
	return true, bar
}
