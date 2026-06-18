package core_money

import (
	"errors"
	"fmt"
	"math"

	"autopark/internal/pkg/domain/currency"
)

const (
	nanosMin            nanos = -999_999_999
	nanosMax            nanos = +999_999_999
	nanosMod            nanos = 1_000_000_000
	nanosRoundToInteger nanos = 500_000_000
	f64Round                  = 0.5

	roundFractTerm float64 = 0.0000000005
)

const (
	minus = '-'
)

// units - целая часть денежной суммы
type units int64

func makeUnitsFromF64(v float64) units {
	if v < 0 {
		return units(v - roundFractTerm)
	}

	return units(v + roundFractTerm)
}

// I64 преобразует в int64
func (u units) I64() int64 {
	return int64(u)
}

// ModU64 отдает значение по модулю как uint64
func (u units) ModU64() uint64 {
	if u < 0 {
		return uint64(u * -1)
	}

	return uint64(u)
}

// F64 преобразует во float64
func (u units) F64() float64 {
	return float64(u)
}

// nanos - дробная часть денежной суммы, умноженная на nanosMod
type nanos int32

func makeNanosFromF64(v float64) nanos {
	vp := v
	if v < 0 {
		vp = -vp
	}

	vp += roundFractTerm

	n := nanos((vp - float64(uint64(vp))) * nanosMod.F64())
	if v < 0 {
		return -n
	}

	return n
}

// IsValid возвращает признак валидной дробной части
func (n nanos) IsValid() bool {
	return nanosMin <= n && n <= nanosMax
}

// NotIsValid возвращает признак невалидности дробной части
func (n nanos) NotIsValid() bool {
	return n < nanosMin || nanosMax < n
}

// Format форматирует дробную часть денежной суммы
func (n nanos) Format() string {
	const (
		nanosRound   nanos = 5000000
		nanosVisible nanos = 10000000
	)

	valPositive := n
	if valPositive < 0 {
		valPositive = -valPositive
	}

	visible := (valPositive + nanosRound) / nanosVisible

	if visible == 0 {
		return ""
	}

	return fmt.Sprintf("%d%d", visible/10, visible%10)
}

// F64 преобразует во float64
func (n nanos) F64() float64 {
	return float64(n)
}

// I32 преобразует в int32
func (n nanos) I32() int32 {
	return int32(n)
}

// I64 преобразует в int64
func (n nanos) I64() int64 {
	return int64(n)
}

// ModU64 отдает значение по модулю как uint64
func (n nanos) ModU64() uint64 {
	if n < 0 {
		return uint64(n * -1)
	}

	return uint64(n)
}

// ToAfterDotPartOfF64 преобразует в часть после запятой float64
func (n nanos) ToAfterDotPartOfF64() float64 {
	return n.F64() / nanosMod.F64()
}

func validate(u units, n nanos, currency currency.Currency) error {
	switch {
	case currency.GetCode().IsEmpty():
		return errors.Join(ErrInvalidValue, ErrNoCurrency)

	case !signMatches(u, n):
		return errors.Join(ErrInvalidValue, fmt.Errorf("%w: units '%d', nanos '%d'", ErrSignMatches, u, n))

	case n.NotIsValid():
		return errors.Join(ErrInvalidValue, fmt.Errorf("%w: '%d' is not coreMoney [%d; %d]", ErrNanosOutOfRange, n, nanosMin, nanosMax))

	default:
		return nil
	}
}

func checkCurrencyCode(l, r currency.Code) error {
	switch {
	case l.IsEmpty():
		return ErrNoCurrency

	case r.IsEmpty():
		return ErrNoCurrency

	case !l.Eq(r):
		return fmt.Errorf("%w: '%s' and '%s'", ErrMismatchingCurrency, l, r)

	default:
		return nil
	}
}

func signMissMatches(u units, n nanos) bool {
	return n != 0 && u != 0 && (n < 0) != (u < 0)
}

func signMatches(u units, n nanos) bool {
	return n == 0 || u == 0 || (n < 0) == (u < 0)
}

func isNegative(u units, n nanos) bool {
	return u < 0 || (u == 0 && n < 0)
}

func less(l, r CoreMoney) bool {
	if l.units != r.units {
		return l.units < r.units
	}

	return l.nanos < r.nanos
}

func add(l, r CoreMoney) CoreMoney {
	unitsSum := l.units + r.units
	nanosSum := l.nanos + r.nanos

	switch {
	case (unitsSum >= 0 && nanosSum >= 0) || (unitsSum <= 0 && nanosSum <= 0):
		// same sign <units, nanos>
		unitsSum += units(nanosSum / nanosMod)
		nanosSum = nanosSum % nanosMod

	case unitsSum > 0:
		unitsSum--
		nanosSum += nanosMod

	default:
		unitsSum++
		nanosSum -= nanosMod
	}

	return CoreMoney{
		units:    unitsSum,
		nanos:    nanosSum,
		currency: l.GetCurrency(),
	}
}

