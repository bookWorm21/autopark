package core_money

import (
	"testing"

	"autopark/internal/pkg/domain/currency"

	"github.com/stretchr/testify/require"
)

func TestCreateRate(t *testing.T) {
	t.Parallel()

	for _, tc := range []struct {
		name string

		unitsSrc int64
		nanosSrc int32
		from     currency.Currency
		to       currency.Currency

		expErr error
	}{
		{
			name: "нули",

			unitsSrc: 0,
			nanosSrc: 0,

			from: currency.Make(currency.RUB),
			to:   currency.Make(currency.USD),

			expErr: ErrRateValidateZero,
		},
		{
			name: "невалидная_дробная_часть",

			unitsSrc: 100,
			nanosSrc: 1000_000_000,

			from: currency.Make(currency.RUB),
			to:   currency.Make(currency.USD),

			expErr: ErrNanosOutOfRange,
		},
		{
			name: "нет_валюты_фром",

			unitsSrc: 100,
			nanosSrc: 1000_000_000,

			from: currency.Currency{},
			to:   currency.Make(currency.USD),

			expErr: ErrRateValidateFrom,
		},
		{
			name: "нет_валюты_ту",

			unitsSrc: 100,
			nanosSrc: 1000_000_000,

			from: currency.Make(currency.RUB),
			to:   currency.Currency{},

			expErr: ErrRateValidateTo,
		},
		{
			name: "разные_знаки_у_целой_и_дробной_частей",

			unitsSrc: 1,
			nanosSrc: -1,

			from: currency.Make(currency.RUB),
			to:   currency.Make(currency.USD),

			expErr: ErrSignMatches,
		},
		{
			name: "одинаковая_валюта_с_различием_в_целой_части",

			unitsSrc: 2,
			nanosSrc: 0,

			from: currency.Make(currency.RUB),
			to:   currency.Make(currency.RUB),

			expErr: ErrRateEqualCurrencies,
		},
		{
			name: "одинаковая_валюта_с_различием_в_дробной_части",

			unitsSrc: 1,
			nanosSrc: 10,

			from: currency.Make(currency.RUB),
			to:   currency.Make(currency.RUB),

			expErr: ErrRateEqualCurrencies,
		},
		{
			name: "одинаковая_валюта_с_курсом_1",

			unitsSrc: 1,
			nanosSrc: 0,

			from: currency.Make(currency.RUB),
			to:   currency.Make(currency.RUB),

			expErr: nil,
		},
		{
			name: "успех",

			unitsSrc: 1,
			nanosSrc: 1,

			from: currency.Make(currency.RUB),
			to:   currency.Make(currency.USD),
		},
	} {
		t.Run(tc.name, func(t *testing.T) {
			t.Parallel()

			rate, err := CreateRate(tc.unitsSrc, tc.nanosSrc, tc.from, tc.to)
			if tc.expErr != nil {
				require.ErrorIs(t, err, tc.expErr)
				require.False(t, rate.IsValid())
				require.True(t, rate.NotIsValid())

				return
			}
			require.NoError(t, err)
		})
	}
}

func TestCreateCurrencyRate_Success(t *testing.T) {
	t.Parallel()

	rate, err := CreateRate(100, 500_000_000, currency.Make(currency.RUB), currency.Make(currency.USD))
	require.NoError(t, err)
	require.Equal(t, units(100), rate.units)
	require.Equal(t, nanos(500_000_000), rate.nanos)
	require.Equal(t, currency.Make(currency.RUB), rate.fromCurrency)
	require.Equal(t, currency.Make(currency.USD), rate.toCurrency)
}
