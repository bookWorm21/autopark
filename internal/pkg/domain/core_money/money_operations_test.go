package core_money

import (
	"fmt"
	"testing"

	"autopark/internal/pkg/domain/currency"

	"github.com/brianvoe/gofakeit/v7"
	"github.com/stretchr/testify/require"
	money_pb "google.golang.org/genproto/googleapis/type/money"
)

func TestCoreMoney_Add(t *testing.T) {
	t.Parallel()

	name := gofakeit.Word()

	for _, tc := range []struct {
		caseName string

		m     CoreMoney
		other CoreMoney

		exp    CoreMoney
		expErr error
	}{
		{
			caseName: "пустые",
			exp:      CoreMoney{},
			expErr:   ErrNoCurrency,
		},
		{
			caseName: "нули",

			m:     FakerCoreMoney{Name: name, Currency: currency.Make(currency.RUB)}.Fake(t),
			other: FakerCoreMoney{Name: name, Currency: currency.Make(currency.RUB)}.Fake(t),
			exp:   FakerCoreMoney{Name: name, Currency: currency.Make(currency.RUB)}.Fake(t),
		},
		{
			caseName: "разные_валюты",

			m:     FakerCoreMoney{Name: name, Currency: currency.Make("XXX")}.Fake(t),
			other: FakerCoreMoney{Name: name, Currency: currency.Make(currency.RUB)}.Fake(t),

			exp:    FakerCoreMoney{Name: name, Currency: currency.Make("XXX")}.Fake(t),
			expErr: ErrMismatchingCurrency,
		},
		{
			caseName: "2.2.+2.2",

			m:     FakerCoreMoney{Name: name, Units: 2, Nanos: 200000000, Currency: currency.Make(currency.RUB)}.Fake(t),
			other: FakerCoreMoney{Name: name, Units: 2, Nanos: 200000000, Currency: currency.Make(currency.RUB)}.Fake(t),
			exp:   FakerCoreMoney{Name: name, Units: 4, Nanos: 400000000, Currency: currency.Make(currency.RUB)}.Fake(t),
		},
		{
			caseName: "максимальная_дробная_часть",

			m:     FakerCoreMoney{Name: name, Units: 2, Nanos: 111111111, Currency: currency.Make(currency.RUB)}.Fake(t),
			other: FakerCoreMoney{Name: name, Units: 2, Nanos: 888888888, Currency: currency.Make(currency.RUB)}.Fake(t),
			exp:   FakerCoreMoney{Name: name, Units: 4, Nanos: 999999999, Currency: currency.Make(currency.RUB)}.Fake(t),
		},
		{
			caseName: "2.2+2.9",

			m:     FakerCoreMoney{Name: name, Units: 2, Nanos: 200000000, Currency: currency.Make(currency.RUB)}.Fake(t),
			other: FakerCoreMoney{Name: name, Units: 2, Nanos: 900000000, Currency: currency.Make(currency.RUB)}.Fake(t),
			exp:   FakerCoreMoney{Name: name, Units: 5, Nanos: 100000000, Currency: currency.Make(currency.RUB)}.Fake(t),
		},
		{
			caseName: "-2.2+(-2.2",

			m:     FakerCoreMoney{Name: name, Units: -2, Nanos: -200000000, Currency: currency.Make(currency.RUB)}.Fake(t),
			other: FakerCoreMoney{Name: name, Units: -2, Nanos: -200000000, Currency: currency.Make(currency.RUB)}.Fake(t),
			exp:   FakerCoreMoney{Name: name, Units: -4, Nanos: -400000000, Currency: currency.Make(currency.RUB)}.Fake(t),
		},
		{
			caseName: "-2.2+(-2.9)",

			m:     FakerCoreMoney{Name: name, Units: -2, Nanos: -200000000, Currency: currency.Make(currency.RUB)}.Fake(t),
			other: FakerCoreMoney{Name: name, Units: -2, Nanos: -900000000, Currency: currency.Make(currency.RUB)}.Fake(t),
			exp:   FakerCoreMoney{Name: name, Units: -5, Nanos: -100000000, Currency: currency.Make(currency.RUB)}.Fake(t),
		},
		{
			caseName: "11+(-2)",

			m:     FakerCoreMoney{Name: name, Units: 11, Currency: currency.Make(currency.RUB)}.Fake(t),
			other: FakerCoreMoney{Name: name, Units: -2, Currency: currency.Make(currency.RUB)}.Fake(t),
			exp:   FakerCoreMoney{Name: name, Units: 9, Currency: currency.Make(currency.RUB)}.Fake(t),
		},
		{
			caseName: "-11+2",

			m:     FakerCoreMoney{Name: name, Units: -11, Currency: currency.Make(currency.RUB)}.Fake(t),
			other: FakerCoreMoney{Name: name, Units: 2, Currency: currency.Make(currency.RUB)}.Fake(t),
			exp:   FakerCoreMoney{Name: name, Units: -9, Currency: currency.Make(currency.RUB)}.Fake(t),
		},
		{
			caseName: "11.1+(-2)",

			m:     FakerCoreMoney{Name: name, Units: 11, Nanos: 100000000, Currency: currency.Make(currency.RUB)}.Fake(t),
			other: FakerCoreMoney{Name: name, Units: -2, Nanos: -100000000, Currency: currency.Make(currency.RUB)}.Fake(t),
			exp:   FakerCoreMoney{Name: name, Units: 9, Currency: currency.Make(currency.RUB)}.Fake(t),
		},
		{
			caseName: "11.1+(-2.09)",

			m:     FakerCoreMoney{Name: name, Units: 11, Nanos: 100000000, Currency: currency.Make(currency.RUB)}.Fake(t),
			other: FakerCoreMoney{Name: name, Units: -2, Nanos: -9000000, Currency: currency.Make(currency.RUB)}.Fake(t),
			exp:   FakerCoreMoney{Name: name, Units: 9, Nanos: 91000000, Currency: currency.Make(currency.RUB)}.Fake(t),
		},
		{
			caseName: "-11.1+2.1",

			m:     FakerCoreMoney{Name: name, Units: -11, Nanos: -100000000, Currency: currency.Make(currency.RUB)}.Fake(t),
			other: FakerCoreMoney{Name: name, Units: 2, Nanos: 100000000, Currency: currency.Make(currency.RUB)}.Fake(t),
			exp:   FakerCoreMoney{Name: name, Units: -9, Currency: currency.Make(currency.RUB)}.Fake(t),
		},
		{
			caseName: "-11.1+2.09",

			m:     FakerCoreMoney{Name: name, Units: -11, Nanos: -100000000, Currency: currency.Make(currency.RUB)}.Fake(t),
			other: FakerCoreMoney{Name: name, Units: 2, Nanos: 9000000, Currency: currency.Make(currency.RUB)}.Fake(t),
			exp:   FakerCoreMoney{Name: name, Units: -9, Nanos: -91000000, Currency: currency.Make(currency.RUB)}.Fake(t),
		},
		{
			caseName: "0+(-2.1)",

			m:     FakerCoreMoney{Name: name, Currency: currency.Make(currency.RUB)}.Fake(t),
			other: FakerCoreMoney{Name: name, Units: -2, Nanos: -100000000, Currency: currency.Make(currency.RUB)}.Fake(t),
			exp:   FakerCoreMoney{Name: name, Units: -2, Nanos: -100000000, Currency: currency.Make(currency.RUB)}.Fake(t),
		},
		{
			caseName: "-2.1+0",

			m:     FakerCoreMoney{Name: name, Units: -2, Nanos: -100000000, Currency: currency.Make(currency.RUB)}.Fake(t),
			other: FakerCoreMoney{Name: name, Currency: currency.Make(currency.RUB)}.Fake(t),
			exp:   FakerCoreMoney{Name: name, Units: -2, Nanos: -100000000, Currency: currency.Make(currency.RUB)}.Fake(t),
		},
		{
			caseName: "0.61+0",

			m:     FakerCoreMoney{Name: name, Nanos: 610000000, Currency: currency.Make(currency.RUB)}.Fake(t),
			other: FakerCoreMoney{Name: name, Currency: currency.Make(currency.RUB)}.Fake(t),
			exp:   FakerCoreMoney{Name: name, Nanos: 610000000, Currency: currency.Make(currency.RUB)}.Fake(t),
		},
		{
			caseName: "-0.61+0",

			m:     FakerCoreMoney{Name: name, Nanos: -610000000, Currency: currency.Make(currency.RUB)}.Fake(t),
			other: FakerCoreMoney{Name: name, Currency: currency.Make(currency.RUB)}.Fake(t),
			exp:   FakerCoreMoney{Name: name, Nanos: -610000000, Currency: currency.Make(currency.RUB)}.Fake(t),
		},
	} {
		t.Run(tc.caseName, func(t *testing.T) {
			t.Parallel()

			sum, err := tc.m.Add(name, tc.other)
			require.Equal(t, tc.exp, sum)
			if tc.expErr != nil {
				require.ErrorIs(t, err, tc.expErr)

				return
			}
			require.NoError(t, err)
		})
	}
}

