package launcher

import (
	"fmt"
	"strings"
	"time"

	"github.com/nsgo-dev/nsgo/core"
	"github.com/nsgo-dev/nsgo/desktop"
	"github.com/nsgo-dev/nsgo/icons/lucide"
	"github.com/nsgo-dev/nsgo/ui"
)

func pageRouteKey(l *Launcher) string {
	prefix := string(l.Mode()) + ":"
	switch l.View() {
	case ViewProject:
		return prefix + "project:" + l.SelectedProject().ID
	case ViewDemos:
		if demo, _, _, _, ok := l.OpenDemoDetail(); ok {
			return prefix + "demo:" + demo.ID
		}
		return prefix + "demos"
	case ViewLibrary:
		if game, ok := l.SelectedGame(); ok {
			return prefix + "game:" + game.ID
		}
		return prefix + "library"
	case ViewCommunity:
		if cs := l.Community(); cs.HasSelected {
			return prefix + "community:" + cs.SelectedSlug
		}
		return prefix + "community"
	case ViewComponents:
		if cs := l.Components(); cs.HasSelected {
			return prefix + "component:" + cs.SelectedID
		}
		return prefix + "components"
	case ViewPluginHost:
		if pv, ok := l.ActivePluginView(); ok {
			return prefix + "plugin-host:" + pv.ID
		}
		return prefix + "plugin-host"
	default:
		return prefix + string(l.View())
	}
}

