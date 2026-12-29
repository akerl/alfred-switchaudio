// alfred-switchaudio allows automating audio device swaps via Alfred
package main

import (
	"fmt"
	"os"

	"github.com/akerl/alfred-switchaudio/cmd"
)

func main() {
	if err := cmd.Execute(); err != nil {
		fmt.Fprintln(os.Stderr, err)
		os.Exit(1)
	}
}
