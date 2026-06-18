package core_money

import (
	"errors"
	"fmt"
	"math"

	"autopark/internal/pkg/domain/currency"

	money_pb "google.golang.org/genproto/googleapis/type/money"
)

var (
	// ErrInvalidValue is returned if the specified money amount is not valid.
	ErrInvalidValue = errors.New("core money: one of the specified money values is invalid")

	// ErrMismatchingCurrency is returned if two values don't have the same currency code.
	ErrMismatchingCurrency = errors.New("core money: mismatching currency codes")

	// ErrNoCurrency is returned if the currency is not set
	ErrNoCurrency = errors.New("core money: currency is not set")

	// ErrSignMatches is returned if units and nanos has different signs
	ErrSignMatches = errors.New("core money: units and nanos have different signs")

	// ErrNanosOutOfRange is returned if nanos is out of range
	ErrNanosOutOfRange = errors.New("core money: nanos is out of range")
)

// CoreMoney содержит информацию о денежной сумме
type CoreMoney struct {
	units units
	nanos nanos

	currency currency.Currency
	name     string

	valid bool
}

// IsValid возвращает признак, что денежная сумма валидна
func (cm CoreMoney) IsValid() bool {
	return cm.valid
}

func isValid(name string, u units, n nanos, code currency.Code) bool {
	return len(name) > 0 && code.NotIsEmpty() && n.IsValid() && signMatches(u, n)
}

// NotIsValid возвращает признак, что денежная сумма невалидна
func (cm CoreMoney) NotIsValid() bool {
	return !cm.valid
}

// Validate возвращает отчет о невалидности
func (cm CoreMoney) Validate() error {
	return validate(cm.units, cm.nanos, cm.currency)
}

// IsZero возвращает признак, что объект нулевой
func (cm CoreMoney) IsZero() bool {
	return cm.units == 0 && cm.nanos == 0
}

// DropToZero обнуляет
func (cm CoreMoney) DropToZero() CoreMoney {
	cm.units = 0
	cm.nanos = 0

	return cm
}

// RoundToInt округляет до целых 100,50 -> 101,00
func (cm CoreMoney) RoundToInt() CoreMoney {
	if !cm.valid {
		return cm
	}

	if cm.nanos >= nanosRoundToInteger {
		return CoreMoney{
			name:     cm.name,
			units:    cm.units + 1,
			currency: cm.currency,
			valid:    true,
		}
	}

	return CoreMoney{
		name:     cm.name,
		units:    cm.units,
		currency: cm.currency,
		valid:    true,
	}
}

// GetCurrency отдает код валюты
func (cm CoreMoney) GetCurrency() currency.Currency {
	return cm.currency
}

// F64 преобразует во float64
// Использовать только для аналитики
func (cm CoreMoney) F64() float64 {
	if cm.IsZero() || cm.nanos.NotIsValid() || signMissMatches(cm.units, cm.nanos) {
		return 0.0
	}

	return cm.units.F64() + cm.nanos.ToAfterDotPartOfF64()
}

// I64Exp100 преобразует в int64 с умножением на 100
// Цена в рублях, например, будет преобразована в цену в копейках
func (cm CoreMoney) I64Exp100() int64 {
	return int64(math.Round(cm.F64() * i64exp))
}

// IsPositive отдает признак, что значение положительное
func (cm CoreMoney) IsPositive() bool {
	return cm.valid && signMatches(cm.units, cm.nanos) && (cm.units > 0 || (cm.units == 0 && cm.nanos > 0))
}

// IsNegative возвращает признак, что денежная сумма отрицательна
func (cm CoreMoney) IsNegative() bool {
	return cm.valid && isNegative(cm.units, cm.nanos)
}

// Negative меняет знак денежной суммы
func (cm CoreMoney) Negative() CoreMoney {
	return CoreMoney{
		name:     cm.name,
		units:    -cm.units,
		nanos:    -cm.nanos,
		currency: cm.GetCurrency(),
		valid:    true,
	}
}

// ErrAdd - ошибка сложения денежных сумм
var ErrAdd = errors.New("money: can't execute Add operation")