// LauncherView renders the complete interactive NSGo Launcher UI. It subscribes to l's state revisions and installs desktop keyboard shortcuts (Ctrl+K / Cmd+K for the command palette, Ctrl+N / Cmd+N for New Project, and Escape to dismiss overlays).
func LauncherView(cx *core.Scope, l *Launcher) core.Node {
	cx.SetTheme(launcherTheme())
	rev := core.NewSignal(cx, l.Revision())
	routeKeySig := core.NewSignal(cx, pageRouteKey(l))
	showNavSig := core.NewSignal(cx, l.View() != ViewSettings)
	showLogSig := core.NewSignal(cx, l.ShowLog())
	popoverKeySig := core.NewSignal(cx, activePopoverKey(l))
	modalKeySig := core.NewSignal(cx, activeModalKey(l))
	toastSig := core.NewSignal(cx, l.Toast() != "")

	lastMode := l.Mode()
	lastExpandedPlugin := l.ExpandedPluginID()
	lastSourcesOpen := l.Marketplace().SourcesOpen
	lastEngExpInstalled := l.EngineListExpanded("installed")
	lastEngExpGame := l.EngineListExpanded("game")
	lastEngExpNSGo := l.EngineListExpanded("nsgo")
	_, _, _, lastDemoFull, _ := l.OpenDemoDetail()

	unsub := l.Subscribe(func() {
		cx.Post(func() {
			nextMode := l.Mode()
			nextShowNav := l.View() != ViewSettings
			nextShowLog := l.ShowLog()
			nextExpandedPlugin := l.ExpandedPluginID()
			nextSourcesOpen := l.Marketplace().SourcesOpen
			nextEngExpInstalled := l.EngineListExpanded("installed")
			nextEngExpGame := l.EngineListExpanded("game")
			nextEngExpNSGo := l.EngineListExpanded("nsgo")
			_, _, _, nextDemoFull, _ := l.OpenDemoDetail()

			if nextMode != lastMode ||
				nextShowNav != showNavSig.GetUntracked() ||
				nextShowLog != showLogSig.GetUntracked() ||
				nextExpandedPlugin != lastExpandedPlugin ||
				nextSourcesOpen != lastSourcesOpen ||
				nextEngExpInstalled != lastEngExpInstalled ||
				nextEngExpGame != lastEngExpGame ||
				nextEngExpNSGo != lastEngExpNSGo ||
				nextDemoFull != lastDemoFull {
				cx.AnimateLayout(layoutSpring)
			}
			lastMode = nextMode
			lastExpandedPlugin = nextExpandedPlugin
			lastSourcesOpen = nextSourcesOpen
			lastEngExpInstalled = nextEngExpInstalled
			lastEngExpGame = nextEngExpGame
			lastEngExpNSGo = nextEngExpNSGo
			lastDemoFull = nextDemoFull

			routeKeySig.Set(pageRouteKey(l))
			showNavSig.Set(nextShowNav)
			showLogSig.Set(nextShowLog)
			popoverKeySig.Set(activePopoverKey(l))
			modalKeySig.Set(activeModalKey(l))
			toastSig.Set(l.Toast() != "")
			rev.Set(l.Revision())
		})
	})
	cx.Cleanup(unsub)

	// Keyboard shortcuts matching the interactive launcher prototype.
	cx.OnKeyWith("mod+k", core.KeyOptions{When: core.KeyAlways}, func() {
		if l.ShowCommandPalette() {
			l.CloseCommandPalette()
		} else {
			l.OpenCommandPalette()
		}
	})
	cx.OnKeyWith("mod+n", core.KeyOptions{When: core.KeyAlways}, func() {
		l.OpenNewProject("")
	})
	cx.OnKeyWith("escape", core.KeyOptions{When: core.KeyAlways}, func() {
		l.CloseOverlays()
	})

	// Background ticker for Kiln animation playback when playing.
	stopCh := make(chan struct{})
	cx.Cleanup(func() { close(stopCh) })
	go func() {
		tk := time.NewTicker(120 * time.Millisecond)
		defer tk.Stop()
		for {
			select {
			case <-stopCh:
				return
			case <-tk.C:
				if l.View() == ViewKiln && l.Kiln().Playing {
					l.AdvanceKilnFrame()
				}
			}
		}
	}()

	syncTheme := func(scope *core.Scope) {
		desktop.SetTitle(scope, l.appDisplayName())
		scope.SetAppearance(themeAppearance(l.Theme()))
		applyPalette(scope.Env().Dark())
	}
	syncTheme(cx)

	return core.View{
		TestID: "launcher-root",
		StyleFunc: func() core.Style {
			_ = rev.Get()
			syncTheme(cx)
			return core.Style{
				Position:   core.Relative,
				Width:      core.Pct(100),
				Height:     core.Pct(100),
				Direction:  core.Column,
				Background: colSidebar,
				Overflow:   core.Hidden,
				Transition: trTheme,
			}
		},
		Children: []core.Node{
			titleBarShell(cx, rev, l),
			// Main horizontal split: left sidebar + the page in an inset panel
			core.View{
				Style: core.Style{
					FlexGrow:  1,
					FlexBasis: core.Pt(0),
					Direction: core.Row,
					MinHeight: core.Pt(0),
				},
				Children: []core.Node{
					core.Show{
						When: showNavSig.Get,
						Then: func(cx *core.Scope) core.Node {
							return core.Dynamic(func(cx *core.Scope) core.Node {
								_ = rev.Get()
								applyPalette(cx.Env().Dark())
								return sidebarView(l)
							})
						},
					},
					core.View{
						StyleFunc: func() core.Style {
							_ = rev.Get()
							syncTheme(cx)
							left := core.Points(0)
							if !showNavSig.Get() {
								left = 8
							}
							return core.Style{
								FlexGrow:     1,
								FlexBasis:    core.Pt(0),
								MinWidth:     core.Pt(0),
								Margin:       core.Edges{Left: left, Right: 8},
								Background:   colBg,
								BorderWidth:  1,
								BorderColor:  colBorder,
								CornerRadius: 12,
								Overflow:     core.Hidden,
								Transition:   trTheme,
							}
						},
						Children: []core.Node{ui.ScrollView{
							TestID: "launcher-main",
							EdgeColor: func() core.Color {
								_ = rev.Get()
								syncTheme(cx)
								return colBg
							},
							Style: core.Style{
								Width:  core.Pct(100),
								Height: core.Pct(100),
							},
							ContentStyle: core.Style{
								Padding: core.Edges{Top: 28, Right: 32, Bottom: 40, Left: 32},
							},
							Children: []core.Node{
								core.PresenceOf[string]{
									Key: routeKeySig.Get,
									Content: func(cx *core.Scope, route string) core.Node {
										enter := pageEnterSpec()
										m := core.NewMotion(cx, &enter)
										return core.View{
											Style: core.Style{
												Width:    core.Pct(100),
												Animated: m.Style(),
											},
											Children: []core.Node{
												func() core.Node {
													if strings.HasSuffix(route, ":"+string(ViewKiln)) {
														return kilnPageShell(cx, rev, l)
													}
													if strings.HasSuffix(route, ":"+string(ViewCommunity)) {
														return communityPageShell(cx, rev, l)
													}
													if strings.Contains(route, ":community:") {
														return communityDetailShell(cx, rev, l)
													}
													if strings.HasSuffix(route, ":"+string(ViewComponents)) {
														return componentsPageShell(cx, rev, l)
													}
													if strings.HasSuffix(route, ":"+string(ViewLibrary)) {
														return libraryPageShell(cx, rev, l)
													}
													return core.Dynamic(func(cx *core.Scope) core.Node {
														_ = rev.Get()
														applyPalette(cx.Env().Dark())
														return pageView(cx, l)
													})
												}(),
											},
										}
									},
								},
							},
						}},
					},
				},
			},
			// Bottom Status Bar + Expandable Build Log Drawer
			statusBarShell(rev, showLogSig, l),
			// Animated Popovers, Modals, and Toast
			core.PresenceOf[string]{
				Key:        popoverKeySig.Get,
				MaxLeaving: 1,
				Content: func(cx *core.Scope, key string) core.Node {
					return animatedPopoverView(cx, key, rev, l)
				},
			},
			core.PresenceOf[string]{
				Key:        modalKeySig.Get,
				MaxLeaving: 1,
				Content: func(cx *core.Scope, key string) core.Node {
					return animatedModalView(cx, key, rev, l)
				},
			},
			core.Presence{
				When: toastSig.Get,
				Then: func(cx *core.Scope) core.Node {
					return animatedToastView(cx, rev, l)
				},
			},
		},
	}
}

