package common

import "golang.org/x/text/language"

type Options struct {
	Locale     language.Tag
	VehicleIDs []string
	FooterText []string
}
