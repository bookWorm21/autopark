package core_money

import (
	"testing"

	"autopark/internal/pkg/domain/currency"
)

// FakerCoreMoney содержит данные для конструирования тестового CoreMoney
type FakerCoreMoney struct {
	Name string

	Units    units
	Nanos    nanos
	Currency currency.Currency

	NotValid bool
}

// Fake конструирует тестовый CoreMoney
func (f FakerCoreMoney) Fake(t *testing.T) CoreMoney {
	t.Helper()

	return CoreMoney{
		name: f.Name,

		units:    f.Units,
		nanos:    f.Nanos,
		currency: f.Currency,
		valid:    !f.NotValid,
	}
}

// FakerRate содержит данные для конструирования тестового Rate
type FakerRate struct {
	Name string

	Units units
	Nanos nanos

	FromCurrency currency.Currency
	ToCurrency   currency.Currency

	NotValid bool
}

// Fake конструирует фейковый Rate
func (f FakerRate) Fake(t *testing.T) Rate {
	t.Helper()

	return Rate{
		name: f.Name,

		units: f.Units,
		nanos: f.Nanos,

		fromCurrency: f.FromCurrency,
		toCurrency:   f.ToCurrency,

		valid: !f.NotValid,
	}
}
