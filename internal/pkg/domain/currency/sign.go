package currency

// Sign содержит знак валюты
type Sign string

const (
	signKrone  = "kr"
	signRuble  = "₽"
	signByn    = "BYN"
	signTenge  = "₸"
	signDram   = "֏"
	signSom    = "с"
	signUzs    = "UZS"
	signLari   = "₾"
	signManat  = "₼"
	signDirham = "AED"
	signShekel = "₪"
	signDinar  = "RSD"
	signLira   = "₺"
	signFranc  = "Fr"
	signKoruna = "Kč"
	signPound  = "£"
	signSgd    = "S$"
	signZloty  = "zł"
	signYen    = "¥"
	signCad    = "C$"
	signLeu    = "L"
	signDollar = "$"
	signTugrik = "₮"
)

var dictSign = map[Code]Sign{
	RUB: signRuble,
	BYN: signByn,
	KZT: signTenge,
	AMD: signDram,
	KGS: signSom,
	UZS: signUzs,
	GEL: signLari,
	AZN: signManat,
	AED: signDirham,
	ILS: signShekel,
	RSD: signDinar,
	TRY: signLira,
	CHF: signFranc,
	SEK: signKrone,
	CZK: signKoruna,
	GBP: signPound,
	SGD: signSgd,
	PLN: signZloty,
	JPY: signYen,
	CAD: signCad,
	NOK: signKrone,
	MDL: signLeu,
	USD: signDollar,
	CNY: signYen,
	MNT: signTugrik,
}

// String реализует fmt.Stringer
func (s Sign) String() string {
	return string(s)
}