const (
	sidebarWidth  core.Points = 216
	navItemHeight core.Points = 32
)

func sidebarView(l *Launcher) core.Node {
	isAppMode := l.Mode() == ModeApp
	cur := l.View()
	openProj := l.SelectedProject().ID
	pinned := l.ModePinnedProjects()
	isNavActive := func(v View) bool {
		if cur == ViewProject {
			// Highlight sidebar nav only if the open project isn't pinned in the sidebar.
			for _, p := range pinned {
				if p.ID == openProj {
					return false
				}
			}
			return v == ViewHome
		}
		return cur == v
	}
	navButton := func(testID, label string, icon func() *core.SVG, v View) core.Node {
		return navItemBtn(testID, label, icon, isNavActive(v), navItemHeight, func() { l.Navigate(v) })
	}

	pinnedNodes := make([]core.Node, 0, len(pinned))
	for _, p := range pinned {
		proj := p
		active := cur == ViewProject && openProj == proj.ID
		bg := colClear
		fg := colSecondary
		if active {
			bg = colNavActive
			fg = colActiveText
		}
		hoverBg := colNavHover
		if active {
			hoverBg = colNavActive
		}
		pinnedNodes = append(pinnedNodes, core.View{
			TestID: "nav-pin-" + proj.ID,
			Style: core.Style{
				Direction:    core.Row,
				AlignItems:   core.AlignCenter,
				Gap:          10,
				Height:       core.Pt(navItemHeight),
				Padding:      core.Symmetric(0, 10),
				CornerRadius: 8,
				Background:   bg,
				Cursor:       core.CursorPointer,
				Opacity:      core.Alpha(1),
				Transform:    core.Transform{Scale: 1},
				Transition:   trFast,
				Hover:        &core.Style{Background: hoverBg},
				Active:       &core.Style{Transform: core.Transform{Scale: 0.985}, Opacity: core.Alpha(0.90)},
			},
			OnPress: func(core.PressEvent) { l.OpenProjectDetail(proj.ID) },
			Children: []core.Node{
				projectIconFor(proj, 18, 4),
				core.Text{
					Content: proj.Name,
					Style:   core.Style{FontSize: 13, Color: fg},
				},
			},
		})
	}

	group := func(label string, items ...core.Node) core.Node {
		return core.View{
			Style:    core.Style{Gap: 2},
			Children: append([]core.Node{sidebarHeading(label)}, items...),
		}
	}
	homeLabel := l.tr("工作台", "Workspace")
	engineLabel := l.tr("引擎与编辑器", "Engines & Editor")
	communityLabel := l.tr("社区游戏", "Community")
	newBtnLabel := l.tr("新建游戏", "New Game")
	newBtnAction := func() { l.OpenNewProject("starter") }
	if isAppMode {
		homeLabel = l.tr("应用", "Apps")
		engineLabel = "SDK"
		communityLabel = l.tr("社区应用", "Community")
		newBtnLabel = l.tr("新建 App", "New App")
		newBtnAction = func() { l.OpenNewApp("nsgo-go") }
	}

	create := []core.Node{navButton("nav-home", homeLabel, lucide.House, ViewHome), navButton("nav-templates", l.tr("模板", "Templates"), lucide.LayoutPanelLeft, ViewTemplates)}
	tools := []core.Node{navButton("nav-engine", engineLabel, lucide.Box, ViewEngine)}
	discover := []core.Node{navButton("nav-community", communityLabel, lucide.Compass, ViewCommunity)}
	if !isAppMode {
		create = append(create, navButton("nav-demos", l.tr("示例", "Examples"), lucide.LayoutGrid, ViewDemos))
		tools = append(tools, navButton("nav-kiln", l.tr("建模", "Modeling"), lucide.Shapes, ViewKiln))
		discover = append(discover, navButton("nav-library", l.tr("游戏库", "Library"), lucide.Gamepad2, ViewLibrary))
	}
	create = append(create, navButton("nav-docs", l.tr("文档", "Docs"), lucide.BookOpen, ViewDocs))
	tools = append(tools,
		navButton("nav-components", l.tr("组件", "Components"), lucide.Blocks, ViewComponents),
		navButton("nav-plugins", l.tr("插件", "Plugins"), lucide.Puzzle, ViewPlugins),
	)

	groups := []core.Node{
		group(l.tr("创作", "Create"), create...),
		group(l.tr("工具", "Tools"), tools...),
		group(l.tr("发现", "Discover"), discover...),
	}
	if pluginViews := l.PluginViews(); len(pluginViews) > 0 {
		activePV, hasActivePV := l.ActivePluginView()
		items := make([]core.Node, 0, len(pluginViews))
		for _, pv := range pluginViews {
			iconFn := pv.Icon
			if iconFn == nil {
				iconFn = lucide.Puzzle
			}
			active := cur == ViewPluginHost && hasActivePV && activePV.ID == pv.ID
			items = append(items, navItemBtn("nav-plugin-view-"+pv.ID, l.loc(pv.Title, pv.TitleEN), iconFn, active, navItemHeight, func() {
				l.OpenPluginView(pv.ID)
			}))
		}
		groups = append(groups, group(l.tr("扩展视图", "Extensions"), items...))
	}
	if len(pinnedNodes) > 0 {
		groups = append(groups, group(l.tr("固定", "Pinned"), pinnedNodes...))
	}

	return core.View{
		TestID: "launcher-sidebar",
		Style: core.Style{
			Width:      core.Pt(sidebarWidth),
			Height:     core.Pct(100),
			Background: colSidebar,
			Padding:    core.Edges{Top: 4, Right: 12, Bottom: 4, Left: 12},
			Gap:        14,
			FlexShrink: core.Shrink(0),
			Transition: trTheme,
		},
		Children: []core.Node{
			secondaryBtn("nav-new-project", newBtnLabel, lucide.Plus, 36, newBtnAction),
			ui.ScrollView{
				TestID:       "launcher-nav-" + string(l.Mode()),
				EdgeColor:    func() core.Color { return colSidebar },
				Style:        core.Style{FlexGrow: 1, FlexBasis: core.Pt(0)},
				ContentStyle: core.Style{Gap: 14},
				Children:     groups,
			},
			navButton("nav-settings", l.tr("设置", "Settings"), lucide.Settings, ViewSettings),
		},
	}
}

