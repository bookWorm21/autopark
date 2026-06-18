package core_money

import (
	"testing"

	"autopark/internal/pkg/domain/currency"

	"github.com/brianvoe/gofakeit/v7"
	"github.com/stretchr/testify/require"
)

func TestCoreMoney_isValid(t *testing.T) {
	t.Parallel()

	for _, tc := range []struct {
		name string

		nameMoney string
		u         units
		n         nanos
		code      currency.Code

		exp bool
	}{
		{
			name: "нет_имени",

			code: currency.RandCode(t),
			exp:  false,
		},
		{
			name: "нет_валюты",

			nameMoney: gofakeit.Name(),
			exp:       false,
		},
		{
			name: "отрицательное_число",

			nameMoney: gofakeit.Name(),
			u:         -1,
			n:         -1,
			code:      currency.RandCode(t),

			exp: true,
		},

		{
			name: "отрицательная_целая_и_положительная_дробная_части",

			nameMoney: gofakeit.Name(),
			u:         -1,
			n:         1,
			code:      currency.RandCode(t),

			exp: false,
		},

		{
			name: "положительное_число",

			nameMoney: gofakeit.Name(),
			u:         1,
			n:         1,
			code:      currency.RandCode(t),

			exp: true,
		},

		{
			name: "положительная_целая_и_отрицательная_дробные_части",

			nameMoney: gofakeit.Name(),
			u:         1,
			n:         -1,
			code:      currency.RandCode(t),

			exp: false,
		},

		{
			name: "переполнение_положительной_дробной_части",

			nameMoney: gofakeit.Name(),
			u:         3,
			n:         1000_000_000,
			code:      currency.RandCode(t),

			exp: false,
		},

		{
			name: "переполнение_отрицательной_дробной_части",

			nameMoney: gofakeit.Name(),
			u:         3,
			n:         -1000_000_000,
			code:      currency.RandCode(t),

			exp: false,
		},
	} {
		t.Run(tc.name, func(t *testing.T) {
			t.Parallel()

			valid := isValid(tc.nameMoney, tc.u, tc.n, tc.code)
			require.Equal(t, tc.exp, valid)
		})
	}
}

func TestCoreMoney_IsValid(t *testing.T) {
	t.Parallel()

	for _, tc := range []struct {
		name   string
		m      CoreMoney
		expect bool
	}{
		{
			name:   "false",
			m:      CoreMoney{},
			expect: false,
		},
		{
			name:   "true",
			m:      CoreMoney{valid: true},
			expect: true,
		},
	} {
		t.Run(tc.name, func(t *testing.T) {
			t.Parallel()

			require.Equal(t, tc.expect, tc.m.IsValid())
		})
	}
}

func TestCoreMoney_NotIsValid(t *testing.T) {
	t.Parallel()

	for _, tc := range []struct {
		name   string
		m      CoreMoney
		expect bool
	}{
		{
			name:   "false",
			m:      CoreMoney{valid: true},
			expect: false,
		},
		{
			name:   "true",
			m:      CoreMoney{},
			expect: true,
		},
	} {
		t.Run(tc.name, func(t *testing.T) {
			t.Parallel()

			require.Equal(t, tc.expect, tc.m.NotIsValid())
		})
	}
}

