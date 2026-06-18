package core_money

import (
	"math"
	"testing"

	"github.com/brianvoe/gofakeit/v7"
	"github.com/stretchr/testify/require"
)

func TestCoreMoney_Units_Converting(t *testing.T) {
	t.Parallel()

	require.Equal(t, int64(1), units(1).I64())
	require.Equal(t, float64(1), units(1).F64())
}

func TestCoreMoney_Nanos_Converting(t *testing.T) {
	t.Parallel()

	require.Equal(t, int64(1), nanos(1).I64())
	require.Equal(t, float64(1), nanos(1).F64())
}

func Test_mul(t *testing.T) {
	t.Parallel()

	tests := []struct {
		name string

		leftUnits  units
		leftNanos  nanos
		rightUnits units
		rightNanos nanos

		expUnits units
		expNanos nanos
		expErr   error
	}{
		{
			name: "Корректный_расчет",

			leftUnits:  2,
			leftNanos:  500_000_000,
			rightUnits: 1,
			rightNanos: 200_000_000,

			expUnits: 3,
			expNanos: 0,
		},
		{
			name: "Средние_числа",

			leftUnits:  3000,
			rightUnits: 4,

			expUnits: 12_000,
			expNanos: 0,
		},
		{
			name: "Девять_из_девяти_с_юнитами",

			leftUnits:  1,
			leftNanos:  999_999_999,
			rightUnits: 2,
			rightNanos: 999_999_999,

			expUnits: 5,
			expNanos: 999_999_995,
		},
		{
			name: "Девять_из_девяти",

			leftNanos:  999_999_999,
			rightNanos: 999_999_999,

			expUnits: 0,
			expNanos: 999_999_998,
		},
		{
			name: "Восемь_из_девяти_с_юнитами",

			leftUnits:  1,
			leftNanos:  99_999_999,
			rightUnits: 1,
			rightNanos: 99_999_999,

			expUnits: 1,
			expNanos: 209_999_998,
		},
		{
			name: "Восемь_из_девяти_с_юнитами_восемь_из_девяти",

			leftUnits:  99_999_999,
			leftNanos:  99_999_999,
			rightUnits: 99_999_999,
			rightNanos: 99_999_999,

			expUnits: 9999_999_820_000_000,
			expNanos: 610000002,
		},
		{
			name: "Восемь_из_девяти",

			leftNanos:  99_999_999,
			rightNanos: 99_999_999,

			expUnits: 0,
			expNanos: 10_000_000,
		},
		{
			name: "Семь_из_девяти_с_юнитами",

			leftUnits:  1,
			leftNanos:  9_999_999,
			rightUnits: 1,
			rightNanos: 9_999_999,

			expUnits: 1,
			expNanos: 20_099_998,
		},
		{
			name: "Семь_из_девяти_с_юнитами_семь_из_девяти",

			leftUnits:  9_999_999,
			leftNanos:  9_999_999,
			rightUnits: 9_999_999,
			rightNanos: 9_999_999,

			expUnits: 99_999_980_200_000,
			expNanos: 960_100_002,
		},
		{
			name: "Семь_из_девяти",

			leftNanos:  9_999_999,
			rightNanos: 9_999_999,

			expUnits: 0,
			expNanos: 100_000,
		},
		{
			name: "Шесть_из_девяти_с_юнитами",

			leftUnits:  1,
			leftNanos:  999_999,
			rightUnits: 1,
			rightNanos: 999_999,

			expUnits: 1,
			expNanos: 2_000_998,
		},
		{
			name: "Шесть_из_девяти",

			leftNanos:  999_999,
			rightNanos: 999_999,

			expNanos: 1_000,
		},
		{
			name: "Пять_из_девяти_с_юнитами",

			leftUnits:  1,
			leftNanos:  99_999,
			rightUnits: 1,
			rightNanos: 99_999,

			expUnits: 1,
			expNanos: 200_008,
		},
		{
			name: "Пять_из_девяти",

			leftNanos:  99_999,
			rightNanos: 99_999,

			expUnits: 0,
			expNanos: 10,
		},
		{
			name: "Четыре_из_девяти_с_юнитами",

			leftUnits:  1,
			leftNanos:  9_999,
			rightUnits: 1,
			rightNanos: 9_999,

			expUnits: 1,
			expNanos: 19998,
		},
		{
			name: "Четыре_из_девяти",

			leftNanos:  9_999,
			rightNanos: 9_999,
		},
		{
			name: "Три_из_девяти_с_юнитами",

			leftUnits:  1,
			leftNanos:  999,
			rightUnits: 1,
			rightNanos: 999,

			expUnits: 1,
			expNanos: 1998,
		},
		{
			name: "Три_из_девяти",

			leftNanos:  999,
			rightNanos: 999,
		},
		{
			name: "Максимум_нанос",

			leftUnits:  1,
			leftNanos:  nanosMax,
			rightUnits: 2,
			rightNanos: nanosMax,

			expUnits: 5,
			expNanos: 999999995,
		},
		{
			name: "rt_с_минусовыми_значениями",

			leftUnits:  2,
			rightUnits: -1,
			rightNanos: -500_000_000,

			expUnits: -3,
		},
		{
			name: "переполнение_умножения_юнитов",

			leftUnits:  5000000000,
			rightUnits: 5000000000,

			expErr: ErrMulU64Overflow,
		},
		{
			name: "переполнение_положительного",

			leftUnits:  3040000000,
			rightUnits: 3040000000,

			expErr: ErrFromU64UnitsAndNanosOverflow,
		},
		{
			name: "переполнение_отрицательного",

			leftUnits:  -3040000000,
			rightUnits: 3040000000,

			expErr: ErrFromU64UnitsAndNanosNegativeOverflow,
		},
		{
			name: "переполнение_умножения_юнитов_на_наносы",

			leftUnits:  18446744246,
			rightNanos: 999999999,

			expErr: ErrMulU64Overflow,
		},
		{
			name: "переполнение_наносы_юниты",

			leftNanos:  999999999,
			rightUnits: 18446744093,

			expErr: ErrMulU64Overflow,
		},
		{
			name: "переполнение_суммы_наносов",

			leftUnits:  18446744073,
			leftNanos:  999999999,
			rightUnits: 19,
			rightNanos: 999999999,

			expErr: ErrSumU64Overflow,
		},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			t.Parallel()

			u, n, err := mul(tt.leftUnits, tt.leftNanos, tt.rightUnits, tt.rightNanos)
			if tt.expErr != nil {
				require.ErrorIs(t, err, tt.expErr)
				return
			}

			require.NoError(t, err)
			require.Equal(t, tt.expUnits, u)
			require.Equal(t, tt.expNanos, n)
		})
	}
}

