package core_money

import (
	"testing"

	"autopark/internal/pkg/domain/currency"

	"github.com/brianvoe/gofakeit/v7"
	"github.com/stretchr/testify/require"
)

func TestCoreMoney_Less(t *testing.T) {
	t.Parallel()

	randName1 := gofakeit.Word()
	randName2 := gofakeit.Word()

	currency1 := currency.Make(currency.RUB)
	currency2 := currency.Make(currency.KZT)

	for _, tc := range []struct {
		name string

		m      CoreMoney
		other  CoreMoney
		expect bool
	}{
		{
			name:   "невилидный_ресивер_и_аргумент",
			m:      CoreMoney{},
			other:  CoreMoney{},
			expect: false,
		},
		{
			name:   "невилидный_ресивер",
			m:      CoreMoney{},
			other:  FakerCoreMoney{Name: randName1, Currency: currency1}.Fake(t),
			expect: false,
		},
		{
			name:   "невилидный_аргумент",
			m:      FakerCoreMoney{Name: randName1, Currency: currency1}.Fake(t),
			other:  CoreMoney{},
			expect: false,
		},
		{
			name:   "разные_валюты",
			m:      FakerCoreMoney{Name: randName1, Currency: currency1}.Fake(t),
			other:  FakerCoreMoney{Name: randName2, Currency: currency2}.Fake(t),
			expect: false,
		},
		{
			name:   "меньше_отрицательное_и_отрицательное",
			m:      FakerCoreMoney{Name: randName1, Units: -2, Currency: currency1}.Fake(t),
			other:  FakerCoreMoney{Name: randName2, Units: -1, Currency: currency1}.Fake(t),
			expect: true,
		},
		{
			name:   "равны_отрицательное_и_отрицательное",
			m:      FakerCoreMoney{Name: randName1, Units: -1, Currency: currency1}.Fake(t),
			other:  FakerCoreMoney{Name: randName2, Units: -1, Currency: currency1}.Fake(t),
			expect: false,
		},
		{
			name:   "больше_отрицательное_и_отрицательное",
			m:      FakerCoreMoney{Name: randName1, Units: -1, Currency: currency1}.Fake(t),
			other:  FakerCoreMoney{Name: randName2, Units: -2, Currency: currency1}.Fake(t),
			expect: false,
		},
		{
			name:   "отрицательное_и_положительное",
			m:      FakerCoreMoney{Name: randName1, Units: -1, Currency: currency1}.Fake(t),
			other:  FakerCoreMoney{Name: randName2, Units: 1, Currency: currency1}.Fake(t),
			expect: true,
		},
		{
			name:   "меньше_положительное_и_положительное",
			m:      FakerCoreMoney{Name: randName1, Units: 1, Currency: currency1}.Fake(t),
			other:  FakerCoreMoney{Name: randName2, Units: 2, Currency: currency1}.Fake(t),
			expect: true,
		},
		{
			name:   "равны_положительное_и_положительное",
			m:      FakerCoreMoney{Name: randName1, Units: 1, Currency: currency1}.Fake(t),
			other:  FakerCoreMoney{Name: randName2, Units: 1, Currency: currency1}.Fake(t),
			expect: false,
		},
		{
			name:   "больше_положительное_и_положительное",
			m:      FakerCoreMoney{Name: randName1, Units: 2, Currency: currency1}.Fake(t),
			other:  FakerCoreMoney{Name: randName2, Units: 1, Currency: currency1}.Fake(t),
			expect: false,
		},
	} {
		t.Run(tc.name, func(t *testing.T) {
			t.Parallel()

			require.Equal(t, tc.expect, tc.m.Less(tc.other))
		})
	}
}

