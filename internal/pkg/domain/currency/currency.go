package currency

// Currency содержит данные валюты
type Currency struct {
	code       Code
	customSign Sign
}

// Make конструирует Currency с автоматическим определением знака
func Make(code Code) Currency {
	return Currency{
		code: code,
	}
}

// MakeWithSign конструирует Currency с заданным знаком валюты
func MakeWithSign(code Code, sign Sign) Currency {
	return Currency{
		code:       code,
		customSign: sign,
	}
}

// GetCode отдает Code
func (c Currency) GetCode() Code {
	return c.code
}

// Sign определяет знак
func (c Currency) Sign() Sign {
	if len(c.customSign) > 0 {
		return c.customSign
	}

	if sign, has := dictSign[c.code]; has {
		return sign
	}

	return Sign(c.code)
}