func Test_div(t *testing.T) {
	t.Parallel()

	tests := []struct {
		name string

		lt  FakerCoreMoney
		rt  FakerCoreMoney
		exp FakerCoreMoney

		expErr error
	}{
		{
			name: "Корректный_расчет",
			lt: FakerCoreMoney{
				Units: 6,
			},
			rt: FakerCoreMoney{
				Units: 2,
			},
			exp: FakerCoreMoney{
				Units: 3,
			},
		},
		{
			name: "Дробный_результат",
			lt: FakerCoreMoney{
				Units: 5,
			},
			rt: FakerCoreMoney{
				Units: 2,
			},
			exp: FakerCoreMoney{
				Units: 2,
				Nanos: 500_000_000,
			},
		},
		{
			name: "Дробный_результат_с_наносами",
			lt: FakerCoreMoney{
				Units: 3,
				Nanos: 500_000_000,
			},
			rt: FakerCoreMoney{
				Units: 2,
			},
			exp: FakerCoreMoney{
				Units: 1,
				Nanos: 750_000_000,
			},
		},
		{
			name: "Только_дробные_части",
			lt: FakerCoreMoney{
				Nanos: 500_000_000,
			},
			rt: FakerCoreMoney{
				Nanos: 100_000_000,
			},
			exp: FakerCoreMoney{
				Units: 5,
			},
		},
		{
			name: "lt_отрицательный",
			lt: FakerCoreMoney{
				Units: -6,
			},
			rt: FakerCoreMoney{
				Units: 2,
			},
			exp: FakerCoreMoney{
				Units: -3,
			},
		},
		{
			name: "rt_отрицательный",
			lt: FakerCoreMoney{
				Units: 6,
			},
			rt: FakerCoreMoney{
				Units: -2,
			},
			exp: FakerCoreMoney{
				Units: -3,
			},
		},
		{
			name: "оба_отрицательные",
			lt: FakerCoreMoney{
				Units: -6,
			},
			rt: FakerCoreMoney{
				Units: -2,
			},
			exp: FakerCoreMoney{
				Units: 3,
			},
		},
		{
			name: "ноль_делить_на_число",
			lt:   FakerCoreMoney{},
			rt: FakerCoreMoney{
				Units: 5,
			},
			exp: FakerCoreMoney{},
		},
		{
			name: "деление_на_ноль",
			lt: FakerCoreMoney{
				Units: 5,
			},
			rt:     FakerCoreMoney{},
			expErr: errDivisionByZero,
		},
		{
			name: "округление_наносов",
			lt: FakerCoreMoney{
				Units: 10,
			},
			rt: FakerCoreMoney{
				Units: 3,
			},
			exp: FakerCoreMoney{
				Units: 3,
				Nanos: 333_333_333,
			},
		},
		{
			name: "переполнение_вычисления_lNanos",

			lt: FakerCoreMoney{
				Units: 18446744074,
			},
			rt: FakerCoreMoney{
				Units: 1,
			},
			expErr: ErrMulU64Overflow,
		},
		{
			name: "переполнение_сложения_наносов",

			lt: FakerCoreMoney{
				Units: 18446744073,
				Nanos: 999999999,
			},
			rt: FakerCoreMoney{
				Units: 1,
			},
			expErr: ErrSumU64Overflow,
		},
		{
			name: "переполнение_вычисления_rNanos",

			lt: FakerCoreMoney{
				Units: 1,
			},
			rt: FakerCoreMoney{
				Units: 18446744074,
			},
			expErr: ErrMulU64Overflow,
		},
		{
			name: "переполнение_сложения_rNanos",

			lt: FakerCoreMoney{
				Units: 1,
			},
			rt: FakerCoreMoney{
				Units: 18446744073,
				Nanos: 999999999,
			},
			expErr: ErrSumU64Overflow,
		},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			t.Parallel()

			u, n, err := div(tt.lt.Units, tt.lt.Nanos, tt.rt.Units, tt.rt.Nanos)
			if tt.expErr != nil {
				require.ErrorIs(t, err, tt.expErr)
				return
			}

			require.NoError(t, err)
			require.Equal(t, tt.exp.Units, u)
			require.Equal(t, tt.exp.Nanos, n)
		})
	}
}

