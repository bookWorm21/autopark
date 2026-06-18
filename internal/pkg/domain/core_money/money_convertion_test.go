package core_money

import (
	"testing"

	"autopark/internal/pkg/domain/currency"

	"github.com/brianvoe/gofakeit/v7"
	"github.com/stretchr/testify/require"
	money_pb "google.golang.org/genproto/googleapis/type/money"
)

func TestCoreMoney_F64(t *testing.T) {
	t.Parallel()

	name := gofakeit.Word()

	for _, tc := range []struct {
		caseName string

		m   CoreMoney
		exp float64
	}{
		{
			caseName: "нет_валюты",
			exp:      0.0,
		},
		{
			caseName: "ноль",
			exp:      0.0,
		},
		{
			caseName: "отрицательная_целая_и_положительная_дробная_части",

			m:   FakerCoreMoney{Name: name, Units: -1, Nanos: +1, Currency: currency.Make(currency.RUB)}.Fake(t),
			exp: 0.0,
		},
		{
			caseName: "отрицательное_число",

			m:   FakerCoreMoney{Name: name, Units: -1, Nanos: -100000000, Currency: currency.Make(currency.RUB)}.Fake(t),
			exp: -1.1,
		},
		{
			caseName: "положительное_число",

			m:   FakerCoreMoney{Name: name, Units: +1, Nanos: +100000000, Currency: currency.Make(currency.RUB)}.Fake(t),
			exp: 1.1,
		},
		{
			caseName: "положительная_целая_и_отрицательная_дробные_части",

			m:   FakerCoreMoney{Name: name, Units: +1, Nanos: -1, Currency: currency.Make(currency.RUB)}.Fake(t),
			exp: 0.0,
		},
	} {
		t.Run(tc.caseName, func(t *testing.T) {
			t.Parallel()

			require.Equal(t, tc.exp, tc.m.F64())
		})
	}
}

func TestCoreMoney_I64Exp100(t *testing.T) {
	t.Parallel()

	name := gofakeit.Word()

	for _, tc := range []struct {
		caseName string

		m   CoreMoney
		exp int64
	}{
		{
			caseName: "нет_валюты",
			exp:      0.0,
		},
		{
			caseName: "ноль",
			exp:      0.0,
		},
		{
			caseName: "отрицательная_целая_и_положительная_дробная_части",

			m:   FakerCoreMoney{Name: name, Units: -1, Nanos: +1, Currency: currency.Make(currency.RUB)}.Fake(t),
			exp: 0.0,
		},
		{
			caseName: "отрицательное_число",

			m:   FakerCoreMoney{Name: name, Units: -1, Nanos: -100000000, Currency: currency.Make(currency.RUB)}.Fake(t),
			exp: -110,
		},
		{
			caseName: "отрицательное_число_с_округлением",

			m:   FakerCoreMoney{Name: name, Units: -1, Nanos: -105000000, Currency: currency.Make(currency.RUB)}.Fake(t),
			exp: -111,
		},
		{
			caseName: "отрицательное_число_с_отбросом дробной части",

			m:   FakerCoreMoney{Name: name, Units: -1, Nanos: -104500000, Currency: currency.Make(currency.RUB)}.Fake(t),
			exp: -110,
		},
		{
			caseName: "положительное_число",

			m:   FakerCoreMoney{Name: name, Units: +1, Nanos: +100000000, Currency: currency.Make(currency.RUB)}.Fake(t),
			exp: 110,
		},
		{
			caseName: "положительное_число_с_округлением",

			m:   FakerCoreMoney{Name: name, Units: 1, Nanos: 105000000, Currency: currency.Make(currency.RUB)}.Fake(t),
			exp: 111,
		},
		{
			caseName: "положительное_число_с_отбросом дробной части",

			m:   FakerCoreMoney{Name: name, Units: 1, Nanos: 104500000, Currency: currency.Make(currency.RUB)}.Fake(t),
			exp: 110,
		},
		{
			caseName: "положительная_целая_и_отрицательная_дробные_части",

			m:   FakerCoreMoney{Name: name, Units: +1, Nanos: -1, Currency: currency.Make(currency.RUB)}.Fake(t),
			exp: 0.0,
		},
	} {
		t.Run(tc.caseName, func(t *testing.T) {
			t.Parallel()

			require.Equal(t, tc.exp, tc.m.I64Exp100())
		})
	}
}

func TestCoreMoney_PB(t *testing.T) {
	t.Parallel()

	name := gofakeit.Word()

	for _, tc := range []struct {
		caseName string

		m   CoreMoney
		exp *money_pb.Money
	}{
		{
			caseName: "нет_валюты",
		},
		{
			caseName: "ноль",

			m:   FakerCoreMoney{Name: name, Currency: currency.Make(currency.RUB)}.Fake(t),
			exp: &money_pb.Money{CurrencyCode: "RUB"},
		},
		{
			caseName: "число",

			m:   FakerCoreMoney{Name: name, Units: 1, Nanos: 1, Currency: currency.Make(currency.RUB)}.Fake(t),
			exp: &money_pb.Money{Units: 1, Nanos: 1, CurrencyCode: "RUB"},
		},
	} {
		t.Run(tc.caseName, func(t *testing.T) {
			t.Parallel()

			require.Equal(t, tc.exp, tc.m.Proto())
		})
	}
}