// Add добавляет денежную сумму к заданным
func (cm CoreMoney) Add(name string, others ...CoreMoney) (CoreMoney, error) {
	res := cm
	for _, other := range others {
		if err := checkCurrencyCode(res.currency.GetCode(), other.currency.GetCode()); err != nil {
			return cm, errors.Join(ErrAdd, err)
		}

		res = add(res, other)
	}
	res.name = name
	res.valid = true

	return res, nil
}

// AddToPB добавляет денежную сумму к заданным в прото
func (cm CoreMoney) AddToPB(name string, others ...*money_pb.Money) (CoreMoney, error) {
	res := cm
	for _, other := range others {
		if other == nil {
			continue
		}

		o, err := TryFromProto("", other)
		if err != nil {
			return cm, errors.Join(ErrAdd, err)
		}

		if err = checkCurrencyCode(res.currency.GetCode(), o.currency.GetCode()); err != nil {
			return cm, errors.Join(ErrAdd, err)
		}

		res = add(res, o)
	}
	res.name = name
	res.valid = true

	return res, nil
}

// ErrDif - ошибка вычитания денежных сумм
var ErrDif = errors.New("money: can't execute Dif operation")

// Dif вычисляет разность между денежной суммой и заданной
func (cm CoreMoney) Dif(name string, others ...CoreMoney) (CoreMoney, error) {
	res := cm
	for _, o := range others {
		if err := checkCurrencyCode(cm.currency.GetCode(), o.currency.GetCode()); err != nil {
			return cm, errors.Join(ErrDif, err)
		}

		res = add(res, o.Negative())
	}
	res.name = name
	res.valid = true

	return res, nil
}

var (
	// ErrMulCheckCurrency - не совпадение валюты
	ErrMulCheckCurrency = errors.New("core_money.CoreMoney.Mul: check currency failed")

	// ErrMulExecute - ошибка выполнения умножения
	ErrMulExecute = errors.New("core_money.CoreMoney.Mul: execute multiplication failed")
)

// Mul умножает на заданные денежные суммы
func (cm CoreMoney) Mul(name string, others ...CoreMoney) (CoreMoney, error) {
	u, n := cm.units, cm.nanos
	for _, o := range others {
		if err := checkCurrencyCode(cm.currency.GetCode(), o.currency.GetCode()); err != nil {
			return cm, errors.Join(ErrMulCheckCurrency, err)
		}

		var err error
		u, n, err = mul(u, n, o.units, o.nanos)
		if err != nil {
			return cm, errors.Join(ErrMulExecute, err)
		}
	}

	return CoreMoney{
		name: name,

		units: u,
		nanos: n,

		currency: cm.currency,
		valid:    true,
	}, nil
}

var (
	// ErrMulByPBFromProto - ошибка конструктора
	ErrMulByPBFromProto = errors.New("core_money.CoreMoney.MulByPB: construct failed")

	// ErrMulByPBCheckCurrency - ошибка проверки валюты
	ErrMulByPBCheckCurrency = errors.New("core_money.CoreMoney.MulByPB: check currency failed")

	// ErrMulByPBExecute - ошибка выполнения умножения
	ErrMulByPBExecute = errors.New("core_money.CoreMoney.MulByPB: execute multiplication failed")
)

// MulByPB умножает на заданные денежные суммы в прото
func (cm CoreMoney) MulByPB(name string, others ...*money_pb.Money) (CoreMoney, error) {
	u, n := cm.units, cm.nanos
	for _, other := range others {
		o, err := TryFromProto("", other)
		if err != nil {
			return cm, errors.Join(ErrMulByPBFromProto, err)
		}

		if err = checkCurrencyCode(cm.currency.GetCode(), o.GetCurrency().GetCode()); err != nil {
			return cm, errors.Join(ErrMulByPBCheckCurrency, err)
		}

		u, n, err = mul(u, n, o.units, o.nanos)
		if err != nil {
			return cm, errors.Join(ErrMulByPBExecute, err)
		}
	}

	return CoreMoney{
		name:     name,
		units:    u,
		nanos:    n,
		currency: cm.currency,
		valid:    true,
	}, nil
}

// DifWithPB вычисляет разность между денежной суммой и заданными
func (cm CoreMoney) DifWithPB(name string, others ...*money_pb.Money) (CoreMoney, error) {
	res := cm

	for _, opb := range others {
		if opb == nil {
			continue
		}

		o, err := TryFromProto("", opb)
		if err != nil {
			return cm, errors.Join(ErrDif, err)
		}

		if err = checkCurrencyCode(cm.currency.GetCode(), o.currency.GetCode()); err != nil {
			return cm, errors.Join(ErrDif, err)
		}

		res = add(res, o.Negative())
	}
	res.name = name
	res.valid = true

	return res, nil
}

