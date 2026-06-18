package core_money

import (
	"autopark/internal/pkg/domain/currency"

	money_pb "google.golang.org/genproto/googleapis/type/money"
)

const (
	i64exp = 100.
)

// FromF64 пытается создать CoreMoney из float64 без возврата ошибки
func FromF64(name string, v float64, cur currency.Currency) CoreMoney {
	u := makeUnitsFromF64(v)
	n := makeNanosFromF64(v)

	return CoreMoney{
		name:     name,
		units:    u,
		nanos:    n,
		currency: cur,
		valid:    isValid(name, u, n, cur.GetCode()),
	}
}

// FromU64Exp100 пытается создать CoreMoney из uint64 c экспонентой 100 без возврата ошибки: 1234 -> 12.34
func FromU64Exp100(name string, v uint64, cur currency.Currency) CoreMoney {
	return FromF64(name, float64(v)/i64exp, cur)
}

// FromI64Exp100 пытается создать CoreMoney из int64 c экспонентой 100 без возврата ошибки: 1234 -> 12.34
func FromI64Exp100(name string, v int64, cur currency.Currency) CoreMoney {
	return FromF64(name, float64(v)/i64exp, cur)
}

// TryFromProto создает CoreMoney из прото
func TryFromProto(name string, v *money_pb.Money) (CoreMoney, error) {
	if v == nil {
		return CoreMoney{name: name}, nil
	}

	u := units(v.GetUnits())
	n := nanos(v.GetNanos())
	cur := currency.Make(currency.Code(v.GetCurrencyCode()))

	if err := validate(u, n, cur); err != nil {
		return CoreMoney{name: name}, err
	}

	return CoreMoney{
		name:     name,
		units:    u,
		nanos:    n,
		currency: cur,
		valid:    true,
	}, nil
}

// TryFromF64ToProto создает прото объект без явного возврата ошибки
func TryFromF64ToProto(v float64, currencyCode currency.Code) *money_pb.Money {
	u := makeUnitsFromF64(v)
	n := makeNanosFromF64(v)

	return &money_pb.Money{
		Units:        u.I64(),
		Nanos:        n.I32(),
		CurrencyCode: currencyCode.String(),
	}
}