func sidebarHeading(text string) core.Node {
	return core.Text{
		Content: text,
		Style:   core.Style{FontSize: 11, FontWeight: 600, Color: colMuted, Padding: core.Edges{Left: 10, Right: 10, Bottom: 4}},
	}
}

func pageView(cx *core.Scope, l *Launcher) core.Node {
	switch l.View() {
	case ViewHome:
		return homeView(l)
	case ViewProject:
		return projectDetailView(l)
	case ViewEngine:
		return engineView(l)
	case ViewKiln:
		return kilnView(l)
	case ViewDemos:
		return demosView(l)
	case ViewTemplates:
		return templatesView(l)
	case ViewComponents:
		return componentsView(l)
	case ViewDocs:
		return docsView(l)
	case ViewLibrary:
		return libraryView(l)
	case ViewProfile:
		return profileView(l)
	case ViewPlugins:
		return pluginsView(l)
	case ViewCommunity:
		return communityView(l)
	case ViewPluginHost:
		return pluginHostView(cx, l)
	case ViewSettings:
		return settingsView(l)
	default:
		return homeView(l)
	}
}

func statusBarShell(rev *core.Signal[uint64], showLogSig *core.Signal[bool], l *Launcher) core.Node {
	return core.View{
		StyleFunc: func() core.Style {
			_ = rev.Get()
			return core.Style{
				Background: colSidebar,
				FlexShrink: core.Shrink(0),
				Transition: trTheme,
			}
		},
		Children: []core.Node{
			core.Presence{
				When: showLogSig.Get,
				Then: func(cx *core.Scope) core.Node {
					enter := drawerEnterSpec()
					m := core.NewMotion(cx, &enter)
					m.Exit(drawerExitSpec())
					var cached core.Node
					return core.View{
						Style: core.Style{
							Animated: m.Style(),
						},
						Children: []core.Node{
							core.Dynamic(func(cx *core.Scope) core.Node {
								_ = rev.Get()
								applyPalette(cx.Env().Dark())
								if (!cx.Present() || !l.ShowLog()) && cached != nil {
									return cached
								}
								cached = buildLogDrawerView(cx, l)
								return cached
							}),
						},
					}
				},
			},
			core.Dynamic(func(cx *core.Scope) core.Node {
				_ = rev.Get()
				applyPalette(cx.Env().Dark())
				return statusBarStrip(l)
			}),
		},
	}
}

