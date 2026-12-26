package launcher

import (
	"github.com/nsgo-dev/nsgo/base"
	"github.com/nsgo-dev/nsgo/core"
	"github.com/nsgo-dev/nsgo/desktop"
	"github.com/nsgo-dev/nsgo/icons/lucide"
	"github.com/nsgo-dev/nsgo/ui"
)

// titleBarHeight is the height of the window's title bar, which the launcher draws itself.
const titleBarHeight = ui.HeaderHeight

// titleBarShell is the window's title bar: its empty parts move the window, and it keeps clear of the system's window controls.
func titleBarShell(cx *core.Scope, rev *core.Signal[uint64], l *Launcher) core.Node {
	return core.View{
		TestID:  "launcher-titlebar",
		Desktop: core.DesktopViewProps{WindowDrag: core.WindowDragOn},
		StyleFunc: func() core.Style {
			_ = rev.Get()
			controls := desktop.TitleBar(cx)
			return core.Style{
				Height:     core.Pt(max(titleBarHeight, controls.Top)),
				FlexShrink: core.Shrink(0),
				Padding:    core.Edges{Left: 14 + controls.Left, Right: titleBarEnd + controls.Right},
			}
		},
		Children: []core.Node{
			core.Dynamic(func(cx *core.Scope) core.Node {
				_ = rev.Get()
				applyPalette(cx.Env().Dark())
				return titleBarContent(cx, l)
			}),
		},
	}
}

// titleBarSide is the least width of either side of the search, which stays centered between them.
const titleBarSide core.Points = 276

// titleBarEnd is the space between the last button and the window's edge or its controls.
const titleBarEnd core.Points = 12

// popoverInset returns where a popover opened from the title bar's buttons sits, from the window's right and top edges.
func popoverInset(cx *core.Scope) (right, top core.Points) {
	controls := desktop.TitleBar(cx)
	return titleBarEnd + controls.Right, max(titleBarHeight, controls.Top) + 4
}

func titleBarContent(cx *core.Scope, l *Launcher) core.Node {
	side := core.Style{FlexGrow: 1, FlexShrink: core.Shrink(0), FlexBasis: core.Pt(titleBarSide), Direction: core.Row, AlignItems: core.AlignCenter}
	start, end := side, side
	start.Gap = 16
	end.Gap = 4
	end.JustifyContent = core.JustifyEnd

	isDark := cx.Env().Dark()
	themeIcon, themeLabel := lucide.Sun, l.tr("切换为浅色主题", "Switch to light theme")
	if !isDark {
		themeIcon, themeLabel = lucide.Moon, l.tr("切换为深色主题", "Switch to dark theme")
	}

	return core.View{
		TestID: "launcher-header",
		Style:  core.Style{Width: core.Pct(100), Height: core.Pct(100), Direction: core.Row, AlignItems: core.AlignCenter, Gap: 16},
		Children: []core.Node{
			core.View{Style: start, Children: []core.Node{titleBarBrand(l), modeSwitcher(l)}},
			titleBarSearch(cx, l),
			core.View{Style: end, Children: []core.Node{
				titleBarButton("header-theme-btn", themeLabel, themeIcon, func() { l.ToggleTheme(isDark) }),
				titleBarButton("header-notif-btn", l.tr("通知", "Notifications"), lucide.Bell, l.ToggleNotifications),
				titleBarAvatar(l),
			}},
		},
	}
}

func titleBarBrand(l *Launcher) core.Node {
	return core.View{
		TestID: "nav-brand",
		Style: core.Style{
			Direction:  core.Row,
			AlignItems: core.AlignCenter,
			Gap:        8,
			FlexShrink: core.Shrink(0),
			Cursor:     core.CursorPointer,
			Opacity:    core.Alpha(1),
			Transition: trFast,
			Active:     &core.Style{Opacity: core.Alpha(0.75)},
		},
		OnPress: func(core.PressEvent) { l.Navigate(ViewHome) },
		Children: []core.Node{
			nsgoBrandLogo(26),
			core.Text{Content: l.appDisplayName(), Style: core.Style{FontSize: 14, FontWeight: 600, Color: colText}},
		},
	}
}

