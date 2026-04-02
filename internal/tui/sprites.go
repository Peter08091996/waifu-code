package tui

import (
	"math/rand"

	"github.com/charmbracelet/lipgloss"
	"github.com/Peter08091996/waifu-code/internal/config"
)

func c(color, s string) string {
	return lipgloss.NewStyle().Foreground(lipgloss.Color(color)).Render(s)
}
func cb(color, s string) string {
	return lipgloss.NewStyle().Foreground(lipgloss.Color(color)).Bold(true).Render(s)
}

// ── 纯爱模式立绘 ──────────────────────────────────────────────────────────────

var pureLoveSprites = []func() string{

	// 纯爱 A — 温柔微笑
	func() string {
		return "" +
			c("#F5A0C0", "  ·˚₊· ͟͟͞͞") + cb("#FF85A1", "♡") + c("#F5A0C0", " ·₊˚·  ") + "\n" +
			"                       \n" +
			"  " + cb("#FFD8B1", "  ╭") + cb("#D0D0D8", "─────") + cb("#FFD8B1", "╮  ") + "\n" +
			"  " + cb("#FFD8B1", "  │") + cb("#B48EE8", "◕") + c("#FFD8B1", " ‿ ") + cb("#B48EE8", "◕") + cb("#FFD8B1", "│  ") + "\n" +
			"  " + cb("#FFD8B1", "  │") + c("#FFB0C0", " ╰ω╯ ") + cb("#FFD8B1", "│  ") + "\n" +
			"  " + cb("#FFD8B1", "  ╰") + cb("#D0D0D8", "─────") + cb("#FFD8B1", "╯  ") + "\n" +
			c("#FF85A1", "  ～(꒪◡꒪)～") + "\n" +
			c("#FFB0C0", "   ♡  ") + cb("#FF85A1", "◡") + c("#FFB0C0", "  ♡   ") + "\n"
	},

	// 纯爱 B — 害羞捂脸
	func() string {
		return "" +
			c("#F5A0C0", "  ") + cb("#FF85A1", "˚｡") + c("#FFD700", "⋆｡") + cb("#FF85A1", "°✩") + c("#F5A0C0", "  ") + "\n" +
			"                       \n" +
			"  " + c("#F5A0C0", " (") + cb("#FFB0C0", "///") + c("#B48EE8", "◕") + c("#FFD8B1", "ω") + cb("#B48EE8", "◕") + cb("#FFB0C0", "///") + c("#F5A0C0", ") ") + "\n" +
			"  " + c("#FFD8B1", "  ") + cb("#FF85A1", "⊂") + c("#FF85A1", "( ") + cb("#FFB0C0", "♡") + c("#FF85A1", " )") + cb("#FF85A1", "⊃") + "\n" +
			"  " + c("#F5A0C0", "   ") + c("#FFD700", "✦") + c("#F5A0C0", " ω ") + c("#FFD700", "✦") + c("#F5A0C0", "   ") + "\n" +
			c("#FFB0C0", "  ～だ、だって…  ") + "\n" +
			c("#FF85A1", "  ♡ ") + cb("#F5A0C0", "⌒ω⌒") + c("#FF85A1", " ♡  ") + "\n" +
			"                       \n"
	},

	// 纯爱 C — 开心跳跃
	func() string {
		return "" +
			c("#F5A0C0", "  ") + cb("#FF85A1", "♡") + c("#FFB0C0", " ") + cb("#FF85A1", "♡") + c("#FFB0C0", " ") + cb("#FF85A1", "♡") + c("#F5A0C0", "    ") + "\n" +
			"  " + c("#FFD8B1", "(") + c("#B48EE8", "✿") + c("#FFD8B1", "◕") + c("#FF85A1", "ᴗ") + c("#FFD8B1", "◕") + c("#B48EE8", "✿") + c("#FFD8B1", ")") + c("#FF85A1", "ﾉ") + "\n" +
			"  " + c("#FF85A1", " /") + c("#D0D0D8", "━━━") + c("#FF85A1", "\\  ") + "\n" +
			"  " + c("#FF85A1", " |") + cb("#FFB0C0", " ♥ ") + c("#FF85A1", "|  ") + "\n" +
			"  " + c("#FF85A1", " ∪") + c("#D0D0D8", "─ ─") + c("#FF85A1", "∪  ") + "\n" +
			c("#F5A0C0", "  ･:*:･ﾟ✧") + "\n" +
			c("#FFB0C0", "  ♡(◡‿◡✿)") + "\n" +
			"                       \n"
	},
}