func TestCoreMoney_Equal(t *testing.T) {
	t.Parallel()

	randName1 := gofakeit.Word()
	randName2 := gofakeit.Word()

	currency1 := currency.Make(currency.RUB)
	currency2 := currency.Make(currency.BYN)

	for _, tc := range []struct {
		name string

		m      CoreMoney
		other  CoreMoney
		expect bool
	}{
		{
			name:   "невилидный_ресивер_и_аргумент",
			m:      CoreMoney{},
			other:  CoreMoney{},
			expect: false,
		},
		{
			name:   "невилидный_ресивер",
			m:      CoreMoney{},
			other:  FakerCoreMoney{Name: randName1, Currency: currency1}.Fake(t),
			expect: false,
		},
		{
			name:   "невилидный_аргумент",
			m:      FakerCoreMoney{Name: randName1, Currency: currency1}.Fake(t),
			other:  CoreMoney{},
			expect: false,
		},
		{
			name:   "разные_валюты",
			m:      FakerCoreMoney{Name: randName1, Currency: currency1}.Fake(t),
			other:  FakerCoreMoney{Name: randName2, Currency: currency2}.Fake(t),
			expect: false,
		},
		{
			name:   "меньше_отрицательное_и_отрицательное",
			m:      FakerCoreMoney{Name: randName1, Units: -2, Currency: currency1}.Fake(t),
			other:  FakerCoreMoney{Name: randName2, Units: -1, Currency: currency1}.Fake(t),
			expect: false,
		},
		{
			name:   "равны_отрицательное_и_отрицательное",
			m:      FakerCoreMoney{Name: randName1, Units: -1, Currency: currency1}.Fake(t),
			other:  FakerCoreMoney{Name: randName2, Units: -1, Currency: currency1}.Fake(t),
			expect: true,
		},
		{
			name:   "больше_отрицательное_и_отрицательное",
			m:      FakerCoreMoney{Name: randName1, Units: -1, Currency: currency1}.Fake(t),
			other:  FakerCoreMoney{Name: randName2, Units: -2, Currency: currency1}.Fake(t),
			expect: false,
		},
		{
			name:   "отрицательное_и_положительное",
			m:      FakerCoreMoney{Name: randName1, Units: -1, Currency: currency1}.Fake(t),
			other:  FakerCoreMoney{Name: randName2, Units: 1, Currency: currency1}.Fake(t),
			expect: false,
		},
		{
			name:   "меньше_положительное_и_положительное",
			m:      FakerCoreMoney{Name: randName1, Units: 1, Currency: currency1}.Fake(t),
			other:  FakerCoreMoney{Name: randName2, Units: 2, Currency: currency1}.Fake(t),
			expect: false,
		},
		{
			name:   "равны_положительное_и_положительное",
			m:      FakerCoreMoney{Name: randName1, Units: 1, Currency: currency1}.Fake(t),
			other:  FakerCoreMoney{Name: randName2, Units: 1, Currency: currency1}.Fake(t),
			expect: true,
		},
		{
			name:   "больше_положительное_и_положительное",
			m:      FakerCoreMoney{Name: randName1, Units: 2, Currency: currency1}.Fake(t),
			other:  FakerCoreMoney{Name: randName2, Units: 1, Currency: currency1}.Fake(t),
			expect: false,
		},
	} {
		t.Run(tc.name, func(t *testing.T) {
			t.Parallel()

			require.Equal(t, tc.expect, tc.m.Equal(tc.other))
		})
	}
}

func TestCoreMoney_Min(t *testing.T) {
	t.Parallel()

	name := gofakeit.Word()
	nameMin := gofakeit.Word()

	currency1 := currency.Make(currency.RUB)
	currency2 := currency.Make(currency.BYN)

	for _, tc := range []struct {
		caseName string

		f      CoreMoney
		others []CoreMoney
		exp    CoreMoney
	}{
		{
			caseName: "все_пустое",
			exp:      FakerCoreMoney{Name: nameMin, Currency: currency.Currency{}}.Fake(t),
		},
		{
			caseName: "пустая_база_с_непустым_списком",
			others:   []CoreMoney{FakerCoreMoney{Name: name, Units: 1, Currency: currency1}.Fake(t)},
			exp:      FakerCoreMoney{Name: nameMin, Currency: currency.Currency{}}.Fake(t),
		},
		{
			caseName: "пустой_список",

			f:   FakerCoreMoney{Name: name, Units: 1, Currency: currency1}.Fake(t),
			exp: FakerCoreMoney{Name: nameMin, Units: 1, Currency: currency1}.Fake(t),
		},

		{
			caseName: "первый_меньше_второго",

			f:      FakerCoreMoney{Name: name, Units: 1, Currency: currency1}.Fake(t),
			others: []CoreMoney{FakerCoreMoney{Name: name, Units: 2, Currency: currency1}.Fake(t)},
			exp:    FakerCoreMoney{Name: nameMin, Units: 1, Currency: currency1}.Fake(t),
		},
		{
			caseName: "второй_меньше_первого",

			f:      FakerCoreMoney{Name: name, Units: 2, Currency: currency1}.Fake(t),
			others: []CoreMoney{FakerCoreMoney{Name: name, Units: 1, Currency: currency1}.Fake(t)},
			exp:    FakerCoreMoney{Name: nameMin, Units: 1, Currency: currency1}.Fake(t),
		},
		{
			caseName: "скип_отличающихся_валют",

			f:      FakerCoreMoney{Name: name, Units: 2, Currency: currency1}.Fake(t),
			others: []CoreMoney{FakerCoreMoney{Name: name, Units: 1, Currency: currency2}.Fake(t)},
			exp:    FakerCoreMoney{Name: nameMin, Units: 2, Currency: currency1}.Fake(t),
		},
		{
			caseName: "мультикейс",

			f: FakerCoreMoney{Name: name, Units: 4, Currency: currency1}.Fake(t),
			others: []CoreMoney{
				FakerCoreMoney{Name: name, Units: 10, Currency: currency1}.Fake(t),
				FakerCoreMoney{Name: name, Units: 1, Currency: currency2}.Fake(t),
				FakerCoreMoney{Name: name, Units: 2, Currency: currency1}.Fake(t),
				FakerCoreMoney{Name: name, Units: 3, Currency: currency1}.Fake(t),
			},
			exp: FakerCoreMoney{Name: nameMin, Units: 2, Currency: currency1}.Fake(t),
		},
	} {
		t.Run(tc.caseName, func(t *testing.T) {
			t.Parallel()

			m := Min(nameMin, tc.f, tc.others...)
			require.Equal(t, tc.exp, m)
		})
	}
}