func TestCoreMoney_AddToPB(t *testing.T) {
	t.Parallel()

	name := gofakeit.Word()

	for _, tc := range []struct {
		caseName string

		m     CoreMoney
		other *money_pb.Money

		exp    CoreMoney
		expErr error
	}{
		{
			caseName: "пустые",
			exp:      FakerCoreMoney{Name: name, Currency: currency.Currency{}}.Fake(t),
			expErr:   nil,
		},
		{
			caseName: "нули",

			m:     FakerCoreMoney{Name: name, Currency: currency.Make(currency.RUB)}.Fake(t),
			other: &money_pb.Money{CurrencyCode: "RUB"},
			exp:   FakerCoreMoney{Name: name, Currency: currency.Make(currency.RUB)}.Fake(t),
		},
		{
			caseName: "нет_валюты_у_прото",

			m:      FakerCoreMoney{Name: name, Currency: currency.Make(currency.RUB)}.Fake(t),
			other:  &money_pb.Money{},
			exp:    FakerCoreMoney{Name: name, Currency: currency.Make(currency.RUB)}.Fake(t),
			expErr: ErrNoCurrency,
		},
		{
			caseName: "разные_валюты",

			m:     FakerCoreMoney{Name: name, Currency: currency.Make("XXX")}.Fake(t),
			other: &money_pb.Money{CurrencyCode: "RUB"},

			exp:    FakerCoreMoney{Name: name, Currency: currency.Make("XXX")}.Fake(t),
			expErr: ErrMismatchingCurrency,
		},
		{
			caseName: "2.2.+2.2",

			m:     FakerCoreMoney{Name: name, Units: 2, Nanos: 200000000, Currency: currency.Make(currency.RUB)}.Fake(t),
			other: &money_pb.Money{Units: 2, Nanos: 200000000, CurrencyCode: "RUB"},
			exp:   FakerCoreMoney{Name: name, Units: 4, Nanos: 400000000, Currency: currency.Make(currency.RUB)}.Fake(t),
		},
		{
			caseName: "максимальная_дробная_часть",

			m:     FakerCoreMoney{Name: name, Units: 2, Nanos: 111111111, Currency: currency.Make(currency.RUB)}.Fake(t),
			other: &money_pb.Money{Units: 2, Nanos: 888888888, CurrencyCode: "RUB"},
			exp:   FakerCoreMoney{Name: name, Units: 4, Nanos: 999999999, Currency: currency.Make(currency.RUB)}.Fake(t),
		},
		{
			caseName: "2.2+2.9",

			m:     FakerCoreMoney{Name: name, Units: 2, Nanos: 200000000, Currency: currency.Make(currency.RUB)}.Fake(t),
			other: &money_pb.Money{Units: 2, Nanos: 900000000, CurrencyCode: "RUB"},
			exp:   FakerCoreMoney{Name: name, Units: 5, Nanos: 100000000, Currency: currency.Make(currency.RUB)}.Fake(t),
		},
		{
			caseName: "-2.2+(-2.2",

			m:     FakerCoreMoney{Name: name, Units: -2, Nanos: -200000000, Currency: currency.Make(currency.RUB)}.Fake(t),
			other: &money_pb.Money{Units: -2, Nanos: -200000000, CurrencyCode: "RUB"},
			exp:   FakerCoreMoney{Name: name, Units: -4, Nanos: -400000000, Currency: currency.Make(currency.RUB)}.Fake(t),
		},
		{
			caseName: "-2.2+(-2.9)",

			m:     FakerCoreMoney{Name: name, Units: -2, Nanos: -200000000, Currency: currency.Make(currency.RUB)}.Fake(t),
			other: &money_pb.Money{Units: -2, Nanos: -900000000, CurrencyCode: "RUB"},
			exp:   FakerCoreMoney{Name: name, Units: -5, Nanos: -100000000, Currency: currency.Make(currency.RUB)}.Fake(t),
		},
		{
			caseName: "11+(-2)",

			m:     FakerCoreMoney{Name: name, Units: 11, Currency: currency.Make(currency.RUB)}.Fake(t),
			other: &money_pb.Money{Units: -2, CurrencyCode: "RUB"},
			exp:   FakerCoreMoney{Name: name, Units: 9, Currency: currency.Make(currency.RUB)}.Fake(t),
		},
		{
			caseName: "-11+2",

			m:     FakerCoreMoney{Name: name, Units: -11, Currency: currency.Make(currency.RUB)}.Fake(t),
			other: &money_pb.Money{Units: 2, CurrencyCode: "RUB"},
			exp:   FakerCoreMoney{Name: name, Units: -9, Currency: currency.Make(currency.RUB)}.Fake(t),
		},
		{
			caseName: "11.1+(-2)",

			m:     FakerCoreMoney{Name: name, Units: 11, Nanos: 100000000, Currency: currency.Make(currency.RUB)}.Fake(t),
			other: &money_pb.Money{Units: -2, Nanos: -100000000, CurrencyCode: "RUB"},
			exp:   FakerCoreMoney{Name: name, Units: 9, Currency: currency.Make(currency.RUB)}.Fake(t),
		},
		{
			caseName: "11.1+(-2.09)",

			m:     FakerCoreMoney{Name: name, Units: 11, Nanos: 100000000, Currency: currency.Make(currency.RUB)}.Fake(t),
			other: &money_pb.Money{Units: -2, Nanos: -9000000, CurrencyCode: "RUB"},
			exp:   FakerCoreMoney{Name: name, Units: 9, Nanos: 91000000, Currency: currency.Make(currency.RUB)}.Fake(t),
		},
		{
			caseName: "-11.1+2.1",

			m:     FakerCoreMoney{Name: name, Units: -11, Nanos: -100000000, Currency: currency.Make(currency.RUB)}.Fake(t),
			other: &money_pb.Money{Units: 2, Nanos: 100000000, CurrencyCode: "RUB"},
			exp:   FakerCoreMoney{Name: name, Units: -9, Currency: currency.Make(currency.RUB)}.Fake(t),
		},
		{
			caseName: "-11.1+2.09",

			m:     FakerCoreMoney{Name: name, Units: -11, Nanos: -100000000, Currency: currency.Make(currency.RUB)}.Fake(t),
			other: &money_pb.Money{Units: 2, Nanos: 9000000, CurrencyCode: "RUB"},
			exp:   FakerCoreMoney{Name: name, Units: -9, Nanos: -91000000, Currency: currency.Make(currency.RUB)}.Fake(t),
		},
		{
			caseName: "0+(-2.1)",

			m:     FakerCoreMoney{Name: name, Currency: currency.Make(currency.RUB)}.Fake(t),
			other: &money_pb.Money{Units: -2, Nanos: -100000000, CurrencyCode: "RUB"},
			exp:   FakerCoreMoney{Name: name, Units: -2, Nanos: -100000000, Currency: currency.Make(currency.RUB)}.Fake(t),
		},
		{
			caseName: "-2.1+0",

			m:     FakerCoreMoney{Name: name, Units: -2, Nanos: -100000000, Currency: currency.Make(currency.RUB)}.Fake(t),
			other: &money_pb.Money{CurrencyCode: "RUB"},
			exp:   FakerCoreMoney{Name: name, Units: -2, Nanos: -100000000, Currency: currency.Make(currency.RUB)}.Fake(t),
		},
		{
			caseName: "0.61+0",

			m:     FakerCoreMoney{Name: name, Nanos: 610000000, Currency: currency.Make(currency.RUB)}.Fake(t),
			other: &money_pb.Money{CurrencyCode: "RUB"},
			exp:   FakerCoreMoney{Name: name, Nanos: 610000000, Currency: currency.Make(currency.RUB)}.Fake(t),
		},
		{
			caseName: "-0.61+0",

			m:     FakerCoreMoney{Name: name, Nanos: -610000000, Currency: currency.Make(currency.RUB)}.Fake(t),
			other: &money_pb.Money{CurrencyCode: "RUB"},
			exp:   FakerCoreMoney{Name: name, Nanos: -610000000, Currency: currency.Make(currency.RUB)}.Fake(t),
		},
	} {
		t.Run(tc.caseName, func(t *testing.T) {
			t.Parallel()

			sum, err := tc.m.AddToPB(name, tc.other)
			require.Equal(t, tc.exp, sum)
			if tc.expErr != nil {
				require.ErrorIs(t, err, tc.expErr, fmt.Sprintf("Add([%v],[%v]): exp expErr=\"%v\" sum=\"%v\"", tc.m, tc.other, tc.expErr, err))

				return
			}
			require.NoError(t, err)
		})
	}
}

