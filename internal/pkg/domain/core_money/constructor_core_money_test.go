package core_money

import (
	"testing"

	"autopark/internal/pkg/domain/currency"

	"github.com/brianvoe/gofakeit/v7"
	"github.com/stretchr/testify/require"
	money_pb "google.golang.org/genproto/googleapis/type/money"
)

func TestCoreMoney_FromF64(t *testing.T) {
	t.Parallel()

	name := gofakeit.Name()

	for _, tc := range []struct {
		caseName string

		value        float64
		currencyCode currency.Code

		exp        FakerCoreMoney
		expInvalid bool
	}{
		{
			caseName:   "нет_валюты",
			exp:        FakerCoreMoney{Name: name, NotValid: true},
			expInvalid: true,
		},
		{
			caseName: "ноль",

			currencyCode: "RUB",
			exp:          FakerCoreMoney{Name: name, Currency: currency.Make(currency.RUB)},
		},
		{
			caseName: "подкапотные_девятки_не_вылезают",

			value:        801.8,
			currencyCode: "RUB",
			exp:          FakerCoreMoney{Name: name, Units: 801, Nanos: 800000000, Currency: currency.Make(currency.RUB)},
		},
		{
			caseName: "подкапотные_девятки_не_вылезают_в_отрицательном_числе",

			value:        -801.8,
			currencyCode: "RUB",
			exp:          FakerCoreMoney{Name: name, Units: -801, Nanos: -800000000, Currency: currency.Make(currency.RUB)},
		},
		{
			caseName: "девять_девяток_остаются",

			value:        801.999999999,
			currencyCode: "RUB",
			exp:          FakerCoreMoney{Name: name, Units: 801, Nanos: 999999999, Currency: currency.Make(currency.RUB)},
		},
		{
			caseName: "десять_девяток_округляются",

			value:        801.9999999999,
			currencyCode: "RUB",
			exp:          FakerCoreMoney{Name: name, Units: 802, Currency: currency.Make(currency.RUB)},
		},
		{
			caseName: "округление_с_инкрементом_в_дробной_части",

			value:        801.8999999999,
			currencyCode: "RUB",
			exp:          FakerCoreMoney{Name: name, Units: 801, Nanos: 900000000, Currency: currency.Make(currency.RUB)},
		},
	} {
		t.Run(tc.caseName, func(t *testing.T) {
			t.Parallel()

			m := FromF64(name, tc.value, currency.Make(tc.currencyCode))
			require.Equal(t, tc.exp.Fake(t), m)
			if tc.expInvalid {
				require.True(t, m.NotIsValid())
				require.NotNil(t, m.Validate())

				return
			}

			require.False(t, m.NotIsValid())
			require.Nil(t, m.Validate())
		})
	}
}

func TestCoreMoney_FromU64Exp100(t *testing.T) {
	t.Parallel()

	name := gofakeit.Name()

	for _, tc := range []struct {
		caseName string

		value        uint64
		currencyCode currency.Code

		exp        FakerCoreMoney
		expInvalid bool
	}{
		{
			caseName:   "нет_валюты",
			exp:        FakerCoreMoney{Name: name, NotValid: true},
			expInvalid: true,
		},
		{
			caseName: "ноль",

			currencyCode: "RUB",
			exp:          FakerCoreMoney{Name: name, Currency: currency.Make(currency.RUB)},
		},
		{
			caseName:     "копейка",
			value:        1,
			currencyCode: "RUB",
			exp:          FakerCoreMoney{Name: name, Nanos: 10000000, Currency: currency.Make(currency.RUB)},
		},
		{
			caseName:     "одиннадцать_копеек",
			value:        11,
			currencyCode: "RUB",
			exp:          FakerCoreMoney{Name: name, Nanos: 110000000, Currency: currency.Make(currency.RUB)},
		},
		{
			caseName: "подкапотные_девятки_не_вылезают",

			value:        80180,
			currencyCode: "RUB",
			exp:          FakerCoreMoney{Name: name, Units: 801, Nanos: 800_000_000, Currency: currency.Make(currency.RUB)},
		},
		{
			caseName: "две_девятки_остаются",

			value:        80199,
			currencyCode: "RUB",
			exp:          FakerCoreMoney{Name: name, Units: 801, Nanos: 990_000_000, Currency: currency.Make(currency.RUB)},
		},
	} {
		t.Run(tc.caseName, func(t *testing.T) {
			t.Parallel()

			m := FromU64Exp100(name, tc.value, currency.Make(tc.currencyCode))
			require.Equal(t, tc.exp.Fake(t), m)
			if tc.expInvalid {
				require.True(t, m.NotIsValid())
				require.NotNil(t, m.Validate())

				return
			}

			require.False(t, m.NotIsValid())
			require.Nil(t, m.Validate())
		})
	}
}