func TestCoreMoney_IsZero(t *testing.T) {
	t.Parallel()

	name := gofakeit.Word()

	for _, tc := range []struct {
		caseName string

		m   CoreMoney
		exp bool
	}{
		{
			caseName: "нет_валюты",
			exp:      true,
		},
		{
			caseName: "ноль",

			m:   FakerCoreMoney{Name: name, Currency: currency.Make(currency.RUB)}.Fake(t),
			exp: true,
		},
		{
			caseName: "отрицательная_целая_и_положительная_дробная_части",

			m:   FakerCoreMoney{Name: name, Units: -1, Nanos: +1, Currency: currency.Make(currency.RUB)}.Fake(t),
			exp: false,
		},
		{
			caseName: "отрицательное_число",

			m:   FakerCoreMoney{Name: name, Units: -1, Nanos: -1, Currency: currency.Make(currency.RUB)}.Fake(t),
			exp: false,
		},
		{
			caseName: "положительное_число",

			m:   FakerCoreMoney{Name: name, Units: +1, Nanos: +1, Currency: currency.Make(currency.RUB)}.Fake(t),
			exp: false,
		},
		{
			caseName: "положительная_целая_и_отрицательная_дробная_части",

			m:   FakerCoreMoney{Name: name, Units: +1, Nanos: -1, Currency: currency.Make(currency.RUB)}.Fake(t),
			exp: false,
		},
	} {
		t.Run(tc.caseName, func(t *testing.T) {
			t.Parallel()

			require.Equal(t, tc.exp, tc.m.IsZero())
		})
	}
}

func TestCoreMoney_IsPositive(t *testing.T) {
	t.Parallel()

	name := gofakeit.Word()

	for _, tc := range []struct {
		caseName string

		m   CoreMoney
		exp bool
	}{
		{
			caseName: "нет_валюты",
			exp:      false,
		},
		{
			caseName: "ноль",
			m:        FakerCoreMoney{Name: name, Currency: currency.Make(currency.RUB)}.Fake(t),
			exp:      false,
		},
		{
			caseName: "положительное_число",

			m:   FakerCoreMoney{Name: name, Units: +1, Nanos: +1, Currency: currency.Make(currency.RUB)}.Fake(t),
			exp: true,
		},
		{
			caseName: "отрицательная_целая_и_положительная_дробная_части",

			m:   FakerCoreMoney{Name: name, Units: -1, Nanos: +1, Currency: currency.Make(currency.RUB)}.Fake(t),
			exp: false,
		},
		{
			caseName: "отрицательное_число",

			m:   FakerCoreMoney{Name: name, Units: -1, Nanos: -1, Currency: currency.Make(currency.RUB)}.Fake(t),
			exp: false,
		},
		{
			caseName: "положительная_целая_и_отрицательная_дробная_части",

			m:   FakerCoreMoney{Name: name, Units: +1, Nanos: -1, Currency: currency.Make(currency.RUB)}.Fake(t),
			exp: false,
		},
	} {
		t.Run(tc.caseName, func(t *testing.T) {
			t.Parallel()

			require.Equal(t, tc.exp, tc.m.IsPositive())
		})
	}
}

func TestCoreMoney_IsNegative(t *testing.T) {
	t.Parallel()

	name := gofakeit.Word()

	tests := []struct {
		caseName string

		m   CoreMoney
		exp bool
	}{
		{
			caseName: "нет_валюты",
			exp:      false,
		},
		{
			caseName: "ноль",

			m:   FakerCoreMoney{Name: name, Currency: currency.Make(currency.RUB)}.Fake(t),
			exp: false,
		},
		{
			caseName: "положительное_число",

			m:   FakerCoreMoney{Name: name, Units: +1, Nanos: +1, Currency: currency.Make(currency.RUB)}.Fake(t),
			exp: false,
		},
		{
			caseName: "отрицательная_целая_и_положительная_дробная_части",

			m:   FakerCoreMoney{Name: name, Units: -1, Nanos: +1, Currency: currency.Make(currency.RUB), NotValid: true}.Fake(t),
			exp: false,
		},
		{
			caseName: "отрицательное_число",

			m:   FakerCoreMoney{Name: name, Units: -1, Nanos: -1, Currency: currency.Make(currency.RUB)}.Fake(t),
			exp: true,
		},
		{
			caseName: "положительная_целая_и_отрицательная_дробная_части",

			m:   FakerCoreMoney{Name: name, Units: +1, Nanos: -1, Currency: currency.Make(currency.RUB)}.Fake(t),
			exp: false,
		},
	}
	for _, tc := range tests {
		t.Run(tc.caseName, func(t *testing.T) {
			t.Parallel()

			require.Equal(t, tc.exp, tc.m.IsNegative())
		})
	}
}
