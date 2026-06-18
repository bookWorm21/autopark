package core_money

import (
	"errors"
	"fmt"

	"autopark/internal/pkg/domain/currency"
)

// Rate - курс валют
type Rate struct {
	name string

	units units
	nanos nanos

	fromCurrency currency.Currency
	toCurrency   currency.Currency

	valid bool
}

// CreateRate создает Rate из прото
func CreateRate(unitsSrc int64, nanosSrc int32, from, to currency.Currency) (Rate, error) {
	u := units(unitsSrc)
	n := nanos(nanosSrc)

	if err := validateRate(u, n, from.GetCode(), to.GetCode()); err != nil {
		return Rate{name: makeNameCurrencyRate(from, to)}, err
	}

	return Rate{
		name: makeNameCurrencyRate(from, to),

		units: u,
		nanos: n,

		fromCurrency: from,
		toCurrency:   to,

		valid: true,
	}, nil
}

func makeNameCurrencyRate(from, to currency.Currency) string {
	return fmt.Sprintf("Rate.%s.%s", from.GetCode(), to.GetCode())
}

var (
	// ErrRateEqualCurrencies - при одинаковых валютах фром и ту значение курса может быть только один к одному
	ErrRateEqualCurrencies = errors.New("core_money.Rate.Equal: currencies 'from' is equal 'to'")

	// ErrRateValidateZero - курс не может быть нулевым
	ErrRateValidateZero = errors.New("core_money.CreateRate: cannot be zero")

	// ErrRateValidateFrom - невалидное значение фром-валюты
	ErrRateValidateFrom = errors.New("core_money.Rate.Validate: invalid 'from' currency code")

	// ErrRateValidateTo - невалидное значение ту-валюты
	ErrRateValidateTo = errors.New("core_money.Rate.Validate: invalid 'to' currency code")
)

// validateRate проверяет корректность Rate
func validateRate(units units, nanos nanos, from, to currency.Code) error {
	switch {
	case from == to && (units != 1 || nanos != 0):
		return ErrRateEqualCurrencies

	case units == 0 && nanos == 0:
		return ErrRateValidateZero

	case from.IsEmpty():
		return ErrRateValidateFrom

	case to.IsEmpty():
		return ErrRateValidateTo

	case !signMatches(units, nanos):
		return errors.Join(ErrInvalidValue, fmt.Errorf("%w: units '%d', nanos '%d'", ErrSignMatches, units, nanos))

	case nanos.NotIsValid():
		return errors.Join(ErrInvalidValue, fmt.Errorf("%w: '%d' is not coreMoney [%d; %d]", ErrNanosOutOfRange, nanos, nanosMin, nanosMax))

	default:
		return nil
	}
}

// IsValid - валидность
func (cr Rate) IsValid() bool {
	return cr.valid
}

// NotIsValid - инвалидность
func (cr Rate) NotIsValid() bool {
	return !cr.valid
}
