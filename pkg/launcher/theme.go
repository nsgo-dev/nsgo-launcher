package launcher

import (
	"github.com/nsgo-dev/nsgo/base"
	"github.com/nsgo-dev/nsgo/core"
	"github.com/nsgo-dev/nsgo/ui"
)

// Launcher palette tokens updated dynamically by applyPalette for dark and light modes.
var (
	paletteDark = true

	colClear core.Color

	colBg           = core.RGB(0x151A23)
	colSidebar      = core.RGB(0x0E1118)
	colSurface      = core.RGB(0x1B212C)
	colField        = core.RGB(0x1A202B)
	colFieldHover   = core.RGB(0x232B39)
	colBtn          = core.RGB(0x262E3C)
	colBtnHover     = core.RGB(0x303A4B)
	colNavActive    = core.RGB(0x222A38)
	colNavHover     = core.RGB(0x191F2A)
	colRowHover     = core.RGB(0x202734)
	colTabActive    = core.RGB(0x2C3647)
	colAvatarBg     = core.RGB(0x263145)
	colAvatarRim    = core.RGB(0x3A5580)
	colBorder       = core.RGB(0x232A37)
	colCardBorder   = core.RGB(0x293241)
	colHoverCardRim = core.RGB(0x44546E)
	colRowBorder    = core.RGB(0x252D3A)
	colFieldRim     = core.RGB(0x303A4B)
	colBtnRim       = core.RGB(0x38445A)

	colAccent      = core.RGB(0x2563EB)
	colAccentHover = core.RGB(0x3B82F6)
	colAccentText  = core.RGB(0x7DB9FF)
	colLive        = core.RGB(0x3DDC84)
	colWarn        = core.RGB(0xFFD27F)
	colWarnDot     = core.RGB(0xFFC14D)
	colDanger      = core.RGB(0xFF5C7A)
	colDangerText  = core.RGB(0xFF8BA0)
	colDangerFill  = core.RGB(0xC4314B)
	colDangerHover = core.RGB(0xDC3A56)
	colIdleDot     = core.RGB(0x4A5263)

	colWhite      = core.RGB(0xFFFFFF)
	colActiveText = core.RGB(0xFFFFFF)
	colText       = core.RGB(0xEEF1F6)
	colBody       = core.RGB(0xC3CAD6)
	colSecondary  = core.RGB(0xA9B2C1)
	colMuted      = core.RGB(0x929DB0)
	colFaint      = core.RGB(0x6B7588)

	colScrim = core.RGBA(0x06080D, 0.68)
)

func themeAppearance(mode ThemeMode) core.Appearance {
	switch mode.Effective() {
	case ThemeLight:
		return core.AppearanceLight
	case ThemeSystem:
		return core.AppearanceSystem
	default:
		return core.AppearanceDark
	}
}

