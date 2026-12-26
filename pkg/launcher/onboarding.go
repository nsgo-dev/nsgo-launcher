package launcher

// GoToolchain is what Hooks.DetectGo found out about the Go toolchain every project needs.
type GoToolchain struct {
	// Found reports whether a go command was located.
	Found bool
	// Version is the installed Go version without the leading "go", empty when unknown.
	Version string
	// MinVersion is the oldest Go version that new projects build with.
	MinVersion string
	// TooOld reports whether Version is older than MinVersion.
	TooOld bool
	// DownloadURL is the page a missing or outdated toolchain is installed from.
	DownloadURL string
	// Error is why the go command that was found could not run.
	Error string
}

// Ready reports whether projects can be created and run with the toolchain.
func (g GoToolchain) Ready() bool {
	return g.Found && !g.TooOld && g.Error == ""
}

// GoToolchain returns the last detected Go toolchain, whether one has been detected at all, and whether a detection is running.
func (l *Launcher) GoToolchain() (tc GoToolchain, known, checking bool) {
	l.mu.Lock()
	defer l.mu.Unlock()
	return l.goTool, l.goToolKnown, l.goToolChecking
}

// CheckGoToolchain detects the Go toolchain again with Hooks.DetectGo, so one installed while the launcher is open is picked up.
func (l *Launcher) CheckGoToolchain() {
	l.mu.Lock()
	detect := l.hooks.DetectGo
	if detect == nil || l.goToolChecking {
		l.mu.Unlock()
		return
	}
	l.goToolChecking = true
	subs := l.bumpLocked()
	l.mu.Unlock()
	l.notify(subs)

	l.runAsync(func() {
		tc := detect()
		l.mu.Lock()
		l.goTool, l.goToolKnown, l.goToolChecking = tc, true, false
		subs := l.bumpLocked()
		l.mu.Unlock()
		l.notify(subs)
	})
}