// modeSwitcher switches the whole launcher between making apps and making games.
func modeSwitcher(l *Launcher) core.Node {
	mode, active := l.Mode(), colTabActive
	if !paletteDark {
		active = colSurface
	}
	modeBtn := func(testID, label string, icon func() *core.SVG, target WorkspaceMode) core.Node {
		bg, fg := colClear, colMuted
		if mode == target {
			bg, fg = active, colActiveText
		}
		return studioBtn(testID, label, icon, bg, fg, colClear, 26, 10, 12, 600, func() { l.SetMode(target) })
	}
	return core.View{
		TestID: "mode-switcher",
		Style: core.Style{
			Direction:    core.Row,
			Gap:          2,
			Padding:      core.All(2),
			Background:   colField,
			CornerRadius: 8,
			FlexShrink:   core.Shrink(0),
			Transition:   trTheme,
		},
		Children: []core.Node{
			modeBtn("mode-switch-app", l.tr("应用", "App"), lucide.AppWindow, ModeApp),
			modeBtn("mode-switch-game", l.tr("游戏", "Game"), lucide.Gamepad2, ModeGame),
		},
	}
}

func titleBarSearch(cx *core.Scope, l *Launcher) core.Node {
	shortcut := "Ctrl K"
	if cx.Env().OS() == core.OSMacOS {
		shortcut = "⌘ K"
	}
	return core.View{
		TestID: "header-cmd-trigger",
		Style: core.Style{
			Width:        core.Pt(400),
			MinWidth:     core.Pt(160),
			FlexShrink:   core.Shrink(1),
			Height:       core.Pt(32),
			Direction:    core.Row,
			AlignItems:   core.AlignCenter,
			Gap:          8,
			Padding:      core.Symmetric(0, 10),
			Background:   colField,
			BorderWidth:  1,
			BorderColor:  colBorder,
			CornerRadius: 8,
			Cursor:       core.CursorPointer,
			Transition:   trFast,
			Hover:        &core.Style{Background: colFieldHover, BorderColor: colFieldRim},
		},
		OnPress: func(core.PressEvent) { l.OpenCommandPalette() },
		Children: []core.Node{
			core.Icon{SVG: lucide.Search(), Style: core.Style{Width: core.Pt(14), Height: core.Pt(14), Color: colMuted}},
			core.Text{
				Content: l.tr("搜索或输入命令", "Search or run a command"),
				Style:   core.Style{FlexGrow: 1, MinWidth: core.Pt(0), FontSize: 13, Color: colMuted, TextOverflow: core.EllipsizeTail},
			},
			core.Text{Content: shortcut, Style: core.Style{FontFamily: monoFont, FontSize: 11, Color: colMuted}},
		},
	}
}

func titleBarButton(testID, label string, icon func() *core.SVG, onPress func()) core.Node {
	return ui.Button{
		TestID:   testID,
		Icon:     icon,
		Label:    label,
		Variant:  ui.ButtonGhost,
		Tint:     func() core.Color { return colSecondary },
		Side:     32,
		IconSize: 17,
		Style: core.Style{
			CornerRadius: 8,
			Cursor:       core.CursorPointer,
			Transform:    core.Transform{Scale: 1},
			Transition:   trFast,
			Hover:        &core.Style{Background: colNavHover},
			Active:       &core.Style{Transform: core.Transform{Scale: 0.94}},
		},
		OnPress: onPress,
	}
}

func titleBarAvatar(l *Launcher) core.Node {
	return base.Button{
		TestID: "header-user-btn",
		Label:  l.tr("账户", "Account"),
		Style: core.Style{
			Margin:     core.Edges{Left: 4},
			Cursor:     core.CursorPointer,
			Transform:  core.Transform{Scale: 1},
			Transition: trFast,
			Hover:      &core.Style{Transform: core.Transform{Scale: 1.06}},
			Active:     &core.Style{Transform: core.Transform{Scale: 0.94}},
		},
		OnPress:  func(core.PressEvent) { l.ToggleUserMenu() },
		Children: []core.Node{profileAvatar(l.Config().ProfileName, 28)},
	}
}

// profileAvatar shows the first letter of name in a circle, or a person when there is no name.
func profileAvatar(name string, size core.Points) core.Node {
	face := core.Node(core.Icon{SVG: lucide.User(), Style: core.Style{Width: core.Pt(size * 0.5), Height: core.Pt(size * 0.5), Color: colSecondary}})
	if initial := profileInitial(name); initial != "" {
		face = core.Text{Content: initial, Style: core.Style{FontSize: size * 0.42, FontWeight: 600, Color: colText}}
	}
	return core.View{
		Style: core.Style{
			Width:          core.Pt(size),
			Height:         core.Pt(size),
			CornerRadius:   size / 2,
			Background:     colAvatarBg,
			BorderWidth:    1,
			BorderColor:    colAvatarRim,
			AlignItems:     core.AlignCenter,
			JustifyContent: core.JustifyCenter,
			FlexShrink:     core.Shrink(0),
		},
		Children: []core.Node{face},
	}
}