func TestCoreMoney_Dif(t *testing.T) {
	t.Parallel()

	name := gofakeit.Word()

	for _, tc := range []struct {
		caseName string

		l CoreMoney
		r CoreMoney

		exp    CoreMoney
		expErr error
	}{
		{
			caseName: "0-0=0",

			l:   FakerCoreMoney{Name: name, Currency: currency.Make(currency.RUB)}.Fake(t),
			r:   FakerCoreMoney{Name: name, Currency: currency.Make(currency.RUB)}.Fake(t),
			exp: FakerCoreMoney{Name: name, Currency: currency.Make(currency.RUB)}.Fake(t),
		},
		{
			caseName: "разные_валюты",

			l:      FakerCoreMoney{Name: name, Currency: currency.Make("XXX")}.Fake(t),
			r:      FakerCoreMoney{Name: name, Currency: currency.Make(currency.RUB)}.Fake(t),
			exp:    FakerCoreMoney{Name: name, Currency: currency.Make("XXX")}.Fake(t),
			expErr: ErrMismatchingCurrency,
		},
		{
			caseName: "3.3-2.1",

			l:   FakerCoreMoney{Name: name, Units: 3, Nanos: 300000000, Currency: currency.Make(currency.RUB)}.Fake(t),
			r:   FakerCoreMoney{Name: name, Units: 2, Nanos: 200000000, Currency: currency.Make(currency.RUB)}.Fake(t),
			exp: FakerCoreMoney{Name: name, Units: 1, Nanos: 100000000, Currency: currency.Make(currency.RUB)}.Fake(t),
		},
		{
			caseName: "максимальная_дробные_части",

			l:   FakerCoreMoney{Name: name, Units: 4, Nanos: 999999999, Currency: currency.Make(currency.RUB)}.Fake(t),
			r:   FakerCoreMoney{Name: name, Units: 2, Nanos: 888888888, Currency: currency.Make(currency.RUB)}.Fake(t),
			exp: FakerCoreMoney{Name: name, Units: 2, Nanos: 111111111, Currency: currency.Make(currency.RUB)}.Fake(t),
		},
		{
			caseName: "5.1-2.9",

			l:   FakerCoreMoney{Name: name, Units: 5, Nanos: 100000000, Currency: currency.Make(currency.RUB)}.Fake(t),
			r:   FakerCoreMoney{Name: name, Units: 2, Nanos: 900000000, Currency: currency.Make(currency.RUB)}.Fake(t),
			exp: FakerCoreMoney{Name: name, Units: 2, Nanos: 200000000, Currency: currency.Make(currency.RUB)}.Fake(t),
		},
		{
			caseName: "-4.4-(-2.2)",

			l:   FakerCoreMoney{Name: name, Units: -4, Nanos: -400000000, Currency: currency.Make(currency.RUB)}.Fake(t),
			r:   FakerCoreMoney{Name: name, Units: -2, Nanos: -200000000, Currency: currency.Make(currency.RUB)}.Fake(t),
			exp: FakerCoreMoney{Name: name, Units: -2, Nanos: -200000000, Currency: currency.Make(currency.RUB)}.Fake(t),
		},
		{
			caseName: "-5.1-(-2.9)",

			l:   FakerCoreMoney{Name: name, Units: -5, Nanos: -100000000, Currency: currency.Make(currency.RUB)}.Fake(t),
			r:   FakerCoreMoney{Name: name, Units: -2, Nanos: -900000000, Currency: currency.Make(currency.RUB)}.Fake(t),
			exp: FakerCoreMoney{Name: name, Units: -2, Nanos: -200000000, Currency: currency.Make(currency.RUB)}.Fake(t),
		},
		{
			caseName: "9-(-2)",

			l:   FakerCoreMoney{Name: name, Units: 9, Currency: currency.Make(currency.RUB)}.Fake(t),
			r:   FakerCoreMoney{Name: name, Units: -2, Currency: currency.Make(currency.RUB)}.Fake(t),
			exp: FakerCoreMoney{Name: name, Units: 11, Currency: currency.Make(currency.RUB)}.Fake(t),
		},
		{
			caseName: "-9-2",

			l:   FakerCoreMoney{Name: name, Units: -9, Currency: currency.Make(currency.RUB)}.Fake(t),
			r:   FakerCoreMoney{Name: name, Units: 2, Currency: currency.Make(currency.RUB)}.Fake(t),
			exp: FakerCoreMoney{Name: name, Units: -11, Currency: currency.Make(currency.RUB)}.Fake(t),
		},
		{
			caseName: "9-(-2.1)",

			l:   FakerCoreMoney{Name: name, Units: 9, Currency: currency.Make(currency.RUB)}.Fake(t),
			r:   FakerCoreMoney{Name: name, Units: -2, Nanos: -100000000, Currency: currency.Make(currency.RUB)}.Fake(t),
			exp: FakerCoreMoney{Name: name, Units: 11, Nanos: 100000000, Currency: currency.Make(currency.RUB)}.Fake(t),
		},
		{
			caseName: "9.91-(-2.09)",

			l:   FakerCoreMoney{Name: name, Units: 9, Nanos: 91000000, Currency: currency.Make(currency.RUB)}.Fake(t),
			r:   FakerCoreMoney{Name: name, Units: -2, Nanos: -9000000, Currency: currency.Make(currency.RUB)}.Fake(t),
			exp: FakerCoreMoney{Name: name, Units: 11, Nanos: 100000000, Currency: currency.Make(currency.RUB)}.Fake(t),
		},
		{
			caseName: "-9-2.1",

			l:   FakerCoreMoney{Name: name, Units: -9, Currency: currency.Make(currency.RUB)}.Fake(t),
			r:   FakerCoreMoney{Name: name, Units: 2, Nanos: 100000000, Currency: currency.Make(currency.RUB)}.Fake(t),
			exp: FakerCoreMoney{Name: name, Units: -11, Nanos: -100000000, Currency: currency.Make(currency.RUB)}.Fake(t),
		},
		{
			caseName: "-9.91-2.09",

			l:   FakerCoreMoney{Name: name, Units: -9, Nanos: -91000000, Currency: currency.Make(currency.RUB)}.Fake(t),
			r:   FakerCoreMoney{Name: name, Units: 2, Nanos: 9000000, Currency: currency.Make(currency.RUB)}.Fake(t),
			exp: FakerCoreMoney{Name: name, Units: -11, Nanos: -100000000, Currency: currency.Make(currency.RUB)}.Fake(t),
		},
		{
			caseName: "0-(-2.1)",

			l:   FakerCoreMoney{Name: name, Units: -2, Nanos: -100000000, Currency: currency.Make(currency.RUB)}.Fake(t),
			r:   FakerCoreMoney{Name: name, Units: -2, Nanos: -100000000, Currency: currency.Make(currency.RUB)}.Fake(t),
			exp: FakerCoreMoney{Name: name, Currency: currency.Make(currency.RUB)}.Fake(t),
		},
		{
			caseName: "-2.1-0",

			l:   FakerCoreMoney{Name: name, Units: -2, Nanos: -100000000, Currency: currency.Make(currency.RUB)}.Fake(t),
			r:   FakerCoreMoney{Name: name, Currency: currency.Make(currency.RUB)}.Fake(t),
			exp: FakerCoreMoney{Name: name, Units: -2, Nanos: -100000000, Currency: currency.Make(currency.RUB)}.Fake(t),
		},
		{
			caseName: "0.61-0",

			l:   FakerCoreMoney{Name: name, Nanos: 610000000, Currency: currency.Make(currency.RUB)}.Fake(t),
			r:   FakerCoreMoney{Name: name, Currency: currency.Make(currency.RUB)}.Fake(t),
			exp: FakerCoreMoney{Name: name, Nanos: 610000000, Currency: currency.Make(currency.RUB)}.Fake(t),
		},
		{
			caseName: "-0.61-0",

			l:   FakerCoreMoney{Name: name, Nanos: -610000000, Currency: currency.Make(currency.RUB)}.Fake(t),
			r:   FakerCoreMoney{Name: name, Currency: currency.Make(currency.RUB)}.Fake(t),
			exp: FakerCoreMoney{Name: name, Nanos: -610000000, Currency: currency.Make(currency.RUB)}.Fake(t),
		},
	} {
		t.Run(tc.caseName, func(t *testing.T) {
			t.Parallel()

			dif, err := tc.l.Dif(name, tc.r)
			require.Equal(t, tc.exp, dif)
			if tc.expErr != nil {
				require.ErrorIs(t, err, tc.expErr)

				return
			}
			require.NoError(t, err)
		})
	}
}

