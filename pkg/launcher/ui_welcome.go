package launcher

import (
	"fmt"

	"github.com/nsgo-dev/nsgo/base"
	"github.com/nsgo-dev/nsgo/core"
	"github.com/nsgo-dev/nsgo/icons/lucide"
)

// welcomeView is the workspace while its mode has no projects: it takes someone new to NSGo from choosing what to make to a running project.
func welcomeView(l *Launcher) core.Node {
	isApp := l.Mode() == ModeApp
	title := l.tr("欢迎使用 NSGo", "Welcome to NSGo")
	if len(l.Projects()) > 0 {
		title = l.tr("开始第一个游戏", "Start Your First Game")
		if isApp {
			title = l.tr("开始第一个 App", "Start Your First App")
		}
	}
	return core.View{
		TestID: "view-home",
		Style:  core.Style{Gap: 28},
		Children: []core.Node{
			core.View{
				TestID: "home-empty-state",
				Style:  core.Style{Gap: 6},
				Children: []core.Node{
					core.Text{Content: title, Style: core.Style{FontSize: 28, FontWeight: 700, Color: colText}},
					core.Text{Content: l.tr("用 Go 写界面和玩法，同一份代码运行在桌面、手机和网页。你想先做什么？", "Write interfaces and gameplay in Go, and run the same code on desktop, phones and the web. What would you like to make first?"), Style: core.Style{FontSize: 14, LineHeight: 21, Color: colSecondary}},
				},
			},
			core.View{
				Style: core.Style{Display: core.DisplayGrid, Width: core.Pct(100), GridTemplateColumns: "repeat(2, minmax(0, 1fr))", Gap: 16},
				Children: []core.Node{
					welcomeChoice(l, "welcome-choose-app", ModeApp, lucide.AppWindow, "nsgo-desktop",
						l.tr("做应用", "Make an App"), l.tr("工具、笔记、数据看板，有原生窗口和菜单。", "Tools, notes and dashboards with native windows and menus.")),
					welcomeChoice(l, "welcome-choose-game", ModeGame, lucide.Gamepad2, "platformer2d",
						l.tr("做游戏", "Make a Game"), l.tr("2D、3D 和联机，从能玩的模板改起。", "2D, 3D and online, starting from templates you can play.")),
				},
			},
			welcomeSteps(l, isApp),
			welcomeTemplates(l, isApp),
		},
	}
}

// welcomeChoice is a card that picks what the launcher is for; the picked one is outlined.
func welcomeChoice(l *Launcher, testID string, mode WorkspaceMode, icon func() *core.SVG, artwork, title, desc string) core.Node {
	picked := l.Mode() == mode
	rim, mark := colCardBorder, core.Node(nil)
	if picked {
		rim = colAccent
		mark = core.Icon{SVG: lucide.CircleCheck(), Style: core.Style{Width: core.Pt(16), Height: core.Pt(16), Color: colAccentText}}
	}
	return base.Button{
		TestID: testID,
		Label:  title,
		Style: core.Style{
			Direction:    core.Row,
			AlignItems:   core.AlignStretch,
			Height:       core.Pt(148),
			MinWidth:     core.Pt(0),
			Background:   colSurface,
			BorderWidth:  2,
			BorderColor:  rim,
			CornerRadius: 14,
			Overflow:     core.Hidden,
			Cursor:       core.CursorPointer,
			Transition:   trCard,
			Hover: func() *core.Style {
				if picked {
					return nil
				}
				return &core.Style{BorderColor: colHoverCardRim}
			}(),
		},
		OnPress: func(core.PressEvent) { l.SetMode(mode) },
		Children: []core.Node{
			core.View{
				Style: core.Style{FlexGrow: 1, FlexBasis: core.Pt(0), MinWidth: core.Pt(0), Padding: core.All(20), Gap: 8, JustifyContent: core.JustifyCenter},
				Children: []core.Node{
					core.View{
						Style: core.Style{Direction: core.Row, AlignItems: core.AlignCenter, Gap: 10},
						Children: []core.Node{
							core.Icon{SVG: icon(), Style: core.Style{Width: core.Pt(20), Height: core.Pt(20), Color: colAccentText}},
							core.Text{Content: title, Style: core.Style{FontSize: 18, FontWeight: 600, Color: colText}},
							mark,
						},
					},
					core.Text{Content: desc, Style: core.Style{FontSize: 13, LineHeight: 20, Color: colSecondary}},
				},
			},
			templatePreviewCanvas(Template{ID: artwork}, core.Style{Width: core.Pct(46), Height: core.Pct(100), FlexShrink: core.Shrink(0)}),
		},
	}
}