func TestCoreMoney_FromI64Exp100(t *testing.T) {
	t.Parallel()

	name := gofakeit.Name()

	for _, tc := range []struct {
		caseName string

		value        int64
		currencyCode currency.Code

		exp        FakerCoreMoney
		expInvalid bool
	}{
		{
			caseName:   "нет_валюты",
			exp:        FakerCoreMoney{Name: name, NotValid: true},
			expInvalid: true,
		},
		{
			caseName: "ноль",

			currencyCode: "RUB",
			exp:          FakerCoreMoney{Name: name, Currency: currency.Make(currency.RUB)},
		},
		{
			caseName:     "копейка",
			value:        1,
			currencyCode: "RUB",
			exp:          FakerCoreMoney{Name: name, Nanos: 10000000, Currency: currency.Make(currency.RUB)},
		},
		{
			caseName:     "минус_копейка",
			value:        -1,
			currencyCode: "RUB",
			exp:          FakerCoreMoney{Name: name, Nanos: -10000000, Currency: currency.Make(currency.RUB)},
		},
		{
			caseName:     "одиннадцать_копеек",
			value:        11,
			currencyCode: "RUB",
			exp:          FakerCoreMoney{Name: name, Nanos: 110000000, Currency: currency.Make(currency.RUB)},
		},
		{
			caseName:     "минус_одиннадцать_копеек",
			value:        -11,
			currencyCode: "RUB",
			exp:          FakerCoreMoney{Name: name, Nanos: -110000000, Currency: currency.Make(currency.RUB)},
		},
		{
			caseName: "подкапотные_девятки_не_вылезают",

			value:        80180,
			currencyCode: "RUB",
			exp:          FakerCoreMoney{Name: name, Units: 801, Nanos: 800000000, Currency: currency.Make(currency.RUB)},
		},
		{
			caseName: "подкапотные_девятки_не_вылезают_отрицательного_значения",

			value:        -80180,
			currencyCode: "RUB",
			exp:          FakerCoreMoney{Name: name, Units: -801, Nanos: -800000000, Currency: currency.Make(currency.RUB)},
		},
		{
			caseName: "две_девятки_остаются",

			value:        80199,
			currencyCode: "RUB",
			exp:          FakerCoreMoney{Name: name, Units: 801, Nanos: 990000000, Currency: currency.Make(currency.RUB)},
		},
		{
			caseName: "две_девятки_остаются_для_отрицательного_значения",

			value:        -80199,
			currencyCode: "RUB",
			exp:          FakerCoreMoney{Name: name, Units: -801, Nanos: -990000000, Currency: currency.Make(currency.RUB)},
		},
	} {
		t.Run(tc.caseName, func(t *testing.T) {
			t.Parallel()

			m := FromI64Exp100(name, tc.value, currency.Make(tc.currencyCode))
			require.Equal(t, tc.exp.Fake(t), m)
			if tc.expInvalid {
				require.True(t, m.NotIsValid())
				require.NotNil(t, m.Validate())

				return
			}

			require.False(t, m.NotIsValid())
			require.Nil(t, m.Validate())
		})
	}
}

