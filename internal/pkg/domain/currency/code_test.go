package currency

import (
	"testing"

	"github.com/stretchr/testify/require"
)

func TestCode_IsEmpty(t *testing.T) {
	t.Parallel()

	require.True(t, Code("").IsEmpty())
	require.False(t, Code("").NotIsEmpty())

	require.False(t, RandCode(t).IsEmpty())
	require.True(t, RandCode(t).NotIsEmpty())
}

func TestCode_String(t *testing.T) {
	t.Parallel()

	require.Equal(t, "", Code("").String())
	require.Equal(t, "USD", Code("USD").String())
}

func TestCode_Eq(t *testing.T) {
	t.Parallel()

	for _, tc := range []struct {
		caseName string

		l Code
		r Code

		exp bool
	}{
		{
			caseName: "пустые",
			exp:      true,
		},
		{
			caseName: "левая_пустая",

			r:   RandCode(t),
			exp: false,
		},
		{
			caseName: "правая_пустая",

			l:   RandCode(t),
			exp: false,
		},
		{
			caseName: "разные",

			l:   RUB,
			r:   BYN,
			exp: false,
		},
		{
			caseName: "одинаковые",

			l:   RUB,
			r:   RUB,
			exp: true,
		},
	} {
		t.Run(tc.caseName, func(t *testing.T) {
			t.Parallel()

			require.Equal(t, tc.exp, tc.l.Eq(tc.r))
			require.NotEqual(t, tc.exp, tc.l.NotEq(tc.r))
		})
	}
}
