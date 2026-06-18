package currency

import (
	"strings"
)

// Code - факты о валюте
type Code string

const (
	// RUB - рубли
	RUB Code = "RUB"

	// BYN - белорусские рубли
	BYN Code = "BYN"

	// KZT - казахстанские тенге
	KZT Code = "KZT"

	// AMD – Армянский драм
	AMD Code = "AMD"

	// KGS – Киргизский сом
	KGS Code = "KGS"

	// UZS – Узбекский сум
	UZS Code = "UZS"

	// GEL – Грузинский лари
	GEL Code = "GEL"

	// AZN – Азербайджанский манат
	AZN Code = "AZN"

	// AED – Дирхам ОАЭ
	AED Code = "AED"

	// ILS – Израильский шекель
	ILS Code = "ILS"

	// RSD – Сербский динар
	RSD Code = "RSD"

	// TRY – Турецкая лира
	TRY Code = "TRY"

	// CHF – Швейцарский франк
	CHF Code = "CHF"

	// SEK – Шведская крона
	SEK Code = "SEK"

	// CZK – Чешская крона
	CZK Code = "CZK"

	// GBP – Фунт стерлингов
	GBP Code = "GBP"

	// SGD – Сингапурский доллар
	SGD Code = "SGD"

	// PLN – Польский злотый
	PLN Code = "PLN"

	// JPY – Йена
	JPY Code = "JPY"

	// CAD – Канадский доллар
	CAD Code = "CAD"

	// NOK – Норвежская крона
	NOK Code = "NOK"

	// MDL – Молдавский лей
	MDL Code = "MDL"

	// USD – Доллар США
	USD Code = "USD"

	// CNY – Китайский юань
	CNY Code = "CNY"

	// MNT – Монгольский тугрик
	MNT Code = "MNT"
)

// IsEmpty возвращает признак, что валюта пустая
func (cc Code) IsEmpty() bool {
	return len(cc) == 0
}

// NotIsEmpty возвращает признак, что валюта не пустая
func (cc Code) NotIsEmpty() bool {
	return !cc.IsEmpty()
}

// Eq возвращает признак, что код валюты эквивалентен заданному
func (cc Code) Eq(other Code) bool {
	return strings.EqualFold(cc.String(), other.String())
}

// NotEq возвращает признак, что код валюты не эквивалентен заданному
func (cc Code) NotEq(other Code) bool {
	return !strings.EqualFold(cc.String(), other.String())
}

// String реализует fmt.Stringer
func (cc Code) String() string {
	return string(cc)
}