func mul(lu units, ln nanos, ru units, rn nanos) (units, nanos, error) {
	var neg bool

	if isNegative(lu, ln) {
		neg = true
	}

	if isNegative(ru, rn) {
		neg = !neg
	}

	// Умножьте целочисленные части
	totalUnits, err := mulU64(lu.ModU64(), ru.ModU64())
	if err != nil {
		return 0, 0, err
	}

	// Перекрестные произведения (units * nanos) - требуют масштабирования на 1e9
	unitsNanosPart, err := mulU64(lu.ModU64(), rn.ModU64())
	if err != nil {
		return 0, 0, err
	}
	nanosUnitsPart, err := mulU64(ln.ModU64(), ru.ModU64())
	if err != nil {
		return 0, 0, err
	}

	// Дробная часть (nanos × nanos) - имеет масштаб 1e-18, нужно привести к масштабу 1e-9 с округлением
	// nanos - int32, произведение никогда не переполняет uint64
	nanosPart := ln.ModU64() * rn.ModU64()

	// Округляем до ближайшего целого
	var roundedNanosPart uint64

	if nanosPart > 0 {
		roundedNanosPart = (nanosPart + nanosRoundToInteger.ModU64()) / nanosMod.ModU64()
	}

	totalNanos, err := sumU64(unitsNanosPart, nanosUnitsPart, roundedNanosPart)
	if err != nil {
		return 0, 0, err
	}

	// Нормализуем totalUnits и totalNanos
	// Обрабатываем перенос из nanos в units
	carryUnits := totalNanos / nanosMod.ModU64()
	if carryUnits > math.MaxUint64-totalUnits {
		return 0, 0, ErrMulU64Overflow
	}
	totalUnits += carryUnits
	totalNanos = totalNanos % nanosMod.ModU64()

	return fromU64UnitsAndNanos(totalUnits, totalNanos, neg)
}

var errDivisionByZero = errors.New("core_money.div: division by zero")

func div(lu units, ln nanos, ru units, rn nanos) (units, nanos, error) {
	if ru == 0 && rn == 0 {
		return 0, 0, errDivisionByZero
	}

	var neg bool

	if isNegative(lu, ln) {
		neg = true
	}

	if isNegative(ru, rn) {
		neg = !neg
	}

	lNanos, err := mulU64(lu.ModU64(), nanosMod.ModU64())
	if err != nil {
		return 0, 0, err
	}
	lNanos, err = sumU64(lNanos, ln.ModU64())
	if err != nil {
		return 0, 0, err
	}

	rNanos, err := mulU64(ru.ModU64(), nanosMod.ModU64())
	if err != nil {
		return 0, 0, err
	}
	rNanos, err = sumU64(rNanos, rn.ModU64())
	if err != nil {
		return 0, 0, err
	}

	totalUnits := lNanos / rNanos
	remainder := lNanos % rNanos

	// Вычисляем дробную часть: remainder * 1e9 / rNanos с округлением,
	// используем float64 для избежания переполнения int64 (как в makeNanosFromF64)
	totalNanos := uint64(float64(remainder)/float64(rNanos)*float64(nanosMod) + f64Round)

	// Нормализуем перенос из nanos в units
	totalUnits += totalNanos / nanosMod.ModU64()
	totalNanos = totalNanos % nanosMod.ModU64()

	return fromU64UnitsAndNanos(totalUnits, totalNanos, neg)
}

// ErrMulU64Overflow - переполнение
var ErrMulU64Overflow = errors.New("core_money.mulI64: overflow")

func mulU64(l, r uint64) (uint64, error) {
	if l == 0 || r == 0 {
		return 0, nil
	}

	res := l * r

	// Если результат разделить на один из множителей, мы должны получить второй множитель
	if res/r != l {
		return 0, ErrMulU64Overflow
	}

	return res, nil
}

// ErrSumU64Overflow - переполнение
var ErrSumU64Overflow = errors.New("core_money.sumU64: overflow")

func sumU64(nums ...uint64) (uint64, error) {
	var sum uint64

	for _, num := range nums {
		nextSum := sum + num

		// Проверяем переполнение на текущем шаге
		if nextSum < sum {
			return 0, ErrSumU64Overflow
		}

		sum = nextSum
	}

	return sum, nil
}

var (
	// ErrFromU64UnitsAndNanosNegativeOverflow - переполнение отрицательного числа
	ErrFromU64UnitsAndNanosNegativeOverflow = errors.New("core_money.fromU64UnitsAndNanos: negative overflow")

	// ErrFromU64UnitsAndNanosOverflow - переполнение положительного числа
	ErrFromU64UnitsAndNanosOverflow = errors.New("core_money.fromU64UnitsAndNanos: negative overflow")
)

func fromU64UnitsAndNanos(u, n uint64, neg bool) (units, nanos, error) {
	if neg {
		if uint64(-math.MinInt64) < u || uint64(-math.MinInt32) < n {
			return 0, 0, ErrFromU64UnitsAndNanosNegativeOverflow
		}

		return units(-int64(u)), nanos(-int32(n)), nil // nolint завали
	}

	if uint64(math.MaxInt64) < u || uint64(math.MaxInt32) < n {
		return 0, 0, ErrFromU64UnitsAndNanosOverflow
	}

	return units(u), nanos(n), nil
}