func welcomeSteps(l *Launcher, isApp bool) core.Node {
	goStep, goReady := goToolchainStep(l)

	createTitle, createID, createLabel := l.tr("创建第一个游戏", "Create your first game"), "home-new-btn", l.tr("新建游戏", "New Game")
	create := func() { l.OpenNewProject("starter") }
	runDesc := l.tr("在编辑器里打开它，改动场景或代码，马上看到效果。", "Open it in the editor, change a scene or the code, and see the result right away.")
	if isApp {
		createTitle, createID, createLabel = l.tr("创建第一个 App", "Create your first app"), "home-new-app-btn", l.tr("新建 App", "New App")
		create = func() { l.OpenNewApp("nsgo-go") }
		runDesc = l.tr("点“运行”打开它的窗口。改代码并保存，它会自动重新编译和启动。", "Press Run to open its window. Edit and save the code, and it rebuilds and restarts.")
	}
	newBtn := secondaryBtn(createID, createLabel, nil, 32, create)
	if goReady {
		newBtn = primaryBtn(createID, createLabel, nil, 32, create)
	}

	return cardBox(core.View{
		TestID: "welcome-steps",
		Style:  core.Style{Display: core.DisplayGrid, Width: core.Pct(100), GridTemplateColumns: "repeat(3, minmax(0, 1fr))"},
		Children: []core.Node{
			goStep,
			welcomeStep(2, false, true, createTitle,
				l.tr("起个名字，选好位置，就会得到一个能直接运行的项目。", "Name it and pick a folder to get a project that runs as it is."),
				newBtn, ghostBtn("home-import-btn", l.tr("导入已有项目", "Import existing"), colBody, 32, l.OpenImport)),
			welcomeStep(3, false, true, l.tr("运行并修改", "Run and change it"), runDesc,
				secondaryBtn("welcome-docs", l.tr("阅读入门文档", "Read the guide"), nil, 32, func() { openQuickstart(l) })),
		},
	})
}

// goToolchainStep is the step about Go, the only thing NSGo needs installed, and whether it is done.
func goToolchainStep(l *Launcher) (node core.Node, ready bool) {
	tc, known, checking := l.GoToolchain()
	title := l.tr("安装 Go", "Install Go")
	recheck := ghostBtn("welcome-go-check", l.tr("重新检查", "Check again"), colBody, 32, l.CheckGoToolchain)
	switch {
	case checking:
		return welcomeStep(1, false, false, title, l.tr("正在检查本机的 Go…", "Looking for Go on this computer…")), false
	case !known:
		return welcomeStep(1, false, false, title, l.tr("NSGo 项目用 Go 编译，只需要装这一样。", "NSGo projects are built with Go, the only thing to install.")), true
	case tc.Ready():
		return welcomeStep(1, true, false, l.tr("Go 已就绪", "Go is ready"), fmt.Sprintf(l.tr("本机已安装 Go %s。", "Go %s is installed on this computer."), tc.Version)), true
	default:
		if tc.TooOld {
			title = l.tr("升级 Go", "Update Go")
		}
		return welcomeStep(1, false, false, title, goToolchainProblem(l, tc),
			primaryBtn("welcome-go-download", l.tr("下载 Go", "Download Go"), lucide.Download, 32, func() { l.OpenURL(tc.DownloadURL) }), recheck), false
	}
}

// goToolchainProblem says what keeps tc from building projects.
func goToolchainProblem(l *Launcher, tc GoToolchain) string {
	switch {
	case !tc.Found:
		return fmt.Sprintf(l.tr("没有找到 Go。请安装 %s 或更新的版本，装好后重新检查。", "Go was not found. Install version %s or later, then check again."), tc.MinVersion)
	case tc.TooOld:
		return fmt.Sprintf(l.tr("本机的 Go %s 太旧，请升级到 %s 或更新的版本。", "Go %s is too old. Update to version %s or later."), tc.Version, tc.MinVersion)
	default:
		return l.tr("找到了 Go，但无法运行：", "Go was found but does not run: ") + tc.Error
	}
}