func Test_mulU64(t *testing.T) {
	t.Parallel()

	for _, tc := range []struct {
		name string

		l, r   uint64
		exp    uint64
		expErr error
	}{
		{
			name: "ноль_слева",

			l: 0,
			r: uint64(gofakeit.Uint32()) + 1,
		},
		{
			name: "ноль_справа",

			l: uint64(gofakeit.Uint32()) + 1,
			r: 0,
		},
		{
			name: "успех",

			l:   5,
			r:   3,
			exp: 15,
		},
		{
			name: "переполнение",

			l:      math.MaxUint64,
			r:      math.MaxUint64,
			expErr: ErrMulU64Overflow,
		},
	} {
		t.Run(tc.name, func(t *testing.T) {
			t.Parallel()

			res, err := mulU64(tc.l, tc.r)
			if tc.expErr != nil {
				require.ErrorIs(t, err, tc.expErr)

				return
			}
			require.NoError(t, err)
			require.Equal(t, tc.exp, res)
		})
	}
}

func Test_sumU64(t *testing.T) {
	t.Parallel()

	randU64 := uint64(gofakeit.Uint32()) + 1

	for _, tc := range []struct {
		name string

		l, r   uint64
		exp    uint64
		expErr error
	}{
		{
			name: "ноль_слева",

			l:   0,
			r:   randU64,
			exp: randU64,
		},
		{
			name: "ноль_справа",

			l:   randU64,
			r:   0,
			exp: randU64,
		},
		{
			name: "успех",

			l:   5,
			r:   3,
			exp: 8,
		},
		{
			name: "переполнение",

			l:      math.MaxUint64,
			r:      math.MaxUint64,
			expErr: ErrSumU64Overflow,
		},
	} {
		t.Run(tc.name, func(t *testing.T) {
			t.Parallel()

			res, err := sumU64(tc.l, tc.r)
			if tc.expErr != nil {
				require.ErrorIs(t, err, tc.expErr)

				return
			}
			require.NoError(t, err)
			require.Equal(t, tc.exp, res)
		})
	}
}

func Test_fromU64UnitsAndNanos(t *testing.T) {
	t.Parallel()

	for _, tc := range []struct {
		name string

		u   uint64
		n   uint64
		neg bool

		expU   units
		expN   nanos
		expErr error
	}{
		{
			name: "больше_нуля",

			u:   5,
			n:   0,
			neg: false,

			expU: 5,
			expN: 0,
		},
		{
			name: "меньше_нуля",

			u:   5,
			n:   0,
			neg: true,

			expU: -5,
			expN: 0,
		},
		{
			name: "позитивное_переполнение",

			u:   math.MaxUint64,
			n:   math.MaxUint64,
			neg: false,

			expErr: ErrFromU64UnitsAndNanosOverflow,
		},
		{
			name: "негативное_переполнение",

			u:   math.MaxUint64,
			n:   math.MaxUint64,
			neg: true,

			expErr: ErrFromU64UnitsAndNanosNegativeOverflow,
		},
	} {
		t.Run(tc.name, func(t *testing.T) {
			t.Parallel()

			u, n, err := fromU64UnitsAndNanos(tc.u, tc.n, tc.neg)
			if tc.expErr != nil {
				require.ErrorIs(t, err, tc.expErr)

				return
			}
			require.NoError(t, err)
			require.Equal(t, tc.expU, u)
			require.Equal(t, tc.expN, n)
		})
	}
}