func applyPalette(dark bool) {
	if paletteDark == dark {
		return
	}
	paletteDark = dark
	if dark {
		colBg = core.RGB(0x151A23)
		colSidebar = core.RGB(0x0E1118)
		colSurface = core.RGB(0x1B212C)
		colField = core.RGB(0x1A202B)
		colFieldHover = core.RGB(0x232B39)
		colBtn = core.RGB(0x262E3C)
		colBtnHover = core.RGB(0x303A4B)
		colNavActive = core.RGB(0x222A38)
		colNavHover = core.RGB(0x191F2A)
		colRowHover = core.RGB(0x202734)
		colTabActive = core.RGB(0x2C3647)
		colAvatarBg = core.RGB(0x263145)
		colAvatarRim = core.RGB(0x3A5580)
		colBorder = core.RGB(0x232A37)
		colCardBorder = core.RGB(0x293241)
		colHoverCardRim = core.RGB(0x44546E)
		colRowBorder = core.RGB(0x252D3A)
		colFieldRim = core.RGB(0x303A4B)
		colBtnRim = core.RGB(0x38445A)

		colAccent = core.RGB(0x2563EB)
		colAccentHover = core.RGB(0x3B82F6)
		colAccentText = core.RGB(0x7DB9FF)
		colLive = core.RGB(0x3DDC84)
		colWarn = core.RGB(0xFFD27F)
		colWarnDot = core.RGB(0xFFC14D)
		colDanger = core.RGB(0xFF5C7A)
		colDangerText = core.RGB(0xFF8BA0)
		colDangerFill = core.RGB(0xC4314B)
		colDangerHover = core.RGB(0xDC3A56)
		colIdleDot = core.RGB(0x4A5263)

		colActiveText = core.RGB(0xFFFFFF)
		colText = core.RGB(0xEEF1F6)
		colBody = core.RGB(0xC3CAD6)
		colSecondary = core.RGB(0xA9B2C1)
		colMuted = core.RGB(0x929DB0)
		colFaint = core.RGB(0x6B7588)
		colScrim = core.RGBA(0x06080D, 0.68)
		return
	}

	// Crisp neutral light studio palette (WCAG AA+ contrast on white/slate surfaces).
	colBg = core.RGB(0xFBFCFE)
	colSidebar = core.RGB(0xEDF1F7)
	colSurface = core.RGB(0xFFFFFF)
	colField = core.RGB(0xF3F6FA)
	colFieldHover = core.RGB(0xE9EEF6)
	colBtn = core.RGB(0xEEF2F8)
	colBtnHover = core.RGB(0xE2E9F3)
	colNavActive = core.RGB(0xDCE5F2)
	colNavHover = core.RGB(0xE4EAF3)
	colRowHover = core.RGB(0xF7F9FC)
	colTabActive = core.RGB(0xE1E8F3)
	colAvatarBg = core.RGB(0xDBEAFE)
	colAvatarRim = core.RGB(0x93C5FD)
	colBorder = core.RGB(0xDCE3ED)
	colCardBorder = core.RGB(0xE1E7F0)
	colHoverCardRim = core.RGB(0xA3B4CC)
	colRowBorder = core.RGB(0xEBEFF5)
	colFieldRim = core.RGB(0xD3DCE8)
	colBtnRim = core.RGB(0xD0DAE7)

	colAccent = core.RGB(0x2563EB)
	colAccentHover = core.RGB(0x1D4ED8)
	colAccentText = core.RGB(0x1D4ED8)
	colLive = core.RGB(0x15803D)
	colWarn = core.RGB(0xB45309)
	colWarnDot = core.RGB(0xD97706)
	colDanger = core.RGB(0xDC2626)
	colDangerText = core.RGB(0xB91C1C)
	colDangerFill = core.RGB(0xDC2626)
	colDangerHover = core.RGB(0xB91C1C)
	colIdleDot = core.RGB(0x94A3B8)

	colActiveText = core.RGB(0x0F172A)
	colText = core.RGB(0x0F172A)
	colBody = core.RGB(0x334155)
	colSecondary = core.RGB(0x475569)
	colMuted = core.RGB(0x64748B)
	colFaint = core.RGB(0x94A3B8)
	colScrim = core.RGBA(0x0F172A, 0.42)
}

// launcherTheme gives the components of package ui, such as selects and switches, the launcher's palette in both appearances.
func launcherTheme() *core.Theme {
	shown := paletteDark
	defer func() { applyPalette(shown) }()
	fill := func(p *core.Palette) {
		p.Background, p.Surface, p.SurfaceHover, p.SurfacePressed = colBg, colSurface, colFieldHover, colBtnHover
		p.Border, p.Text, p.TextMuted = colCardBorder, colText, colMuted
		p.Accent, p.AccentHover, p.AccentPressed, p.AccentText = colAccent, colAccentHover, colAccent, colWhite
		p.Danger, p.Warning, p.Success = colDanger, colWarn, colLive
		p.Colors["inset"], p.Colors["raised"] = colField, colBtn
		p.Colors["field"], p.Colors["fieldBorder"], p.Colors["line"] = colField, colFieldRim, colRowBorder
		p.Colors["faint"], p.Colors["accentFill"], p.Colors["info"] = colFaint, colAccent, colAccentText
	}
	t := core.DefaultTheme().Clone()
	applyPalette(false)
	fill(&t.Light)
	applyPalette(true)
	fill(&t.Dark)
	return t
}