func buildLogDrawerView(cx *core.Scope, l *Launcher) core.Node {
	entries := l.Logs()
	logNodes := make([]core.Node, 0, len(entries)+1)
	if len(entries) == 0 {
		logNodes = append(logNodes, core.Text{
			Content: l.tr("暂无构建日志", "No build logs yet"),
			Style:   core.Style{FontFamily: monoFont, FontSize: 12, Color: colMuted, LineHeight: 19},
		})
	} else {
		for _, entry := range entries {
			fg := colSecondary
			switch entry.Level {
			case LogSuccess:
				fg = colLive
			case LogAccent:
				fg = colAccentText
			case LogError:
				fg = colDanger
			}
			logNodes = append(logNodes, core.Text{
				Content: entry.Text,
				Style:   core.Style{FontFamily: monoFont, FontSize: 12, Color: fg, LineHeight: 19},
			})
		}
	}
	copied := l.CopiedTarget() == "build-log"
	copyIcon := lucide.Copy
	copyLabel := l.tr("复制", "Copy")
	copyFg := colBody
	if copied {
		copyIcon = lucide.Check
		copyLabel = l.tr("已复制", "Copied")
		copyFg = colLive
	}
	return core.View{
		TestID: "status-log-drawer",
		Style: core.Style{
			Borders:     core.Edges{Bottom: 1},
			BorderColor: colBorder,
		},
		Children: []core.Node{
			core.View{
				Style: core.Style{
					Direction:      core.Row,
					AlignItems:     core.AlignCenter,
					JustifyContent: core.JustifySpaceBetween,
					Padding:        core.Symmetric(6, 20),
					Borders:        core.Edges{Bottom: 1},
					BorderColor:    colBorder,
				},
				Children: []core.Node{
					core.View{
						Style: core.Style{Direction: core.Row, AlignItems: core.AlignCenter, Gap: 8},
						Children: []core.Node{
							core.Text{
								Content: l.tr("构建日志", "Build Log"),
								Style:   core.Style{FontSize: 12, FontWeight: 600, Color: colSecondary},
							},
							core.Text{
								Content: fmt.Sprintf(l.tr("%d 行", "%d lines"), len(entries)),
								Style:   core.Style{FontFamily: monoFont, FontSize: 11, Color: colMuted},
							},
						},
					},
					studioBtn("status-log-copy", copyLabel, copyIcon, colBtn, copyFg, colBtnRim, 24, 10, 12, 500, func() {
						if text := l.CopyLogs(); text != "" {
							cx.SetClipboard(text)
						}
					}),
				},
			},
			ui.ScrollView{
				EdgeColor: func() core.Color { return colSidebar },
				Style: core.Style{
					MaxHeight: core.Pt(180),
				},
				ContentStyle: core.Style{
					Padding: core.Symmetric(10, 20),
					Gap:     4,
				},
				Children: logNodes,
			},
		},
	}
}