func TestCoreMoney_DifWithPB(t *testing.T) {
	t.Parallel()

	name := gofakeit.Word()

	for _, tc := range []struct {
		caseName string

		l CoreMoney
		r *money_pb.Money

		exp    CoreMoney
		expErr error
	}{
		{
			caseName: "нулевой_указатель",

			l:   FakerCoreMoney{Name: name, Currency: currency.Make(currency.RUB)}.Fake(t),
			exp: FakerCoreMoney{Name: name, Currency: currency.Make(currency.RUB)}.Fake(t),
		},
		{
			caseName: "пустой_прото",

			l:      FakerCoreMoney{Name: name, Currency: currency.Make(currency.RUB)}.Fake(t),
			r:      &money_pb.Money{},
			exp:    FakerCoreMoney{Name: name, Currency: currency.Make(currency.RUB)}.Fake(t),
			expErr: ErrNoCurrency,
		},
		{
			caseName: "нули",

			l:   FakerCoreMoney{Name: name, Currency: currency.Make(currency.RUB)}.Fake(t),
			r:   &money_pb.Money{CurrencyCode: "RUB"},
			exp: FakerCoreMoney{Name: name, Currency: currency.Make(currency.RUB)}.Fake(t),
		},
		{
			caseName: "разные_валюты",

			l:      FakerCoreMoney{Name: name, Currency: currency.Make("XXX")}.Fake(t),
			r:      &money_pb.Money{CurrencyCode: "RUB"},
			exp:    FakerCoreMoney{Name: name, Currency: currency.Make("XXX")}.Fake(t),
			expErr: ErrMismatchingCurrency,
		},
		{
			caseName: "3.3-2.1",

			l:   FakerCoreMoney{Name: name, Units: 3, Nanos: 300000000, Currency: currency.Make(currency.RUB)}.Fake(t),
			r:   &money_pb.Money{Units: 2, Nanos: 200000000, CurrencyCode: "RUB"},
			exp: FakerCoreMoney{Name: name, Units: 1, Nanos: 100000000, Currency: currency.Make(currency.RUB)}.Fake(t),
		},
		{
			caseName: "максимальная_дробные_части",

			l:   FakerCoreMoney{Name: name, Units: 4, Nanos: 999999999, Currency: currency.Make(currency.RUB)}.Fake(t),
			r:   &money_pb.Money{Units: 2, Nanos: 888888888, CurrencyCode: "RUB"},
			exp: FakerCoreMoney{Name: name, Units: 2, Nanos: 111111111, Currency: currency.Make(currency.RUB)}.Fake(t),
		},
		{
			caseName: "5.1-2.9",

			l:   FakerCoreMoney{Name: name, Units: 5, Nanos: 100000000, Currency: currency.Make(currency.RUB)}.Fake(t),
			r:   &money_pb.Money{Units: 2, Nanos: 900000000, CurrencyCode: "RUB"},
			exp: FakerCoreMoney{Name: name, Units: 2, Nanos: 200000000, Currency: currency.Make(currency.RUB)}.Fake(t),
		},
		{
			caseName: "-4.4-(-2.2)",

			l:   FakerCoreMoney{Name: name, Units: -4, Nanos: -400000000, Currency: currency.Make(currency.RUB)}.Fake(t),
			r:   &money_pb.Money{Units: -2, Nanos: -200000000, CurrencyCode: "RUB"},
			exp: FakerCoreMoney{Name: name, Units: -2, Nanos: -200000000, Currency: currency.Make(currency.RUB)}.Fake(t),
		},
		{
			caseName: "-5.1-(-2.9)",

			l:   FakerCoreMoney{Name: name, Units: -5, Nanos: -100000000, Currency: currency.Make(currency.RUB)}.Fake(t),
			r:   &money_pb.Money{Units: -2, Nanos: -900000000, CurrencyCode: "RUB"},
			exp: FakerCoreMoney{Name: name, Units: -2, Nanos: -200000000, Currency: currency.Make(currency.RUB)}.Fake(t),
		},
		{
			caseName: "9-(-2)",

			l:   FakerCoreMoney{Name: name, Units: 9, Currency: currency.Make(currency.RUB)}.Fake(t),
			r:   &money_pb.Money{Units: -2, CurrencyCode: "RUB"},
			exp: FakerCoreMoney{Name: name, Units: 11, Currency: currency.Make(currency.RUB)}.Fake(t),
		},
		{
			caseName: "-9-2",

			l:   FakerCoreMoney{Name: name, Units: -9, Currency: currency.Make(currency.RUB)}.Fake(t),
			r:   &money_pb.Money{Units: 2, CurrencyCode: "RUB"},
			exp: FakerCoreMoney{Name: name, Units: -11, Currency: currency.Make(currency.RUB)}.Fake(t),
		},
		{
			caseName: "9-(-2.1)",

			l:   FakerCoreMoney{Name: name, Units: 9, Currency: currency.Make(currency.RUB)}.Fake(t),
			r:   &money_pb.Money{Units: -2, Nanos: -100000000, CurrencyCode: "RUB"},
			exp: FakerCoreMoney{Name: name, Units: 11, Nanos: 100000000, Currency: currency.Make(currency.RUB)}.Fake(t),
		},
		{
			caseName: "9.91-(-2.09)",

			l:   FakerCoreMoney{Name: name, Units: 9, Nanos: 91000000, Currency: currency.Make(currency.RUB)}.Fake(t),
			r:   &money_pb.Money{Units: -2, Nanos: -9000000, CurrencyCode: "RUB"},
			exp: FakerCoreMoney{Name: name, Units: 11, Nanos: 100000000, Currency: currency.Make(currency.RUB)}.Fake(t),
		},
		{
			caseName: "-9-2.1",

			l:   FakerCoreMoney{Name: name, Units: -9, Currency: currency.Make(currency.RUB)}.Fake(t),
			r:   &money_pb.Money{Units: 2, Nanos: 100000000, CurrencyCode: "RUB"},
			exp: FakerCoreMoney{Name: name, Units: -11, Nanos: -100000000, Currency: currency.Make(currency.RUB)}.Fake(t),
		},
		{
			caseName: "-9.91-2.09",

			l:   FakerCoreMoney{Name: name, Units: -9, Nanos: -91000000, Currency: currency.Make(currency.RUB)}.Fake(t),
			r:   &money_pb.Money{Units: 2, Nanos: 9000000, CurrencyCode: "RUB"},
			exp: FakerCoreMoney{Name: name, Units: -11, Nanos: -100000000, Currency: currency.Make(currency.RUB)}.Fake(t),
		},
		{
			caseName: "0-(-2.1)",

			l:   FakerCoreMoney{Name: name, Units: -2, Nanos: -100000000, Currency: currency.Make(currency.RUB)}.Fake(t),
			r:   &money_pb.Money{Units: -2, Nanos: -100000000, CurrencyCode: "RUB"},
			exp: FakerCoreMoney{Name: name, Currency: currency.Make(currency.RUB)}.Fake(t),
		},
		{
			caseName: "-2.1-0",

			l:   FakerCoreMoney{Name: name, Units: -2, Nanos: -100000000, Currency: currency.Make(currency.RUB)}.Fake(t),
			r:   &money_pb.Money{CurrencyCode: "RUB"},
			exp: FakerCoreMoney{Name: name, Units: -2, Nanos: -100000000, Currency: currency.Make(currency.RUB)}.Fake(t),
		},
		{
			caseName: "0.61-0",

			l:   FakerCoreMoney{Name: name, Nanos: 610000000, Currency: currency.Make(currency.RUB)}.Fake(t),
			r:   &money_pb.Money{CurrencyCode: "RUB"},
			exp: FakerCoreMoney{Name: name, Nanos: 610000000, Currency: currency.Make(currency.RUB)}.Fake(t),
		},
		{
			caseName: "-0.61-0",

			l:   FakerCoreMoney{Name: name, Nanos: -610000000, Currency: currency.Make(currency.RUB)}.Fake(t),
			r:   &money_pb.Money{CurrencyCode: "RUB"},
			exp: FakerCoreMoney{Name: name, Nanos: -610000000, Currency: currency.Make(currency.RUB)}.Fake(t),
		},
	} {
		t.Run(tc.caseName, func(t *testing.T) {
			t.Parallel()

			dif, err := tc.l.DifWithPB(name, tc.r)
			require.Equal(t, tc.exp, dif)
			if tc.expErr != nil {
				require.ErrorIs(t, err, tc.expErr)

				return
			}
			require.NoError(t, err)
		})
	}
}

