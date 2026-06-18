package country

// Country -
type Country struct {
	originName string
}

// Make -
func Make(originName string) Country {
	return Country{
		originName: originName,
	}
}
