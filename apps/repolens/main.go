package main

import (
	"flag"
	"fmt"
	"io"
	"os"
	"runtime"

	"github.com/amuluze/kite/app"
)

// buildVersion is injected at packaging time via -ldflags "-X main.buildVersion=...".
var buildVersion = "1.0.0"

type options struct {
	printVersion bool
	repoPath     string
}

// parseMainArgs parses RepoLens CLI flags without touching global flag state or
// exiting the process, so it can be unit tested on any platform.
func parseMainArgs(args []string) (options, error) {
	var opts options
	fs := flag.NewFlagSet("repolens", flag.ContinueOnError)
	fs.SetOutput(io.Discard)
	fs.BoolVar(&opts.printVersion, "print-version", false, "print version and exit")
	fs.StringVar(&opts.repoPath, "repo", "", "open a Git repository path on launch")
	if err := fs.Parse(args); err != nil {
		return options{}, err
	}
	if fs.NArg() > 0 {
		return options{}, fmt.Errorf("unexpected positional arguments: %v", fs.Args())
	}
	return opts, nil
}

func main() {
	opts, err := parseMainArgs(os.Args[1:])
	if err != nil {
		fmt.Fprintln(os.Stderr, "RepoLens 参数错误:", err)
		os.Exit(2)
	}
	// Handle -print-version before app.NewApp so scripts and bundle checks never
	// initialize AppKit or pop a Dock icon / window.
	if opts.printVersion {
		fmt.Fprintln(os.Stdout, buildVersion)
		os.Exit(0)
	}
	if runtime.GOOS != "darwin" {
		fmt.Fprintln(os.Stderr, "RepoLens 需要 macOS（原生窗口与菜单栏目前仅在 macOS 提供）")
		return
	}

	a := app.NewApp()
	rt, err := newAppRuntime(a, runtimeOptions{
		Version:          buildVersion,
		InitialRepo:      opts.repoPath,
		EnableStatusItem: true,
	})
	if err != nil {
		fmt.Fprintln(os.Stderr, "RepoLens 初始化失败:", err)
		a.Quit()
		os.Exit(1)
	}
	if err := a.Run(); err != nil {
		fmt.Fprintln(os.Stderr, "RepoLens 运行错误:", err)
	}
	rt.closeAll()
}