func statusBarStrip(l *Launcher) core.Node {
	activeDl, _, dlStatus := l.ActiveDownloads()
	dlDot := colIdleDot
	dlActive := len(activeDl) > 0
	if dlActive {
		dlDot = colAccent
	}
	lastText, lastLvl := l.LastBuildSummary()
	lastCol := colSecondary
	if lastLvl == LogAccent {
		lastCol = colAccentText
	} else if lastLvl == LogError {
		lastCol = colDanger
	}
	devRunning := false
	devDotCol := colAccent
	for _, p := range l.Projects() {
		if p.DevRunning {
			devRunning = true
			if p.DevReady {
				lastText = fmt.Sprintf("%s · %s", p.Name, l.tr("运行中", "Running"))
				lastCol = colLive
				devDotCol = colLive
			} else if p.DevStage != "" {
				lastText = fmt.Sprintf("%s · %s", p.Name, p.DevStage)
				lastCol = colAccentText
			} else {
				lastText = fmt.Sprintf("%s · %s", p.Name, l.tr("编译启动中...", "Building..."))
				lastCol = colAccentText
			}
			break
		}
	}
	logBtnLabel := l.tr("构建日志", "Build Log")
	if l.ShowLog() {
		logBtnLabel = l.tr("收起日志", "Hide Log")
	}

	dlIndicator := statusDot(dlDot, 7)
	if dlActive {
		dlIndicator = pulsingStatusDot(dlDot, 7)
	}

	statusBtnStyle := core.Style{
		Direction:    core.Row,
		AlignItems:   core.AlignCenter,
		Gap:          6,
		Padding:      core.Symmetric(3, 6),
		CornerRadius: 4,
		Cursor:       core.CursorPointer,
		Opacity:      core.Alpha(1),
		Transition:   trFast,
		Hover:        &core.Style{Background: colNavHover},
		Active:       &core.Style{Opacity: core.Alpha(0.75)},
	}

	lastBuildNode := core.Node(core.Text{
		TestID:  "status-last-build",
		Content: lastText,
		Style:   core.Style{FontFamily: monoFont, FontSize: 12, Color: lastCol},
	})
	if devRunning {
		lastBuildNode = core.View{
			Style: core.Style{Direction: core.Row, AlignItems: core.AlignCenter, Gap: 6},
			Children: []core.Node{
				pulsingStatusDot(devDotCol, 7),
				lastBuildNode,
			},
		}
	}

	sdkText := l.tr("还没有下载 SDK", "No SDK downloaded yet")
	if len(l.Engines()) > 0 {
		sdkText = "NSGo " + shortEngineVersion(l.DefaultEngineVersion())
	}
	leftStatus := []core.Node{
		core.View{
			TestID: "status-engine-btn",
			Style:  statusBtnStyle,
			OnPress: func(core.PressEvent) {
				l.Navigate(ViewEngine)
			},
			Children: []core.Node{
				statusDot(colAccent, 7),
				core.Text{
					Content: sdkText,
					Style:   core.Style{FontFamily: monoFont, FontSize: 12, Color: colSecondary},
				},
			},
		},
	}
	if l.Mode() != ModeApp {
		leftStatus = append(leftStatus, core.View{
			TestID: "status-dl-btn",
			Style:  statusBtnStyle,
			OnPress: func(core.PressEvent) {
				l.ToggleDownloads()
			},
			Children: []core.Node{
				dlIndicator,
				core.Text{
					Content: dlStatus,
					Style:   core.Style{FontFamily: monoFont, FontSize: 12, Color: colSecondary},
				},
			},
		})
	}
	leftStatus = append(leftStatus, lastBuildNode)

	return core.View{
		TestID: "launcher-status-bar",
		Style: core.Style{
			Direction:      core.Row,
			AlignItems:     core.AlignCenter,
			JustifyContent: core.JustifySpaceBetween,
			MinHeight:      core.Pt(34),
			Padding:        core.Symmetric(0, 12),
			Gap:            16,
		},
		Children: []core.Node{
			core.View{
				Style:    core.Style{Direction: core.Row, AlignItems: core.AlignCenter, Gap: 10},
				Children: leftStatus,
			},
			core.View{
				Style:    core.Style{Direction: core.Row, AlignItems: core.AlignCenter, Gap: 10},
				Children: statusRightChildren(l, logBtnLabel),
			},
		},
	}
}