func TestCoreMoney_Max(t *testing.T) {
	t.Parallel()

	name := gofakeit.Word()
	nameMax := gofakeit.Word()

	currency1 := currency.Make(currency.RUB)
	currency2 := currency.Make(currency.BYN)

	for _, tc := range []struct {
		caseName string

		f      CoreMoney
		others []CoreMoney
		exp    CoreMoney
	}{
		{
			caseName: "все_пустое",
			exp:      FakerCoreMoney{Name: nameMax, Currency: currency.Currency{}}.Fake(t),
		},
		{
			caseName: "пустая_база_с_непустым_списком",
			others:   []CoreMoney{FakerCoreMoney{Name: name, Units: 1, Currency: currency1}.Fake(t)},
			exp:      FakerCoreMoney{Name: nameMax, Currency: currency.Currency{}}.Fake(t),
		},
		{
			caseName: "пустой_список",

			f:   FakerCoreMoney{Name: name, Units: 1, Currency: currency1}.Fake(t),
			exp: FakerCoreMoney{Name: nameMax, Units: 1, Currency: currency1}.Fake(t),
		},

		{
			caseName: "первый_больше_второго",

			f:      FakerCoreMoney{Name: name, Units: 2, Currency: currency1}.Fake(t),
			others: []CoreMoney{FakerCoreMoney{Name: name, Units: 1, Currency: currency1}.Fake(t)},
			exp:    FakerCoreMoney{Name: nameMax, Units: 2, Currency: currency1}.Fake(t),
		},
		{
			caseName: "второй_больше_первого",

			f:      FakerCoreMoney{Name: name, Units: 1, Currency: currency1}.Fake(t),
			others: []CoreMoney{FakerCoreMoney{Name: name, Units: 2, Currency: currency1}.Fake(t)},
			exp:    FakerCoreMoney{Name: nameMax, Units: 2, Currency: currency1}.Fake(t),
		},
		{
			caseName: "скип_отличающихся_валют",

			f:      FakerCoreMoney{Name: name, Units: 1, Currency: currency1}.Fake(t),
			others: []CoreMoney{FakerCoreMoney{Name: name, Units: 2, Currency: currency2}.Fake(t)},
			exp:    FakerCoreMoney{Name: nameMax, Units: 1, Currency: currency1}.Fake(t),
		},
		{
			caseName: "мультикейс",

			f: FakerCoreMoney{Name: name, Units: 2, Currency: currency1}.Fake(t),
			others: []CoreMoney{
				FakerCoreMoney{Name: name, Units: 1, Currency: currency1}.Fake(t),
				FakerCoreMoney{Name: name, Units: 10, Currency: currency2}.Fake(t),
				FakerCoreMoney{Name: name, Units: 4, Currency: currency1}.Fake(t),
				FakerCoreMoney{Name: name, Units: 3, Currency: currency1}.Fake(t),
			},
			exp: FakerCoreMoney{Name: nameMax, Units: 4, Currency: currency1}.Fake(t),
		},
	} {
		t.Run(tc.caseName, func(t *testing.T) {
			t.Parallel()

			m := Max(nameMax, tc.f, tc.others...)
			require.Equal(t, tc.exp, m)
		})
	}
}