func welcomeStep(n int, done, divided bool, title, desc string, actions ...core.Node) core.Node {
	badge, badgeBg := core.Node(core.Text{Content: fmt.Sprint(n), Style: core.Style{FontSize: 12, FontWeight: 600, Color: colText}}), colBtn
	if done {
		badge = core.Icon{SVG: lucide.Check(), Style: core.Style{Width: core.Pt(14), Height: core.Pt(14), Color: colLive}}
		badgeBg = core.RGBA(0x3DDC84, 0.16)
	}
	st := core.Style{MinWidth: core.Pt(0), Direction: core.Row, AlignItems: core.AlignStart, Gap: 12, Padding: core.All(20)}
	if divided {
		st.Borders, st.BorderColor = core.Edges{Left: 1}, colCardBorder
	}
	body := []core.Node{
		core.Text{Content: title, Style: core.Style{FontSize: 14, LineHeight: 24, FontWeight: 600, Color: colText}},
		core.Text{Content: desc, Style: core.Style{FontSize: 13, LineHeight: 20, Color: colSecondary}},
	}
	if len(actions) > 0 {
		body = append(body, core.View{
			Style:    core.Style{Direction: core.Row, Wrap: core.Wrap, Gap: 6, Padding: core.Edges{Top: 8}},
			Children: actions,
		})
	}
	return core.View{
		Style: st,
		Children: []core.Node{
			core.View{
				Style:    core.Style{Width: core.Pt(24), Height: core.Pt(24), CornerRadius: 12, Background: badgeBg, AlignItems: core.AlignCenter, JustifyContent: core.JustifyCenter, FlexShrink: core.Shrink(0)},
				Children: []core.Node{badge},
			},
			core.View{Style: core.Style{FlexGrow: 1, FlexBasis: core.Pt(0), MinWidth: core.Pt(0), Gap: 4}, Children: body},
		},
	}
}

// beginnerTemplates are the templates of each mode that show the most with the least to read.
var beginnerTemplates = map[WorkspaceMode][]string{
	ModeApp:  {"nsgo-go", "nsgo-desktop", "nsgo-notes", "nsgo-tabs"},
	ModeGame: {"starter", "platformer2d", "survivors2d", "action3d"},
}

func welcomeTemplates(l *Launcher, isApp bool) core.Node {
	mode := ModeGame
	if isApp {
		mode = ModeApp
	}
	byID := map[string]Template{}
	for _, t := range l.ModeTemplates() {
		byID[t.ID] = t
	}
	var cards []core.Node
	for _, id := range beginnerTemplates[mode] {
		if t, ok := byID[id]; ok {
			cards = append(cards, welcomeTemplateCard(l, t))
		}
	}
	return core.View{
		Style: core.Style{Gap: 12},
		Children: []core.Node{
			sectionHeader(l.tr("从模板开始", "Start from a Template"), "welcome-all-templates", l.tr("全部模板", "All templates"), func() { l.Navigate(ViewTemplates) }),
			core.View{
				Style:    core.Style{Display: core.DisplayGrid, Width: core.Pct(100), GridTemplateColumns: "repeat(4, minmax(0, 1fr))", Gap: 16},
				Children: cards,
			},
		},
	}
}

func welcomeTemplateCard(l *Launcher, t Template) core.Node {
	title, desc, _ := localizedTemplate(t, l.Language() == LanguageEN)
	return base.Button{
		TestID: "welcome-template-" + t.ID,
		Label:  title,
		Style: core.Style{
			MinWidth:       core.Pt(0),
			AlignItems:     core.AlignStretch,
			JustifyContent: core.JustifyStart,
			Background:     colSurface,
			BorderWidth:    1,
			BorderColor:    colCardBorder,
			CornerRadius:   12,
			Overflow:       core.Hidden,
			Cursor:         core.CursorPointer,
			Transition:     trCard,
			Hover:          cardHoverStyle(2),
		},
		OnPress: func(core.PressEvent) { l.OpenNewProject(t.ID) },
		Children: []core.Node{
			templatePreviewCanvas(t, core.Style{Width: core.Pct(100), Height: core.Pt(128)}),
			core.View{
				Style: core.Style{Padding: core.All(14), Gap: 4},
				Children: []core.Node{
					core.Text{Content: title, Style: core.Style{FontSize: 14, FontWeight: 600, Color: colText}},
					core.Text{Content: desc, MaxLines: 2, Style: core.Style{FontSize: 12, LineHeight: 18, Color: colSecondary}},
				},
			},
		},
	}
}

func sectionHeader(title, linkID, link string, onPress func()) core.Node {
	return core.View{
		Style: core.Style{Direction: core.Row, AlignItems: core.AlignCenter, JustifyContent: core.JustifySpaceBetween, Gap: 12},
		Children: []core.Node{
			core.Text{Content: title, Style: core.Style{FontSize: 16, FontWeight: 600, Color: colText}},
			ghostBtn(linkID, link, colAccentText, 28, onPress),
		},
	}
}

