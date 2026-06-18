package core_money

import (
	"testing"

	"autopark/internal/pkg/domain/currency"

	"github.com/brianvoe/gofakeit/v7"
	"github.com/stretchr/testify/require"
)

func TestCoreMoney_Negative(t *testing.T) {
	t.Parallel()

	name := gofakeit.Name()

	for _, tc := range []struct {
		caseName string

		m   FakerCoreMoney
		exp FakerCoreMoney
	}{
		{
			caseName: "zero",
			m:        FakerCoreMoney{Name: name, Currency: currency.Make(currency.RUB)},
			exp:      FakerCoreMoney{Name: name, Currency: currency.Make(currency.RUB)},
		},
		{
			caseName: "negative",
			m:        FakerCoreMoney{Name: name, Units: -1, Nanos: -200, Currency: currency.Make(currency.RUB)},
			exp:      FakerCoreMoney{Name: name, Units: 1, Nanos: 200, Currency: currency.Make(currency.RUB)},
		},
		{
			caseName: "positive",
			m:        FakerCoreMoney{Name: name, Units: 1, Nanos: 200, Currency: currency.Make(currency.RUB)},
			exp:      FakerCoreMoney{Name: name, Units: -1, Nanos: -200, Currency: currency.Make(currency.RUB)},
		},
		{
			caseName: "carries_currency_code",
			m:        FakerCoreMoney{Name: name, Currency: currency.Make("XXX")},
			exp:      FakerCoreMoney{Name: name, Currency: currency.Make("XXX")},
		},
	} {
		t.Run(tc.caseName, func(t *testing.T) {
			t.Parallel()

			require.Equal(t, tc.exp.Fake(t), tc.m.Fake(t).Negative())
		})
	}
}

func TestCoreMoney_RoundToInt(t *testing.T) {
	t.Parallel()

	name := gofakeit.Word()

	for _, tc := range []struct {
		caseName string

		m   FakerCoreMoney
		exp FakerCoreMoney
	}{
		{
			caseName: "пустой_объект",
			m:        FakerCoreMoney{NotValid: true},
			exp:      FakerCoreMoney{NotValid: true},
		},
		{
			caseName: "ноль",

			m:   FakerCoreMoney{Name: name, Currency: currency.Make(currency.RUB)},
			exp: FakerCoreMoney{Name: name, Currency: currency.Make(currency.RUB)},
		},
		{
			caseName: "дробная_часть_отбрасывается",

			m:   FakerCoreMoney{Name: name, Nanos: 100_000_000, Currency: currency.Make(currency.RUB)},
			exp: FakerCoreMoney{Name: name, Currency: currency.Make(currency.RUB)},
		},
		{
			caseName: "дробная_часть_отбрасывается_на_грани",

			m:   FakerCoreMoney{Name: name, Nanos: 499_999_999, Currency: currency.Make(currency.RUB)},
			exp: FakerCoreMoney{Name: name, Currency: currency.Make(currency.RUB)},
		},
		{
			caseName: "инкремент_целой_части_на_грани",

			m:   FakerCoreMoney{Name: name, Nanos: 500_000_000, Currency: currency.Make(currency.RUB)},
			exp: FakerCoreMoney{Name: name, Units: 1, Currency: currency.Make(currency.RUB)},
		},
		{
			caseName: "инкремент_целой_части",

			m:   FakerCoreMoney{Name: name, Nanos: 600_000_000, Currency: currency.Make(currency.RUB)},
			exp: FakerCoreMoney{Name: name, Units: 1, Currency: currency.Make(currency.RUB)},
		},
	} {
		t.Run(tc.caseName, func(t *testing.T) {
			t.Parallel()

			m := tc.m.Fake(t).RoundToInt()
			require.Equal(t, tc.exp.Fake(t), m)
		})
	}
}