func TestCoreMoney_Mul(t *testing.T) {
	t.Parallel()

	name := gofakeit.Word()

	for _, tc := range []struct {
		caseName string

		l, r   CoreMoney
		exp    CoreMoney
		expErr error
	}{
		{
			caseName: "invalid_left",

			r:      FakerCoreMoney{Name: name, Currency: currency.Make(currency.RUB)}.Fake(t),
			expErr: ErrMulCheckCurrency,
		},
		{
			caseName: "invalid_right",

			l:      FakerCoreMoney{Name: name, Currency: currency.Make(currency.RUB)}.Fake(t),
			expErr: ErrMulCheckCurrency,
		},
		{
			caseName: "разные_валюты",

			l:      FakerCoreMoney{Name: name, Currency: currency.Make(currency.RUB)}.Fake(t),
			r:      FakerCoreMoney{Name: name, Currency: currency.Make(currency.USD)}.Fake(t),
			expErr: ErrMulCheckCurrency,
		},

		{
			caseName: "нули",

			l:   FakerCoreMoney{Name: name, Currency: currency.Make(currency.RUB)}.Fake(t),
			r:   FakerCoreMoney{Name: name, Currency: currency.Make(currency.RUB)}.Fake(t),
			exp: FakerCoreMoney{Name: name, Currency: currency.Make(currency.RUB)}.Fake(t),
		},
		{
			caseName: "1.1*1",

			l:   FakerCoreMoney{Name: name, Units: 1, Nanos: 1, Currency: currency.Make(currency.RUB)}.Fake(t),
			r:   FakerCoreMoney{Name: name, Units: 1, Currency: currency.Make(currency.RUB)}.Fake(t),
			exp: FakerCoreMoney{Name: name, Units: 1, Nanos: 1, Currency: currency.Make(currency.RUB)}.Fake(t),
		},
		{
			caseName: "1*(-1)",

			l:   FakerCoreMoney{Name: name, Units: 1, Currency: currency.Make(currency.RUB)}.Fake(t),
			r:   FakerCoreMoney{Name: name, Units: -1, Currency: currency.Make(currency.RUB)}.Fake(t),
			exp: FakerCoreMoney{Name: name, Units: -1, Currency: currency.Make(currency.RUB)}.Fake(t),
		},
		{
			caseName: "-1*(-1)",

			l:   FakerCoreMoney{Name: name, Units: -1, Currency: currency.Make(currency.RUB)}.Fake(t),
			r:   FakerCoreMoney{Name: name, Units: -1, Currency: currency.Make(currency.RUB)}.Fake(t),
			exp: FakerCoreMoney{Name: name, Units: 1, Currency: currency.Make(currency.RUB)}.Fake(t),
		},
		{
			caseName: "переполнение_ддробной_части",

			l:   FakerCoreMoney{Name: name, Units: 1, Nanos: 100000000, Currency: currency.Make(currency.RUB)}.Fake(t),
			r:   FakerCoreMoney{Name: name, Units: 10, Currency: currency.Make(currency.RUB)}.Fake(t),
			exp: FakerCoreMoney{Name: name, Units: 11, Currency: currency.Make(currency.RUB)}.Fake(t),
		},
		{
			caseName: "только_дробная_часть",
			l:        FakerCoreMoney{Name: name, Units: 100, Currency: currency.Make(currency.RUB)}.Fake(t),
			r:        FakerCoreMoney{Name: name, Units: 10, Currency: currency.Make(currency.RUB)}.Fake(t),
			exp:      FakerCoreMoney{Name: name, Units: 1000, Currency: currency.Make(currency.RUB)}.Fake(t),
		},
		{
			caseName: "максимально_допустимые_дробные_части",
			l:        FakerCoreMoney{Name: name, Nanos: 999999999, Currency: currency.Make(currency.RUB)}.Fake(t),
			r:        FakerCoreMoney{Name: name, Nanos: 999999999, Currency: currency.Make(currency.RUB)}.Fake(t),
			exp:      FakerCoreMoney{Name: name, Nanos: 999999998, Currency: currency.Make(currency.RUB)}.Fake(t),
		},
		{
			caseName: "единицы_с_девятками",
			l:        FakerCoreMoney{Name: name, Units: 1, Nanos: 900000000, Currency: currency.Make(currency.RUB)}.Fake(t),
			r:        FakerCoreMoney{Name: name, Units: 1, Nanos: 900000000, Currency: currency.Make(currency.RUB)}.Fake(t),
			exp:      FakerCoreMoney{Name: name, Units: 3, Nanos: 610000000, Currency: currency.Make(currency.RUB)}.Fake(t),
		},
		{
			caseName: "единицы_с_максимально_допустимыми_дробными_частями",
			l:        FakerCoreMoney{Name: name, Units: 1, Nanos: 999999999, Currency: currency.Make(currency.RUB)}.Fake(t),
			r:        FakerCoreMoney{Name: name, Units: 1, Nanos: 999999999, Currency: currency.Make(currency.RUB)}.Fake(t),
			exp:      FakerCoreMoney{Name: name, Units: 3, Nanos: 999999996, Currency: currency.Make(currency.RUB)}.Fake(t),
		},
		{
			caseName: "переполнение",

			l:      FakerCoreMoney{Name: name, Units: 5000000000, Currency: currency.Make(currency.RUB)}.Fake(t),
			r:      FakerCoreMoney{Name: name, Units: 5000000000, Currency: currency.Make(currency.RUB)}.Fake(t),
			expErr: ErrMulExecute,
		},
	} {
		t.Run(tc.caseName, func(t *testing.T) {
			t.Parallel()

			res, err := tc.l.Mul(name, tc.r)
			if tc.expErr != nil {
				require.ErrorIs(t, err, tc.expErr)

				return
			}

			require.NoError(t, err)
			require.Equal(t, tc.exp, res)
		})
	}
}