// popoverShadow lifts menus and dialogs off what they cover.
func popoverShadow() []core.BoxShadow {
	alpha := float32(0.16)
	if paletteDark {
		alpha = 0.45
	}
	return []core.BoxShadow{{Offset: core.Point{Y: 12}, Blur: 32, Color: core.RGBA(0x05070C, alpha)}}
}

const monoFont = "JetBrains Mono, ui-monospace, Menlo, monospace"

// Shared compact helper components for consistent dark studio styling.

func statusDot(c core.Color, size core.Points) core.Node {
	return core.View{
		Style: core.Style{
			Width:        core.Pt(size),
			Height:       core.Pt(size),
			CornerRadius: size / 2,
			Background:   c,
			FlexShrink:   core.Shrink(0),
		},
	}
}

func badgePill(text string, bg, fg core.Color, mono bool) core.Node {
	st := core.Style{
		FontSize:   11,
		FontWeight: 600,
		Color:      fg,
	}
	if mono {
		st.FontFamily = monoFont
	}
	return core.View{
		Style: core.Style{
			Background:     bg,
			CornerRadius:   4,
			Padding:        core.Symmetric(2, 8),
			AlignItems:     core.AlignCenter,
			JustifyContent: core.JustifyCenter,
			FlexShrink:     core.Shrink(0),
		},
		Children: []core.Node{
			core.Text{Content: text, Style: st},
		},
	}
}

func studioBtn(testID, text string, icon func() *core.SVG, bg, fg, rim core.Color, h core.Points, padH core.Points, fontSize core.Points, weight core.FontWeight, onPress func()) core.Node {
	return studioBtnSized(testID, text, icon, bg, fg, rim, 0, h, padH, fontSize, weight, onPress)
}

func studioBtnWidth(testID, text string, bg, fg, rim core.Color, w, h, fontSize core.Points, weight core.FontWeight, onPress func()) core.Node {
	return studioBtnSized(testID, text, nil, bg, fg, rim, w, h, 8, fontSize, weight, onPress)
}

func studioBtnSized(testID, text string, icon func() *core.SVG, bg, fg, rim core.Color, w, h, padH, fontSize core.Points, weight core.FontWeight, onPress func()) core.Node {
	kids := make([]core.Node, 0, 2)
	if icon != nil {
		if svg := icon(); svg != nil {
			kids = append(kids, core.Icon{
				SVG:   svg,
				Style: core.Style{Width: core.Pt(14), Height: core.Pt(14), Color: fg},
			})
		}
	}
	if text != "" {
		kids = append(kids, core.Text{
			Content: text,
			Style: core.Style{
				FontSize:   fontSize,
				FontWeight: weight,
				Color:      fg,
			},
		})
	}
	st := core.Style{
		Direction:      core.Row,
		AlignItems:     core.AlignCenter,
		JustifyContent: core.JustifyCenter,
		Gap:            6,
		Height:         core.Pt(h),
		Padding:        core.Symmetric(0, padH),
		CornerRadius:   8,
		Background:     bg,
		FlexShrink:     core.Shrink(0),
		Cursor:         core.CursorPointer,
		Opacity:        core.Alpha(1),
		Transform:      core.Transform{Scale: 1},
		Transition:     trFast,
	}
	if w > 0 {
		st.Width = core.Pt(w)
	}
	if rim != colClear {
		st.BorderWidth = 1
		st.BorderColor = rim
	}
	if onPress != nil {
		hoverBg := hoverFillFor(bg)
		hoverSt := &core.Style{
			Background: hoverBg,
		}
		if rim == colBtnRim || rim == colFieldRim {
			hoverSt.BorderColor = colHoverCardRim
		} else if bg == colClear && rim == colClear {
			hoverSt.Background = colNavHover
		} else if hoverBg == bg {
			hoverSt.Opacity = core.Alpha(0.88)
		}
		st.Hover = hoverSt
		st.Active = &core.Style{
			Transform: core.Transform{Scale: 0.97},
			Opacity:   core.Alpha(0.90),
		}
	}
	var press func(core.PressEvent)
	if onPress != nil {
		press = func(core.PressEvent) { onPress() }
	}
	return base.Button{
		TestID:   testID,
		Label:    text,
		Style:    st,
		OnPress:  press,
		Children: kids,
	}
}