func TestCoreMoney_TryFromProto(t *testing.T) {
	t.Parallel()

	name := gofakeit.Name()

	for _, tc := range []struct {
		caseName string

		value *money_pb.Money

		exp    FakerCoreMoney
		expErr error
	}{
		{
			caseName: "нулевой_указатель",
			exp:      FakerCoreMoney{Name: name, NotValid: true},
		},

		{
			caseName: "нет_валюты",

			value:  &money_pb.Money{},
			exp:    FakerCoreMoney{Name: name, NotValid: true},
			expErr: ErrNoCurrency,
		},
		{
			caseName: "разные_знаки",

			value: &money_pb.Money{
				Units:        1,
				Nanos:        -1,
				CurrencyCode: currency.Rand(t).GetCode().String(),
			},
			exp:    FakerCoreMoney{Name: name, NotValid: true},
			expErr: ErrSignMatches,
		},
		{
			caseName: "невалидная_дробная_часть",

			value: &money_pb.Money{
				Units:        -1,
				Nanos:        int32(nanosMin) - 1,
				CurrencyCode: currency.Rand(t).GetCode().String(),
			},
			exp:    FakerCoreMoney{Name: name, NotValid: true},
			expErr: ErrNanosOutOfRange,
		},

		{
			caseName: "ноль",

			value: &money_pb.Money{CurrencyCode: "RUB"},
			exp:   FakerCoreMoney{Name: name, Currency: currency.Make(currency.RUB)},
		},
		{
			caseName: "подкапотные_девятки_не_вылезают",

			value: &money_pb.Money{Units: 801, Nanos: 800000000, CurrencyCode: "RUB"},
			exp:   FakerCoreMoney{Name: name, Units: 801, Nanos: 800000000, Currency: currency.Make(currency.RUB)},
		},
		{
			caseName: "девять_девяток_остаются",

			value: &money_pb.Money{Units: 801, Nanos: 999999999, CurrencyCode: "RUB"},
			exp:   FakerCoreMoney{Name: name, Units: 801, Nanos: 999999999, Currency: currency.Make(currency.RUB)},
		},
	} {
		t.Run(tc.caseName, func(t *testing.T) {
			t.Parallel()

			m, err := TryFromProto(name, tc.value)
			require.Equal(t, tc.exp.Fake(t), m)
			empty := CoreMoney{name: name}

			switch {
			case tc.expErr != nil:
				require.ErrorIs(t, err, tc.expErr)
				require.True(t, m.NotIsValid())
				require.NotNil(t, m.Validate())

			case m == empty:
				require.ErrorIs(t, err, tc.expErr)
				require.True(t, m.NotIsValid())
				require.NotNil(t, m.Validate())

			default:
				require.NoError(t, err)
				require.False(t, m.NotIsValid())
				require.Nil(t, m.Validate())
			}
		})
	}
}

func TestCoreMoney_TryFromF64ToProto(t *testing.T) {
	t.Parallel()

	for _, tc := range []struct {
		caseName string

		value        float64
		currencyCode currency.Code

		exp    *money_pb.Money
		expErr error
	}{
		{
			caseName: "нет_валюты",
			exp:      &money_pb.Money{},
		},
		{
			caseName: "ноль",

			currencyCode: "RUB",
			exp:          &money_pb.Money{CurrencyCode: "RUB"},
		},
		{
			caseName: "подкапотные_девятки_не_вылезают",

			value:        801.8,
			currencyCode: "RUB",
			exp:          &money_pb.Money{Units: 801, Nanos: 800000000, CurrencyCode: "RUB"},
		},
		{
			caseName: "девять_девяток_остаются",

			value:        801.999999999,
			currencyCode: "RUB",
			exp:          &money_pb.Money{Units: 801, Nanos: 999999999, CurrencyCode: "RUB"},
		},
		{
			caseName: "десять_девяток_округляются",

			value:        801.9999999999,
			currencyCode: "RUB",
			exp:          &money_pb.Money{Units: 802, CurrencyCode: "RUB"},
		},
		{
			caseName: "округление_с_инкрементом_в_дробной_части",

			value:        801.8999999999,
			currencyCode: "RUB",
			exp:          &money_pb.Money{Units: 801, Nanos: 900000000, CurrencyCode: "RUB"},
		},
	} {
		t.Run(tc.caseName, func(t *testing.T) {
			t.Parallel()

			m := TryFromF64ToProto(tc.value, tc.currencyCode)
			require.Equal(t, tc.exp, m)
		})
	}
}