func TestCoreMoney_MulByPB(t *testing.T) {
	t.Parallel()

	name := gofakeit.Word()

	for _, tc := range []struct {
		caseName string

		l CoreMoney
		r *money_pb.Money

		exp    CoreMoney
		expErr error
	}{
		{
			caseName: "invalid_left",

			r:      &money_pb.Money{CurrencyCode: "RUB"},
			expErr: ErrMulByPBCheckCurrency,
		},
		{
			caseName: "invalid_right",

			l:      FakerCoreMoney{Name: name, Currency: currency.Make(currency.RUB)}.Fake(t),
			r:      &money_pb.Money{},
			expErr: ErrMulByPBFromProto,
		},
		{
			caseName: "разные_валюты",

			l:      FakerCoreMoney{Name: name, Currency: currency.Make(currency.RUB)}.Fake(t),
			r:      &money_pb.Money{CurrencyCode: currency.USD.String()},
			expErr: ErrMulByPBCheckCurrency,
		},

		{
			caseName: "нули",

			l:   FakerCoreMoney{Name: name, Currency: currency.Make(currency.RUB)}.Fake(t),
			r:   &money_pb.Money{CurrencyCode: "RUB"},
			exp: FakerCoreMoney{Name: name, Currency: currency.Make(currency.RUB)}.Fake(t),
		},
		{
			caseName: "1.1*1",

			l:   FakerCoreMoney{Name: name, Units: 1, Nanos: 1, Currency: currency.Make(currency.RUB)}.Fake(t),
			r:   &money_pb.Money{Units: 1, CurrencyCode: "RUB"},
			exp: FakerCoreMoney{Name: name, Units: 1, Nanos: 1, Currency: currency.Make(currency.RUB)}.Fake(t),
		},
		{
			caseName: "переполнение_ддробной_части",

			l:   FakerCoreMoney{Name: name, Units: 1, Nanos: 100000000, Currency: currency.Make(currency.RUB)}.Fake(t),
			r:   &money_pb.Money{Units: 10, CurrencyCode: "RUB"},
			exp: FakerCoreMoney{Name: name, Units: 11, Currency: currency.Make(currency.RUB)}.Fake(t),
		},
		{
			caseName: "только_дробная_часть",
			l:        FakerCoreMoney{Name: name, Units: 100, Currency: currency.Make(currency.RUB)}.Fake(t),
			r:        &money_pb.Money{Units: 10, CurrencyCode: "RUB"},
			exp:      FakerCoreMoney{Name: name, Units: 1000, Currency: currency.Make(currency.RUB)}.Fake(t),
		},
		{
			caseName: "максимально_допустимые_дробные_части",
			l:        FakerCoreMoney{Name: name, Nanos: 999999999, Currency: currency.Make(currency.RUB)}.Fake(t),
			r:        &money_pb.Money{Nanos: 999999999, CurrencyCode: "RUB"},
			exp:      FakerCoreMoney{Name: name, Nanos: 999999998, Currency: currency.Make(currency.RUB)}.Fake(t),
		},
		{
			caseName: "единицы_с_девятками",
			l:        FakerCoreMoney{Name: name, Units: 1, Nanos: 900000000, Currency: currency.Make(currency.RUB)}.Fake(t),
			r:        &money_pb.Money{Units: 1, Nanos: 900000000, CurrencyCode: "RUB"},
			exp:      FakerCoreMoney{Name: name, Units: 3, Nanos: 610000000, Currency: currency.Make(currency.RUB)}.Fake(t),
		},
		{
			caseName: "единицы_с_максимально_допустимыми_дробными_частями",
			l:        FakerCoreMoney{Name: name, Units: 1, Nanos: 999999999, Currency: currency.Make(currency.RUB)}.Fake(t),
			r:        &money_pb.Money{Units: 1, Nanos: 999999999, CurrencyCode: "RUB"},
			exp:      FakerCoreMoney{Name: name, Units: 3, Nanos: 999999996, Currency: currency.Make(currency.RUB)}.Fake(t),
		},
		{
			caseName: "переполнение",

			l:      FakerCoreMoney{Name: name, Units: 5000000000, Currency: currency.Make(currency.RUB)}.Fake(t),
			r:      &money_pb.Money{Units: 5000000000, CurrencyCode: "RUB"},
			expErr: ErrMulByPBExecute,
		},
	} {
		t.Run(tc.caseName, func(t *testing.T) {
			t.Parallel()

			res, err := tc.l.MulByPB(name, tc.r)
			if tc.expErr != nil {
				require.ErrorIs(t, err, tc.expErr)

				return
			}

			require.NoError(t, err)
			require.Equal(t, tc.exp, res)
		})
	}
}

func TestCoreMoney_MulByDec(t *testing.T) {
	t.Parallel()

	name := gofakeit.Word()

	for _, tc := range []struct {
		caseName string

		money  CoreMoney
		factor int64
		exp    CoreMoney
	}{
		{
			caseName: "нет_валюты",

			factor: 0,
		},
		{
			caseName: "нулевой_множитель",

			money:  FakerCoreMoney{Name: name, Currency: currency.Make(currency.RUB)}.Fake(t),
			factor: 0,
			exp:    FakerCoreMoney{Name: name, Currency: currency.Make(currency.RUB)}.Fake(t),
		},
		{
			caseName: "единичный_множитель",

			money:  FakerCoreMoney{Name: name, Units: 1, Nanos: 1, Currency: currency.Make(currency.RUB)}.Fake(t),
			factor: 1,
			exp:    FakerCoreMoney{Name: name, Units: 1, Nanos: 1, Currency: currency.Make(currency.RUB)}.Fake(t),
		},
		{
			caseName: "сдвиг_дроби_в_целую_часть",

			money:  FakerCoreMoney{Name: name, Units: 1, Nanos: 100000000, Currency: currency.Make(currency.RUB)}.Fake(t),
			factor: 10,
			exp:    FakerCoreMoney{Name: name, Units: 11, Currency: currency.Make(currency.RUB)}.Fake(t),
		},
		{
			caseName: "только_целая_часть",
			money:    FakerCoreMoney{Name: name, Units: 100, Currency: currency.Make(currency.RUB)}.Fake(t),
			factor:   10,
			exp:      FakerCoreMoney{Name: name, Units: 1000, Currency: currency.Make(currency.RUB)}.Fake(t),
		},
		{
			caseName: "только_дробная_часть",
			money:    FakerCoreMoney{Name: name, Units: 100, Currency: currency.Make(currency.RUB)}.Fake(t),
			factor:   10,
			exp:      FakerCoreMoney{Name: name, Units: 1000, Currency: currency.Make(currency.RUB)}.Fake(t),
		},
		{
			caseName: "переполнение",

			money:  FakerCoreMoney{Name: name, Units: 5000000000, Currency: currency.Make(currency.RUB)}.Fake(t),
			factor: 5000000000,
			exp:    FakerCoreMoney{Name: name, Currency: currency.Make(currency.RUB)}.Fake(t),
		},
	} {
		t.Run(tc.caseName, func(t *testing.T) {
			t.Parallel()

			res := tc.money.MulByDec(name, tc.factor)
			require.Equal(t, tc.exp, res)
		})
	}
}