// openQuickstart opens the first page of the current mode's docs.
func openQuickstart(l *Launcher) {
	if docs := l.ModeDocArticles(); len(docs) > 0 {
		l.SelectModeDoc(docs[0].ID)
	}
}

// learnLinks point from a workspace with projects to what helps with the next one.
func learnLinks(l *Launcher, isApp bool) core.Node {
	explore := learnLink("home-learn-examples", lucide.LayoutGrid, l.tr("看示例", "Explore examples"), l.tr("试玩完整的小游戏，再读它的源码导读。", "Play complete small games, then walk through their code."), func() { l.Navigate(ViewDemos) })
	if isApp {
		explore = learnLink("home-learn-components", lucide.Blocks, l.tr("加组件", "Add components"), l.tr("把现成的界面和功能装进你的项目。", "Install ready-made interface and features into your project."), func() { l.Navigate(ViewComponents) })
	}
	return core.View{
		Style: core.Style{Display: core.DisplayGrid, Width: core.Pct(100), GridTemplateColumns: "repeat(3, minmax(0, 1fr))", Gap: 16},
		Children: []core.Node{
			learnLink("home-learn-docs", lucide.BookOpen, l.tr("读文档", "Read the docs"), l.tr("从快速开始到发布，离线也能看。", "From getting started to publishing, offline too."), func() { openQuickstart(l) }),
			explore,
			learnLink("home-learn-community", lucide.Compass, l.tr("逛社区", "Visit the community"), l.tr("看看别人用 NSGo 做了什么。", "See what others have made with NSGo."), func() { l.Navigate(ViewCommunity) }),
		},
	}
}

func learnLink(testID string, icon func() *core.SVG, title, desc string, onPress func()) core.Node {
	return base.Button{
		TestID: testID,
		Label:  title,
		Style: core.Style{
			MinWidth:       core.Pt(0),
			Direction:      core.Row,
			AlignItems:     core.AlignCenter,
			JustifyContent: core.JustifyStart,
			Gap:            14,
			Padding:        core.All(16),
			Background:     colSurface,
			BorderWidth:    1,
			BorderColor:    colCardBorder,
			CornerRadius:   12,
			Cursor:         core.CursorPointer,
			Transition:     trCard,
			Hover:          cardHoverStyle(2),
		},
		OnPress: func(core.PressEvent) { onPress() },
		Children: []core.Node{
			core.View{
				Style:    core.Style{Width: core.Pt(36), Height: core.Pt(36), CornerRadius: 10, Background: core.RGBA(0x2563EB, 0.16), AlignItems: core.AlignCenter, JustifyContent: core.JustifyCenter, FlexShrink: core.Shrink(0)},
				Children: []core.Node{core.Icon{SVG: icon(), Style: core.Style{Width: core.Pt(18), Height: core.Pt(18), Color: colAccentText}}},
			},
			core.View{
				Style: core.Style{FlexGrow: 1, FlexBasis: core.Pt(0), MinWidth: core.Pt(0), Gap: 2},
				Children: []core.Node{
					core.Text{Content: title, Style: core.Style{FontSize: 14, FontWeight: 600, Color: colText}},
					core.Text{Content: desc, Style: core.Style{FontSize: 12, LineHeight: 18, Color: colSecondary}},
				},
			},
		},
	}
}

// goToolchainNotice warns above the projects that they cannot be built, or is nil while nothing is wrong.
func goToolchainNotice(l *Launcher) core.Node {
	tc, known, _ := l.GoToolchain()
	if !known || tc.Ready() {
		return nil
	}
	return core.View{
		TestID: "home-go-notice",
		Style: core.Style{
			Direction: core.Row, AlignItems: core.AlignCenter, Gap: 12, Padding: core.Symmetric(10, 16),
			Background: core.RGBA(0xFFC14D, 0.10), BorderWidth: 1, BorderColor: core.RGBA(0xFFC14D, 0.35), CornerRadius: 12,
		},
		Children: []core.Node{
			core.Icon{SVG: lucide.TriangleAlert(), Style: core.Style{Width: core.Pt(16), Height: core.Pt(16), Color: colWarn, FlexShrink: core.Shrink(0)}},
			core.Text{Content: goToolchainProblem(l, tc), Style: core.Style{FlexGrow: 1, FlexBasis: core.Pt(0), MinWidth: core.Pt(0), FontSize: 13, Color: colText}},
			ghostBtn("home-go-check", l.tr("重新检查", "Check again"), colBody, 30, l.CheckGoToolchain),
			secondaryBtn("home-go-download", l.tr("下载 Go", "Download Go"), nil, 30, func() { l.OpenURL(tc.DownloadURL) }),
		},
	}
}