func statusRightChildren(l *Launcher, logBtnLabel string) []core.Node {
	var out []core.Node
	for _, si := range l.PluginStatusItems() {
		item := si
		txt := ""
		if item.Text != nil {
			txt = item.Text(l)
		}
		if txt == "" {
			continue
		}
		dot := colMuted
		switch item.Tone {
		case "ok":
			dot = colLive
		case "accent":
			dot = colAccentText
		case "warn":
			dot = colWarnDot
		}
		var press func(core.PressEvent)
		if item.OnPress != nil {
			fn := item.OnPress
			press = func(core.PressEvent) { fn(l) }
		}
		st := core.Style{
			Direction:    core.Row,
			AlignItems:   core.AlignCenter,
			Gap:          6,
			Padding:      core.Symmetric(3, 6),
			CornerRadius: 4,
			Transition:   trFast,
		}
		if press != nil {
			st.Cursor = core.CursorPointer
			st.Hover = &core.Style{Background: colNavHover}
			st.Active = &core.Style{Opacity: core.Alpha(0.75)}
		}
		out = append(out, core.View{
			TestID:  "status-plugin-" + item.ID,
			Style:   st,
			OnPress: press,
			Children: []core.Node{
				statusDot(dot, 6),
				core.Text{Content: txt, Style: core.Style{FontFamily: monoFont, FontSize: 12, Color: colSecondary}},
			},
		})
	}
	docStatus := l.tr("文档已离线同步", "Docs synced offline")
	if l.Mode() == ModeApp {
		docStatus = fmt.Sprintf(l.tr("NSGo 文档 · %d 篇", "NSGo Docs · %d"), len(l.ModeDocArticles()))
	} else if !l.IsSeeded() {
		if l.HasLiveDocs() {
			docStatus = fmt.Sprintf(l.tr("本地文档 · %d 篇", "Local docs · %d"), len(l.DocArticles()))
		} else {
			docStatus = l.tr("内置参考文档", "Built-in docs")
		}
	}
	out = append(out,
		core.View{
			TestID: "status-docs-btn",
			Style: core.Style{
				Padding:      core.Symmetric(3, 6),
				CornerRadius: 4,
				Cursor:       core.CursorPointer,
				Transition:   trFast,
				Hover:        &core.Style{Background: colNavHover},
				Active:       &core.Style{Opacity: core.Alpha(0.75)},
			},
			OnPress: func(core.PressEvent) { l.Navigate(ViewDocs) },
			Children: []core.Node{
				core.Text{
					Content: docStatus,
					Style:   core.Style{FontFamily: monoFont, FontSize: 12, Color: colSecondary},
				},
			},
		},
		studioBtn("status-log-toggle", logBtnLabel, nil, colField, colBody, colFieldRim, 26, 10, 12, 500, func() {
			l.ToggleLog()
		}),
	)
	return out
}