// ── NTR模式立绘 ───────────────────────────────────────────────────────────────

var ntrSprites = []func() string{

	// NTR A — 傲娇冷眼
	func() string {
		return "" +
			c("#22D3EE", "  ") + cb("#CC2244", "★") + c("#22D3EE", " ") + cb("#CC2244", "★") + c("#22D3EE", " ") + cb("#CC2244", "★") + c("#22D3EE", "    ") + "\n" +
			"                       \n" +
			"  " + c("#D0D0D8", " ╭") + c("#FFD700", "○") + c("#D0D0D8", "─────") + c("#FFD700", "○") + c("#D0D0D8", "╮ ") + "\n" +
			"  " + c("#D0D0D8", " │") + c("#22D3EE", " ─") + c("#FFD8B1", "ω") + c("#22D3EE", "─ ") + c("#D0D0D8", "│ ") + "\n" +
			"  " + c("#D0D0D8", " │") + cb("#FFB0C0", "  ‿  ") + c("#D0D0D8", "│ ") + "\n" +
			"  " + c("#D0D0D8", " ╰") + c("#FFD700", "○") + c("#D0D0D8", "─────") + c("#FFD700", "○") + c("#D0D0D8", "╯ ") + "\n" +
			c("#22D3EE", "  (｀◕ω◕´)") + cb("#CC2244", "ψ") + "\n" +
			c("#D0D0D8", "  ふん、別に…") + "\n" +
			"                       \n"
	},

	// NTR B — 得意挑衅
	func() string {
		return "" +
			cb("#CC2244", "  ") + c("#FFD700", "✦") + cb("#CC2244", " ") + c("#FFD700", "✦") + cb("#CC2244", " ") + c("#FFD700", "✦") + cb("#CC2244", "    ") + "\n" +
			"                       \n" +
			"  " + c("#FFD8B1", "(") + c("#22D3EE", "≧") + c("#FFD8B1", "▽") + c("#22D3EE", "≦") + c("#FFD8B1", ")") + c("#CC2244", "ψ") + c("#FFD700", " ☆") + "\n" +
			"  " + c("#CC2244", " ╱|、  ") + "\n" +
			"  " + c("#CC2244", "(˚ˎ 。7 ") + "\n" +
			"  " + c("#CC2244", " |、˜〵  ") + "\n" +
			"  " + c("#CC2244", " じしˍ,)ノ") + "\n" +
			cb("#CC2244", "  どうせ負けるよ") + "\n" +
			"                       \n"
	},

	// NTR C — 傲娇爆发 (///)
	func() string {
		return "" +
			cb("#CC2244", "  ///") + c("#FFD700", " !! ") + cb("#CC2244", "///") + "  \n" +
			"                       \n" +
			"  " + cb("#FFB0C0", "  (") + cb("#CC2244", "///") + c("#22D3EE", "≧") + c("#FFD8B1", "Д") + c("#22D3EE", "≦") + cb("#CC2244", "///") + cb("#FFB0C0", ")") + "\n" +
			"  " + c("#CC2244", "  ⊂") + c("#FFD8B1", "( ") + cb("#FFD700", "★") + c("#FFD8B1", " )") + c("#CC2244", "⊃") + "\n" +
			"  " + c("#CC2244", "   し ") + c("#D0D0D8", "─ ─") + c("#CC2244", "J  ") + "\n" +
			cb("#CC2244", "  うるさいっ！！") + "\n" +
			c("#FFD700", "  ⊹ ˚. ᵎᵎ ˚ ⊹ ") + "\n" +
			"                       \n"
	},
}

// ── Public selector ───────────────────────────────────────────────────────────

func SelectSprite(mode config.WaifuMode) string {
	switch mode {
	case config.ModeNTR:
		return ntrSprites[rand.Intn(len(ntrSprites))]()
	default:
		return pureLoveSprites[rand.Intn(len(pureLoveSprites))]()
	}
}
