package browser

import "charm.land/lipgloss/v2"

type palette struct {
	name, foreground, background string
	accent, label, border        string
	good, warning, bad           string
}

var themes = []palette{
	{
		name: "Terminal", accent: "6", label: "5", border: "4",
		good: "2", warning: "3", bad: "1",
	},
	{
		name: "Midnight", foreground: "#cdd6f4", background: "#181825",
		accent: "#89b4fa", label: "#cba6f7", border: "#626d92",
		good: "#a6e3a1", warning: "#f9e2af", bad: "#f38ba8",
	},
	{
		name: "Nord", foreground: "#eceff4", background: "#2e3440",
		accent: "#88c0d0", label: "#b48ead", border: "#697c97",
		good: "#a3be8c", warning: "#ebcb8b", bad: "#ef9a9a",
	},
	{
		name: "Solarized Light", foreground: "#43585f", background: "#fdf6e3",
		accent: "#005f87", label: "#6554a0", border: "#82938c",
		good: "#526800", warning: "#895d00", bad: "#ac322f",
	},
	{
		name: "High Contrast", foreground: "#ffffff", background: "#000000",
		accent: "#ffff00", label: "#00ffff", border: "#ffffff",
		good: "#70ff70", warning: "#ffcc55", bad: "#ff8888",
	},
}

func tinted(s, color string) string {
	return lipgloss.NewStyle().Foreground(lipgloss.Color(color)).Render(s)
}

func (p palette) status(s, raw string) string {
	switch raw {
	case "1":
		return tinted(s, p.good)
	case "0":
		return tinted(s, p.bad)
	default:
		return s
	}
}
