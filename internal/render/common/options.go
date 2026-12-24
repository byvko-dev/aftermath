package common

type Options struct {
	VehicleIDs []string
	FooterText []string
	Printer    func(string) string
}
