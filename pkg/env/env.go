package env

// Env -
type Env string

const (
	// Dev -
	Dev Env = "dev"
	// Stg -
	Stg Env = "stg"
	// Prod -
	Prod Env = "prod"
)

// Eq -
func (e Env) Eq(other Env) bool {
	return e == other
}

// IsDev -
func (e Env) IsDev() bool {
	return e == Dev
}
