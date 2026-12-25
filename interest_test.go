package interest

import (
	"strings"
	"testing"
	"time"

	"github.com/strongo/decimal"
)

var dealTime = time.Date(2010, 1, 1, 12, 0, 0, 0, time.UTC)

func daysLater(days int) time.Time { return dealTime.AddDate(0, 0, days) }

func dailyDeal(formula Formula, minimumPeriod int) Deal {
	return NewDeal(formula, dealTime, decimal.NewDecimal64p2FromInt(100), decimal.NewDecimal64p2FromInt(1), RatePeriodDaily, minimumPeriod, 0)
}

func TestCalculate(t *testing.T) {
	const cents = 1
	for _, test := range []struct {
		name                  string
		minimumPeriod         int
		reportDay             int
		payments              []Payment
		interest, outstanding decimal.Decimal64p2
	}{
		{name: "every started day counts", reportDay: 2, interest: 300 * cents, outstanding: 10300 * cents},
		{name: "minimum period is charged on an early report", minimumPeriod: 10, reportDay: 0, interest: 1000 * cents, outstanding: 11000 * cents},
		{
			name: "the minimum period is charged once, not after every payment", minimumPeriod: 10, reportDay: 3,
			payments: []Payment{NewPayment(daysLater(0), 1000), NewPayment(daysLater(2), 1000)},
			interest: 1000 * cents, outstanding: 9000 * cents,
		},
		{
			name: "days after the minimum period are charged", minimumPeriod: 10, reportDay: 11,
			payments: []Payment{NewPayment(daysLater(0), 1000)},
			// 10 days of 1% on 100.00, then 2 days of 1% on 100.00.
			interest: 1200 * cents, outstanding: 10200 * cents,
		},
		{
			name: "a payment lowers the base of later interest", reportDay: 3,
			payments: []Payment{NewPayment(daysLater(1), 5200)},
			// 2 days of 1% on 100.00, then 2 days of 1% on 50.00.
			interest: 300 * cents, outstanding: 5100 * cents,
		},
		{
			name: "a repaid deal earns nothing more", reportDay: 30,
			payments: []Payment{NewPayment(daysLater(0), 10100)},
			interest: 100 * cents, outstanding: 0,
		},
		{
			name: "a payment after the report time is not paid yet", reportDay: 1,
			payments: []Payment{NewPayment(daysLater(9), 1000)},
			interest: 200 * cents, outstanding: 10200 * cents,
		},
		{
			name: "a payment recorded out of order does not reverse interest", reportDay: 1,
			payments: []Payment{NewPayment(daysLater(1), 100), NewPayment(daysLater(0), 100)},
			interest: 200 * cents, outstanding: 10000 * cents,
		},
	} {
		t.Run(test.name, func(t *testing.T) {
			interest, outstanding, err := Calculate(daysLater(test.reportDay), dailyDeal(FormulaSimple, test.minimumPeriod), test.payments)
			if err != nil {
				t.Fatal(err)
			}
			if interest != test.interest || outstanding != test.outstanding {
				t.Errorf("got interest=%v outstanding=%v, want %v and %v", interest, outstanding, test.interest, test.outstanding)
			}
		})
	}
}

func TestCalculateRejectsBadInput(t *testing.T) {
	if _, _, err := Calculate(daysLater(1), dailyDeal(FormulaCompound, 0), nil); err == nil || !strings.Contains(err.Error(), "unknown formula (compound)") {
		t.Errorf("a formula without a calculator: err = %v", err)
	}
	payments := []Payment{NewPayment(daysLater(1), 1), NewPayment(time.Time{}, 1)}
	if _, _, err := Calculate(daysLater(2), dailyDeal(FormulaSimple, 0), payments); err == nil || !strings.Contains(err.Error(), "payment #1 has zero time") {
		t.Errorf("a payment without a time: err = %v", err)
	}
	for name, reportTime := range map[string]time.Time{"zero": {}, "before the deal": daysLater(-1)} {
		mustPanic(t, "report time "+name, "report time should be", func() {
			_, _, _ = Calculate(reportTime, dailyDeal(FormulaSimple, 0), nil)
		})
	}
}

func TestNewDeal(t *testing.T) {
	deal := NewDeal(FormulaSimple, dealTime, 100, 5, RatePeriodWeekly, 3, 2)
	if deal.Formula() != FormulaSimple || !deal.Time().Equal(dealTime) || deal.LentAmount() != 100 || deal.RatePercent() != 5 ||
		deal.RatePeriod() != RatePeriodWeekly || deal.MinimumPeriod() != 3 || deal.GracePeriod() != 2 {
		t.Errorf("unexpected deal: %+v", deal)
	}
	for _, test := range []struct {
		field                      string
		lent, percent              decimal.Decimal64p2
		period                     RatePeriodInDays
		minimumPeriod, gracePeriod int
	}{
		{field: "lentAmount", lent: -1, period: 1},
		{field: "ratePercent", percent: -1, period: 1},
		{field: "minimumPeriod", period: 1, minimumPeriod: -1},
		{field: "gracePeriod", period: 1, gracePeriod: -1},
		{field: "ratePeriod"},
	} {
		mustPanic(t, test.field, test.field, func() {
			NewDeal(FormulaSimple, dealTime, test.lent, test.percent, test.period, test.minimumPeriod, test.gracePeriod)
		})
	}
}

func TestIsKnownFormula(t *testing.T) {
	for formula, want := range map[Formula]bool{FormulaSimple: true, FormulaCompound: true, "other": false, "": false} {
		if got := IsKnownFormula(formula); got != want {
			t.Errorf("IsKnownFormula(%q) = %v", formula, got)
		}
	}
}

func mustPanic(t *testing.T, name, want string, f func()) {
	t.Helper()
	defer func() {
		t.Helper()
		if message, _ := recover().(string); !strings.Contains(message, want) {
			t.Errorf("%s: panic = %q, want one about %q", name, message, want)
		}
	}()
	f()
}
