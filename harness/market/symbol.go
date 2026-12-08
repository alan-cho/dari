package market

import "regexp"

var symbolPattern = regexp.MustCompile(`^[A-Z.]{1,10}$`)

func ValidSymbol(symbol string) bool {
	return symbolPattern.MatchString(symbol)
}
