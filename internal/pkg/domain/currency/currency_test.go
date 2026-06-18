package currency

import (
	"testing"

	"github.com/brianvoe/gofakeit/v7"
	"github.com/stretchr/testify/require"
)

func TestCurrency(t *testing.T) {
	t.Parallel()

	for _, tc := range []struct {
		name string

		code    Code
		expSign string
	}{
		{
			name: "RUB",

			code:    RUB,
			expSign: "₽",
		},
		{
			name: "BYN",

			code:    BYN,
			expSign: "BYN",
		},
		{
			name: "KZT",

			code:    KZT,
			expSign: "₸",
		},
		{
			name: "AMD",

			code:    AMD,
			expSign: "֏",
		},
		{
			name: "KGS",

			code:    KGS,
			expSign: "с",
		},
		{
			name: "UZS",

			code:    UZS,
			expSign: "UZS",
		},
		{
			name: "GEL",

			code:    GEL,
			expSign: "₾",
		},
		{
			name: "AZN",

			code:    AZN,
			expSign: "₼",
		},
		{
			name: "AED",

			code:    AED,
			expSign: "AED",
		},
		{
			name: "ILS",

			code:    ILS,
			expSign: "₪",
		},
		{
			name: "RSD",

			code:    RSD,
			expSign: "RSD",
		},
		{
			name: "TRY",

			code:    TRY,
			expSign: "₺",
		},
		{
			name: "CHF",

			code:    CHF,
			expSign: "Fr",
		},
		{
			name: "SEK",

			code:    SEK,
			expSign: "kr",
		},
		{
			name: "CZK",

			code:    CZK,
			expSign: "Kč",
		},
		{
			name: "GBP",

			code:    GBP,
			expSign: "£",
		},
		{
			name: "SGD",

			code:    SGD,
			expSign: "S$",
		},
		{
			name: "PLN",

			code:    PLN,
			expSign: "zł",
		},
		{
			name: "JPY",

			code:    JPY,
			expSign: "¥",
		},
		{
			name: "CAD",

			code:    CAD,
			expSign: "C$",
		},
		{
			name: "NOK",

			code:    NOK,
			expSign: "kr",
		},
		{
			name: "MDL",

			code:    MDL,
			expSign: "L",
		},
		{
			name: "USD",

			code:    USD,
			expSign: "$",
		},
		{
			name: "CNY",

			code:    CNY,
			expSign: "¥",
		},
		{
			name: "MNT",

			code:    MNT,
			expSign: "₮",
		},
		{
			name: "using_code_as_sign",

			code:    "custom",
			expSign: "custom",
		},
	} {
		t.Run(tc.name, func(t *testing.T) {
			t.Parallel()

			cur := Make(tc.code)
			require.Equal(t, tc.code, cur.GetCode())
			require.Equal(t, tc.expSign, cur.Sign().String())
		})
	}
}

func TestCurrency_customSign(t *testing.T) {
	t.Parallel()

	randCode := RandCode(t)
	randSign := Sign(gofakeit.Word())
	cur := MakeWithSign(randCode, randSign)

	require.Equal(t, randCode, cur.GetCode())
	require.Equal(t, randSign.String(), cur.Sign().String())
}

func TestCurrency_Rand(t *testing.T) {
	t.Parallel()

	cur := Rand(t)
	require.False(t, cur.GetCode().IsEmpty())
	require.True(t, cur.GetCode().NotIsEmpty())
}