// MulByDec умножает денежную сумму на целые числа
func (cm CoreMoney) MulByDec(name string, factors ...int64) CoreMoney {
	u, n := cm.units, cm.nanos
	for _, factor := range factors {
		if factor == 0 {
			return cm.DropToZero()
		}

		var err error
		u, n, err = mul(u, n, units(factor), 0)
		if err != nil {
			return cm.DropToZero()
		}
	}

	return CoreMoney{
		name:     name,
		units:    u,
		nanos:    n,
		currency: cm.currency,
		valid:    true,
	}
}

var (
	// ErrAtRateInvalidMoney - невалидная денежная сумма
	ErrAtRateInvalidMoney = errors.New("core_money.CoreMoney.AtCode: invalid CoreMoney")

	// ErrAtRateInvalidRate - невалидная денежная сумма
	ErrAtRateInvalidRate = errors.New("core_money.CoreMoney.AtCode: invalid Rate")

	// ErrAtRateMul - ошибка умножения
	ErrAtRateMul = errors.New("core_money.CoreMoney.AtCode: multiplication error")

	// ErrAtRateDiv - ошибка деления
	ErrAtRateDiv = errors.New("core_money.CoreMoney.AtCode: division error")

	// ErrAtRateCurrencyMismatch - неподходящий курс валют
	ErrAtRateCurrencyMismatch = errors.New("core_money.CoreMoney.AtCode: currency mismatch")
)

// AtRate переводит денежную сумму по курсу
func (cm CoreMoney) AtRate(rate Rate) (CoreMoney, error) {
	if !cm.valid {
		return CoreMoney{}, ErrAtRateInvalidMoney
	}

	if !rate.valid {
		return CoreMoney{}, ErrAtRateInvalidRate
	}

	switch cm.currency {
	case rate.fromCurrency:
		u, n, err := mul(cm.units, cm.nanos, rate.units, rate.nanos)
		if err != nil {
			return CoreMoney{}, errors.Join(ErrAtRateMul, err)
		}

		return CoreMoney{
			name: cm.name,

			units: u,
			nanos: n,

			currency: rate.toCurrency,
			valid:    true,
		}, nil

	case rate.toCurrency:
		u, n, err := div(cm.units, cm.nanos, rate.units, rate.nanos)
		if err != nil {
			return CoreMoney{}, errors.Join(ErrAtRateDiv, err)
		}

		return CoreMoney{
			name: cm.name,

			units: u,
			nanos: n,

			currency: rate.fromCurrency,
			valid:    true,
		}, nil

	default:
		return CoreMoney{}, fmt.Errorf("%w: core money has currency code '%s', but rate has from '%s' and '%s' curency codes",
			ErrAtRateCurrencyMismatch, cm.currency.GetCode(), rate.fromCurrency.GetCode(), rate.toCurrency.GetCode(),
		)
	}
}

// Proto преобразует в прото объект
func (cm CoreMoney) Proto() *money_pb.Money {
	if cm.GetCurrency().GetCode().IsEmpty() {
		return nil
	}

	return &money_pb.Money{
		Units:        cm.units.I64(),
		Nanos:        cm.nanos.I32(),
		CurrencyCode: cm.currency.GetCode().String(),
	}
}

// Min вычисляет денежную сумму с минимальным значением, относительно валюты первой
func Min(name string, first CoreMoney, others ...CoreMoney) CoreMoney {
	res := first
	for _, m := range others {
		if res.currency.GetCode().NotEq(m.currency.GetCode()) || less(res, m) {
			continue
		}

		res = m
	}
	res.name = name
	res.valid = true

	return res
}

// Max вычисляет денежную сумму с максимальным значением, относительно валюты первой
func Max(name string, first CoreMoney, others ...CoreMoney) CoreMoney {
	res := first
	for _, m := range others {
		if res.currency.GetCode().NotEq(m.currency.GetCode()) || !less(res, m) {
			continue
		}

		res = m
	}
	res.name = name
	res.valid = true

	return res
}
