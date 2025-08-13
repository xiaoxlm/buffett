package dcf

import (
	"fmt"
	"github.com/stretchr/testify/assert"
	"math"
	"testing"
)

func TestDCF(t *testing.T) {
	tests := []struct {
		name             string
		nowProfit        float64
		profitGrowthRate float64
		years            float64
		discountRate     float64
		safeDiscount     float64
		wantValue        float64
	}{
		{
			name:             "华测导航",
			nowProfit:        5.83,
			profitGrowthRate: 0.25,
			years:            10,
			discountRate:     0.1,
			safeDiscount:     1,
			wantValue:        100,
		},
		{
			name:             "See's",
			nowProfit:        160,
			profitGrowthRate: 0.1,
			years:            30,
			discountRate:     0.15,
			safeDiscount:     1,
			wantValue:        100,
		},
	}
	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			got := DCF(tt.nowProfit, tt.profitGrowthRate, tt.years, tt.discountRate, tt.safeDiscount)
			fmt.Println("the Discounted Cash Flow is", got)
			if got > tt.wantValue {
				t.Errorf("sorry, DCF() = [%v] > I want's value[%v]", got, tt.wantValue)
			}
		})
	}
}

func TestPow(t *testing.T) {
	rate := 0.1

	res1 := math.Pow(1+rate, 1)
	assert.Equal(t, 1.1, res1)
	res2 := math.Pow(1+rate, 2)
	assert.InDelta(t, 1.21, res2, 1e-6)
	res3 := math.Pow(1+rate, 3)
	assert.InDelta(t, 1.331, res3, 1e-6)
}
