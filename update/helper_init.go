package update

import (
	"os"
	"runtime"
)

// init handles two narrowly scoped internal entry points only:
//  1. Re-executed hidden helper: os.Args[1] == "__kite_updater_helper" runs the
//     pure-Go updater helper and exits before any application main() executes.
//  2. Launch confirmation handshake: when the helper starts a newly updated
//     binary it passes KITE_UPDATER_MARKER_FILE and KITE_UPDATER_LAUNCH_TOKEN;
//     writing the token file proves this process image started, and the app
//     continues running normally afterwards.
//
// Both branches are inert in normal application runs (env unset, argv not set).
func init() {
	if len(os.Args) >= 2 && os.Args[1] == "__kite_updater_helper" {
		os.Exit(runHelperCLI(os.Args[2:]))
	}
	if runtime.GOOS != "" {
		if mf := os.Getenv("KITE_UPDATER_MARKER_FILE"); mf != "" {
			token := os.Getenv("KITE_UPDATER_LAUNCH_TOKEN")
			if token != "" {
				_ = writeAtomicFile0600(mf, []byte(token+"\n"))
			}
		}
	}
}
