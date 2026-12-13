package ui

import "runtime"

// OSLogo returns a compact OS emblem (lines and visible width) for the current platform.
func OSLogo() ([]string, int) {
	switch runtime.GOOS {
	case "windows":
		return []string{
			Accent("██████  ██████"),
			Accent("██████  ██████"),
			Accent("██████  ██████"),
			"",
			Accent("██████  ██████"),
			Accent("██████  ██████"),
			Accent("██████  ██████"),
		}, 14
	case "darwin":
		return []string{
			Green("       .:'     "),
			Green("    __ :'__    "),
			Yellow(" .'`__`-'__``. "),
			Yellow(":__________.-' "),
			Red(":_________:    "),
			Magenta(" :_________`-; "),
			Blue("  `.__.-.__.'  "),
		}, 15
	default: // linux and others
		return []string{
			BoldWhite("     .--.     "),
			BoldWhite("    |o_o |    "),
			Yellow("    |:_/ |    "),
			BoldWhite("   //   \\ \\   "),
			BoldWhite("  (|     | )  "),
			Yellow(" /'\\_   _/`\\  "),
			Yellow(" \\___)=(___/  "),
		}, 14
	}
}