// startAligned makes a button from studioBtn as wide as its column with its label at the start, as a menu's rows are.
func startAligned(n core.Node) core.Node {
	b, ok := n.(base.Button)
	if !ok {
		return n
	}
	b.Style.Width, b.Style.JustifyContent = core.Pct(100), core.JustifyStart
	return b
}

func navItemBtn(testID, text string, icon func() *core.SVG, active bool, h core.Points, onPress func()) core.Node {
	bg := colClear
	fg := colSecondary
	if active {
		bg = colNavActive
		fg = colActiveText
	}
	kids := make([]core.Node, 0, 2)
	if icon != nil {
		if svg := icon(); svg != nil {
			kids = append(kids, core.Icon{
				SVG:   svg,
				Style: core.Style{Width: core.Pt(15), Height: core.Pt(15), Color: fg},
			})
		}
	}
	kids = append(kids, core.Text{
		Content: text,
		Style: core.Style{
			FontSize:   13,
			FontWeight: 500,
			Color:      fg,
		},
	})
	var press func(core.PressEvent)
	if onPress != nil {
		press = func(core.PressEvent) { onPress() }
	}
	hoverBg := colNavHover
	if active {
		hoverBg = colNavActive
	}
	return base.Button{
		TestID: testID,
		Label:  text,
		Style: core.Style{
			Direction:      core.Row,
			AlignItems:     core.AlignCenter,
			JustifyContent: core.JustifyStart,
			Gap:            10,
			Width:          core.Pct(100),
			Height:         core.Pt(h),
			Padding:        core.Symmetric(0, 10),
			CornerRadius:   8,
			Background:     bg,
			Cursor:         core.CursorPointer,
			Opacity:        core.Alpha(1),
			Transform:      core.Transform{Scale: 1},
			Transition:     trFast,
			Hover:          &core.Style{Background: hoverBg},
			Active:         &core.Style{Transform: core.Transform{Scale: 0.985}, Opacity: core.Alpha(0.90)},
		},
		OnPress:  press,
		Children: kids,
	}
}

func primaryBtn(testID, text string, icon func() *core.SVG, h core.Points, onPress func()) core.Node {
	return studioBtn(testID, text, icon, colAccent, colWhite, colClear, h, 14, 13, 600, onPress)
}

func secondaryBtn(testID, text string, icon func() *core.SVG, h core.Points, onPress func()) core.Node {
	return studioBtn(testID, text, icon, colBtn, colText, colBtnRim, h, 14, 13, 500, onPress)
}

func ghostBtn(testID, text string, fg core.Color, h core.Points, onPress func()) core.Node {
	return studioBtn(testID, text, nil, colClear, fg, colClear, h, 10, 13, 500, onPress)
}

func outlineBtn(testID, text string, fg, border core.Color, h core.Points, onPress func()) core.Node {
	return studioBtn(testID, text, nil, colClear, fg, border, h, 14, 13, 500, onPress)
}

func cardBox(children ...core.Node) core.Node {
	return core.View{
		Style: core.Style{
			Width:        core.Pct(100),
			Background:   colSurface,
			BorderWidth:  1,
			BorderColor:  colCardBorder,
			CornerRadius: 12,
			Overflow:     core.Hidden,
			Transition:   trTheme,
		},
		Children: children,
	}
}

func textInputField(testID string, value func() string, placeholder string, mono bool, onChange func(string)) core.Node {
	st := core.Style{
		Height:       core.Pt(36),
		Background:   colField,
		Color:        colText,
		BorderWidth:  1,
		BorderColor:  colFieldRim,
		CornerRadius: 8,
		Padding:      core.Symmetric(0, 12),
		FontSize:     13,
		Transition:   trFast,
		Hover:        &core.Style{BorderColor: colHoverCardRim},
		Focus:        &core.Style{BorderColor: colAccent},
	}
	if mono {
		st.FontFamily = monoFont
	}
	return ui.Input{
		TestID:      testID,
		Value:       value,
		Placeholder: placeholder,
		Style:       st,
		OnChange:    onChange,
	}
}
