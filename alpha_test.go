package DoubleHelixAlpha

import (
	"fmt"
	"testing"
	"time"
)

func TestNewDoubleHelixAlpha(t *testing.T) {

	agg := NewTradeAggregator("BTCUSDT")
	dh := NewDoubleHelixAlpha("BTCUSDT", 60, 300, 120)

	flushed, bar := agg.AddTick(TradeTick{
		Symbol: "BTCUSDT",
		Price:  86400,
		Size:   0.0056,
		TS:     time.Now().UnixMilli(),
	})
	if !flushed {
		fmt.Println("No Flushed")
		return
	}
	out := dh.Update(bar)
	if out.IsValidUpdate {
		// out.DoubleHelixZ -> 发 NSQ

		println(out.DoubleHelixZ)
	}

}
