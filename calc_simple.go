package interest

import (
	"fmt"
	"github.com/strongo/decimal"
	"time"
)

type SimplePercentCalculator struct {
}

var simplePercentCalculator = SimplePercentCalculator{}

var _ Calculator = (*SimplePercentCalculator)(nil)

func (SimplePercentCalculator) Formula() Formula {
	return "simple"
}

func (SimplePercentCalculator) Calculate(reportTime time.Time, deal Deal, payments []Payment) (interest, outstanding decimal.Decimal64p2, err error) {
	if reportTime.IsZero() {
		panic("report time should be non zero")
	}
	if reportTime.Before(deal.Time()) {
		panic("report time should be after deal time")
	}

	outstanding = deal.LentAmount()

	interestRatePerDay := deal.RatePercent().AsFloat64() / float64(deal.RatePeriod()*100)

	// Every day of the deal is charged once, and the minimum period is a minimum
	// for the whole deal rather than for the time between two payments.
	chargedDays := 0
	chargeUntil := func(t time.Time) {
		days := max(AgeInDays(deal.Time(), t), deal.MinimumPeriod())
		if outstanding <= 0 || days <= chargedDays {
			return
		}
		charge := decimal.NewDecimal64p2FromFloat64(outstanding.AsFloat64() * interestRatePerDay * float64(days-chargedDays))
		chargedDays = days
		outstanding += charge
		interest += charge
	}

	for i, payment := range payments {
		paymentTime := payment.Time()
		if paymentTime.IsZero() {
			err = fmt.Errorf("payment #%v has zero time", i)
			return
		}
		if paymentTime.After(reportTime) {
			continue // Not paid yet at the time of the report.
		}
		chargeUntil(paymentTime)
		outstanding -= payment.Amount()
	}
	chargeUntil(reportTime)
	return
}
