package vehicle

import (
	"autopark/internal/pkg/domain/core_money"
	"autopark/internal/pkg/domain/country"
)

// ID -
type ID int64

// Model - модель автомобиля
type Model struct {
	vehicleID       ID
	price           core_money.CoreMoney
	manufactureYear int16
	mileage         int32
	countryOfOrigin country.Country
}

// Make -
func Make(
	vehicleID ID,
	price core_money.CoreMoney,
	manufactureYear int16,
	mileage int32,
	countryOfOrigin country.Country,
) Model {
	return Model{
		vehicleID:       vehicleID,
		price:           price,
		manufactureYear: manufactureYear,
		mileage:         mileage,
		countryOfOrigin: countryOfOrigin,
	}
}