func TestCoreMoney_AtRate(t *testing.T) {
	t.Parallel()

	nameRand := gofakeit.Word()

	for _, tc := range []struct {
		name string

		money CoreMoney
		rate  Rate

		exp    CoreMoney
		expErr error
	}{
		{
			name: "все_пустое",

			exp:    FakerCoreMoney{NotValid: true}.Fake(t),
			expErr: ErrAtRateInvalidMoney,
		},
		{
			name: "пустая_денежная_сумма",

			money:  CoreMoney{},
			rate:   FakerRate{Name: nameRand, Units: 1, FromCurrency: currency.Make(currency.RUB), ToCurrency: currency.Make(currency.USD)}.Fake(t),
			exp:    CoreMoney{},
			expErr: ErrAtRateInvalidMoney,
		},
		{
			name: "пустой_курс",

			money:  FakerCoreMoney{Name: nameRand, Currency: currency.Make(currency.RUB)}.Fake(t),
			rate:   Rate{},
			exp:    CoreMoney{},
			expErr: ErrAtRateInvalidRate,
		},
		{
			name: "разные_валюты",

			money:  FakerCoreMoney{Name: nameRand, Currency: currency.Make(currency.RUB)}.Fake(t),
			rate:   FakerRate{Name: nameRand, FromCurrency: currency.Make(currency.USD), ToCurrency: currency.Make(currency.BYN)}.Fake(t),
			expErr: ErrAtRateCurrencyMismatch,
		},
		{
			name: "1.1*1",

			money: FakerCoreMoney{Name: nameRand, Units: 1, Nanos: 1, Currency: currency.Make(currency.RUB)}.Fake(t),
			rate:  FakerRate{Name: nameRand, Units: 1, FromCurrency: currency.Make(currency.RUB), ToCurrency: currency.Make(currency.USD)}.Fake(t),
			exp:   FakerCoreMoney{Name: nameRand, Units: 1, Nanos: 1, Currency: currency.Make(currency.USD)}.Fake(t),
		},
		{
			name: "1*(-1)",

			money: FakerCoreMoney{Name: nameRand, Units: 1, Currency: currency.Make(currency.RUB)}.Fake(t),
			rate:  FakerRate{Name: nameRand, Units: -1, FromCurrency: currency.Make(currency.RUB), ToCurrency: currency.Make(currency.USD)}.Fake(t),
			exp:   FakerCoreMoney{Name: nameRand, Units: -1, Currency: currency.Make(currency.USD)}.Fake(t),
		},
		{
			name: "-1*(-1)",

			money: FakerCoreMoney{Name: nameRand, Units: -1, Currency: currency.Make(currency.RUB)}.Fake(t),
			rate:  FakerRate{Name: nameRand, Units: -1, FromCurrency: currency.Make(currency.RUB), ToCurrency: currency.Make(currency.USD)}.Fake(t),
			exp:   FakerCoreMoney{Name: nameRand, Units: 1, Currency: currency.Make(currency.USD)}.Fake(t),
		},
		{
			name: "переполнение_ддробной_части",

			money: FakerCoreMoney{Name: nameRand, Units: 1, Nanos: 100000000, Currency: currency.Make(currency.RUB)}.Fake(t),
			rate:  FakerRate{Name: nameRand, Units: 10, FromCurrency: currency.Make(currency.RUB), ToCurrency: currency.Make(currency.USD)}.Fake(t),
			exp:   FakerCoreMoney{Name: nameRand, Units: 11, Currency: currency.Make(currency.USD)}.Fake(t),
		},
		{
			name:  "только_дробная_часть",
			money: FakerCoreMoney{Name: nameRand, Units: 100, Currency: currency.Make(currency.RUB)}.Fake(t),
			rate:  FakerRate{Name: nameRand, Units: 10, FromCurrency: currency.Make(currency.RUB), ToCurrency: currency.Make(currency.USD)}.Fake(t),
			exp:   FakerCoreMoney{Name: nameRand, Units: 1000, Currency: currency.Make(currency.USD)}.Fake(t),
		},
		{
			name:  "максимально_допустимые_дробные_части",
			money: FakerCoreMoney{Name: nameRand, Nanos: 999999999, Currency: currency.Make(currency.RUB)}.Fake(t),
			rate:  FakerRate{Name: nameRand, Nanos: 999999999, FromCurrency: currency.Make(currency.RUB), ToCurrency: currency.Make(currency.USD)}.Fake(t),
			exp:   FakerCoreMoney{Name: nameRand, Nanos: 999999998, Currency: currency.Make(currency.USD)}.Fake(t),
		},
		{
			name:  "единицы_с_девятками",
			money: FakerCoreMoney{Name: nameRand, Units: 1, Nanos: 900000000, Currency: currency.Make(currency.RUB)}.Fake(t),
			rate:  FakerRate{Name: nameRand, Units: 1, Nanos: 900000000, FromCurrency: currency.Make(currency.RUB), ToCurrency: currency.Make(currency.USD)}.Fake(t),
			exp:   FakerCoreMoney{Name: nameRand, Units: 3, Nanos: 610000000, Currency: currency.Make(currency.USD)}.Fake(t),
		},
		{
			name:  "единицы_с_максимально_допустимыми_дробными_частями",
			money: FakerCoreMoney{Name: nameRand, Units: 1, Nanos: 999999999, Currency: currency.Make(currency.RUB)}.Fake(t),
			rate:  FakerRate{Name: nameRand, Units: 1, Nanos: 999999999, FromCurrency: currency.Make(currency.RUB), ToCurrency: currency.Make(currency.USD)}.Fake(t),
			exp:   FakerCoreMoney{Name: nameRand, Units: 3, Nanos: 999999996, Currency: currency.Make(currency.USD)}.Fake(t),
		},

		{
			name: "дробный_курс_умножение",

			money: FakerCoreMoney{Name: nameRand, Units: 2, Currency: currency.Make(currency.RUB)}.Fake(t),
			rate:  FakerRate{Name: nameRand, Units: 1, Nanos: 500_000_000, FromCurrency: currency.Make(currency.RUB), ToCurrency: currency.Make(currency.USD)}.Fake(t),
			exp:   FakerCoreMoney{Name: nameRand, Units: 3, Currency: currency.Make(currency.USD)}.Fake(t),
		},
		{
			name: "курс_только_наносы_умножение",

			money: FakerCoreMoney{Name: nameRand, Units: 10, Currency: currency.Make(currency.RUB)}.Fake(t),
			rate:  FakerRate{Name: nameRand, Nanos: 500_000_000, FromCurrency: currency.Make(currency.RUB), ToCurrency: currency.Make(currency.USD)}.Fake(t),
			exp:   FakerCoreMoney{Name: nameRand, Units: 5, Currency: currency.Make(currency.USD)}.Fake(t),
		},
		{
			name: "отрицательные_деньги_с_наносами_умножение",

			money: FakerCoreMoney{Name: nameRand, Units: -2, Nanos: -500_000_000, Currency: currency.Make(currency.RUB)}.Fake(t),
			rate:  FakerRate{Name: nameRand, Units: 2, FromCurrency: currency.Make(currency.RUB), ToCurrency: currency.Make(currency.USD)}.Fake(t),
			exp:   FakerCoreMoney{Name: nameRand, Units: -5, Currency: currency.Make(currency.USD)}.Fake(t),
		},
		{
			name: "переполнение_нормализации_mul",

			money: CoreMoney{
				name:     nameRand,
				units:    4294967296,
				nanos:    999999999,
				currency: currency.Make(currency.RUB),
				valid:    true,
			},
			rate: FakerRate{
				Name:         nameRand,
				Units:        4294967295,
				Nanos:        999999999,
				FromCurrency: currency.Make(currency.RUB),
				ToCurrency:   currency.Make(currency.USD),
			}.Fake(t),
			expErr: ErrAtRateMul,
		},
		{
			name: "деление_нули",

			money:  FakerCoreMoney{Name: nameRand, Currency: currency.Make(currency.RUB)}.Fake(t),
			rate:   FakerRate{Name: nameRand, FromCurrency: currency.Make(currency.USD), ToCurrency: currency.Make(currency.RUB)}.Fake(t),
			exp:    CoreMoney{},
			expErr: ErrAtRateDiv,
		},
		{
			name: "деление_положительные",

			money: FakerCoreMoney{Name: nameRand, Units: 6, Currency: currency.Make(currency.RUB)}.Fake(t),
			rate:  FakerRate{Name: nameRand, Units: 2, FromCurrency: currency.Make(currency.USD), ToCurrency: currency.Make(currency.RUB)}.Fake(t),
			exp:   FakerCoreMoney{Name: nameRand, Units: 3, Currency: currency.Make(currency.USD)}.Fake(t),
		},
		{
			name: "деление_дробный_результат",

			money: FakerCoreMoney{Name: nameRand, Units: 5, Currency: currency.Make(currency.RUB)}.Fake(t),
			rate:  FakerRate{Name: nameRand, Units: 2, FromCurrency: currency.Make(currency.USD), ToCurrency: currency.Make(currency.RUB)}.Fake(t),
			exp:   FakerCoreMoney{Name: nameRand, Units: 2, Nanos: 500_000_000, Currency: currency.Make(currency.USD)}.Fake(t),
		},
		{
			name: "1/(-1)",

			money: FakerCoreMoney{Name: nameRand, Units: 1, Currency: currency.Make(currency.RUB)}.Fake(t),
			rate:  FakerRate{Name: nameRand, Units: -1, FromCurrency: currency.Make(currency.USD), ToCurrency: currency.Make(currency.RUB)}.Fake(t),
			exp:   FakerCoreMoney{Name: nameRand, Units: -1, Currency: currency.Make(currency.USD)}.Fake(t),
		},
		{
			name: "-1/(-1)",

			money: FakerCoreMoney{Name: nameRand, Units: -1, Currency: currency.Make(currency.RUB)}.Fake(t),
			rate:  FakerRate{Name: nameRand, Units: -1, FromCurrency: currency.Make(currency.USD), ToCurrency: currency.Make(currency.RUB)}.Fake(t),
			exp:   FakerCoreMoney{Name: nameRand, Units: 1, Currency: currency.Make(currency.USD)}.Fake(t),
		},
		{
			name: "деление_дробные_части",

			money: FakerCoreMoney{Name: nameRand, Units: 5, Nanos: 500_000_000, Currency: currency.Make(currency.RUB)}.Fake(t),
			rate:  FakerRate{Name: nameRand, Units: 2, FromCurrency: currency.Make(currency.USD), ToCurrency: currency.Make(currency.RUB)}.Fake(t),
			exp:   FakerCoreMoney{Name: nameRand, Units: 2, Nanos: 750_000_000, Currency: currency.Make(currency.USD)}.Fake(t),
		},
		{
			name: "деление_только_дробная_часть",

			money: FakerCoreMoney{Name: nameRand, Nanos: 500_000_000, Currency: currency.Make(currency.RUB)}.Fake(t),
			rate:  FakerRate{Name: nameRand, Nanos: 100_000_000, FromCurrency: currency.Make(currency.USD), ToCurrency: currency.Make(currency.RUB)}.Fake(t),
			exp:   FakerCoreMoney{Name: nameRand, Units: 5, Currency: currency.Make(currency.USD)}.Fake(t),
		},
		{
			name: "деление_округление",

			money: FakerCoreMoney{Name: nameRand, Units: 10, Currency: currency.Make(currency.RUB)}.Fake(t),
			rate:  FakerRate{Name: nameRand, Units: 3, FromCurrency: currency.Make(currency.USD), ToCurrency: currency.Make(currency.RUB)}.Fake(t),
			exp:   FakerCoreMoney{Name: nameRand, Units: 3, Nanos: 333_333_333, Currency: currency.Make(currency.USD)}.Fake(t),
		},
		{
			name: "дробный_курс_деление",

			money: FakerCoreMoney{Name: nameRand, Units: 3, Currency: currency.Make(currency.RUB)}.Fake(t),
			rate:  FakerRate{Name: nameRand, Units: 1, Nanos: 500_000_000, FromCurrency: currency.Make(currency.USD), ToCurrency: currency.Make(currency.RUB)}.Fake(t),
			exp:   FakerCoreMoney{Name: nameRand, Units: 2, Currency: currency.Make(currency.USD)}.Fake(t),
		},
		{
			name: "курс_только_наносы_деление",

			money: FakerCoreMoney{Name: nameRand, Units: 1, Currency: currency.Make(currency.RUB)}.Fake(t),
			rate:  FakerRate{Name: nameRand, Nanos: 500_000_000, FromCurrency: currency.Make(currency.USD), ToCurrency: currency.Make(currency.RUB)}.Fake(t),
			exp:   FakerCoreMoney{Name: nameRand, Units: 2, Currency: currency.Make(currency.USD)}.Fake(t),
		},
		{
			name: "результат_деления_меньше_единицы",

			money: FakerCoreMoney{Name: nameRand, Units: 1, Currency: currency.Make(currency.RUB)}.Fake(t),
			rate:  FakerRate{Name: nameRand, Units: 3, FromCurrency: currency.Make(currency.USD), ToCurrency: currency.Make(currency.RUB)}.Fake(t),
			exp:   FakerCoreMoney{Name: nameRand, Nanos: 333_333_333, Currency: currency.Make(currency.USD)}.Fake(t),
		},
		{
			name: "отрицательные_деньги_с_наносами_деление",

			money: FakerCoreMoney{Name: nameRand, Units: -2, Nanos: -500_000_000, Currency: currency.Make(currency.RUB)}.Fake(t),
			rate:  FakerRate{Name: nameRand, Units: 2, FromCurrency: currency.Make(currency.USD), ToCurrency: currency.Make(currency.RUB)}.Fake(t),
			exp:   FakerCoreMoney{Name: nameRand, Units: -1, Nanos: -250_000_000, Currency: currency.Make(currency.USD)}.Fake(t),
		},
		{
			name: "переполнение_умножения",

			money:  CoreMoney{name: nameRand, units: 5000000000, currency: currency.Make(currency.RUB), valid: true},
			rate:   FakerRate{Name: nameRand, Units: 5000000000, FromCurrency: currency.Make(currency.RUB), ToCurrency: currency.Make(currency.USD)}.Fake(t),
			expErr: ErrAtRateMul,
		},
		{
			name: "переполнение_деления",

			money:  CoreMoney{name: nameRand, units: 18446744074, currency: currency.Make(currency.RUB), valid: true},
			rate:   FakerRate{Name: nameRand, Units: 1, FromCurrency: currency.Make(currency.USD), ToCurrency: currency.Make(currency.RUB)}.Fake(t),
			expErr: ErrAtRateDiv,
		},
	} {
		t.Run(tc.name, func(t *testing.T) {
			t.Parallel()

			res, err := tc.money.AtRate(tc.rate)
			if tc.expErr != nil {
				require.ErrorIs(t, err, tc.expErr)

				return
			}
			require.NoError(t, err)

			require.Equal(t, tc.exp, res)
		})
	}
}
