package banner

import (
	"fmt"
	"os"
)

const art = `
  __               __  _                  ___
 / /  ___   ___ / /_ (_)___       _____/ (_)
/ _ \/ _ \ (_-</ __// // _ \ _   / ___// /
/_//_/\___//___/\__//_/ \___/(_) \___//_/

`

// Print writes the ASCII art banner to stderr so stdout stays clean for piping.
func Print() {
	fmt.Fprint(os.Stderr, art)
}
