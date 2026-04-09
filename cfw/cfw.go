package cfw

import (
	"os"
	"strings"
)

type CFW string

const (
	NextUI   CFW = "NEXTUI"
	MuOS     CFW = "MUOS"
	Knulli   CFW = "KNULLI"
	Spruce   CFW = "SPRUCE"
	ROCKNIX  CFW = "ROCKNIX"
	Trimui   CFW = "TRIMUI"
	Allium   CFW = "ALLIUM"
	Onion    CFW = "ONION"
	Batocera CFW = "BATOCERA"
	MinUI    CFW = "MINUI"
	Dev      CFW = "DEV"
)

// GetCFW returns the current CFW from the CFW environment variable.
// Falls back to Dev when running on a development machine.
func GetCFW() CFW {
	cfwEnv := strings.ToUpper(strings.TrimSpace(os.Getenv("CFW")))
	cfw := CFW(cfwEnv)

	switch cfw {
	case MuOS, NextUI, Knulli, Spruce, ROCKNIX, Trimui, Allium, Onion, Batocera, MinUI:
		return cfw
	default:
		return Dev
	}
}

func (c CFW) String() string {
	return string(c)
}