package core_money

// Less отдает признак, что денежжная сумма меньше заданной
//
// Если нужен Less, то можно поменять местами аргументы
func (cm CoreMoney) Less(other CoreMoney) bool {
	if cm.NotIsValid() {
		return false
	}

	if other.NotIsValid() {
		return false
	}

	if cm.currency.GetCode().NotEq(other.currency.GetCode()) {
		return false
	}

	return less(cm, other)
}

// Equal возвращает признак равенства денежной суммы заданной
//
// Не надо использовать в связке 'Less && Equal'. Лучше поменять местами аргументы и обойтись одним Less
func (cm CoreMoney) Equal(other CoreMoney) bool {
	if cm.NotIsValid() {
		return false
	}

	if other.NotIsValid() {
		return false
	}

	if cm.currency.GetCode().NotEq(other.currency.GetCode()) {
		return false
	}

	return cm.units == other.units && cm.nanos == other.nanos
}
