package launcher

import (
	"github.com/nsgo-dev/nsgo"
	"github.com/nsgo-dev/nsgo/core"
)

// Default window dimensions in points matching the NSGo Launcher desktop specification.
const (
	DefaultWindowWidth  core.Points = 1440
	DefaultWindowHeight core.Points = 900
)

// Show opens the NSGo Launcher desktop window maximized (restoring to DefaultWindowWidth by DefaultWindowHeight) and blocks until the window closes.
func Show(l *Launcher) {
	ShowSize(l, DefaultWindowWidth, DefaultWindowHeight)
}

// ShowSize opens the NSGo Launcher desktop window maximized, restoring to width by height points.
func ShowSize(l *Launcher, width, height core.Points) {
	if width <= 0 {
		width = DefaultWindowWidth
	}
	if height <= 0 {
		height = DefaultWindowHeight
	}
	initAppearance := core.AppearanceDark
	if l != nil {
		initAppearance = themeAppearance(l.Theme())
		l.SetAsyncHooks(true)
		l.RefreshReleases()
		l.RefreshMarketplace()
		l.CheckGoToolchain()
		defer l.Close()
	}
	nsgo.Run(func(cx *core.Scope) core.Node {
		return LauncherView(cx, l)
	}, nsgo.WindowSize(width, height), nsgo.WindowMaximized(), nsgo.WindowTitleBar(core.TitleBarHidden, titleBarHeight),
		nsgo.WindowConstraints(core.WindowConstraints{MinWidth: 960, MinHeight: 620}), nsgo.Appearance(initAppearance))
}
