package palette

type Swatch struct {
	Name  string
	Hex   string
	Light string
	Dark  bool
}

var swatches = map[string]Swatch{
	"command":    {Name: "blue", Hex: "#2563EB", Light: "#DBEAFE", Dark: true},
	"event":      {Name: "orange", Hex: "#EA580C", Light: "#FFEDD5", Dark: true},
	"query":      {Name: "green", Hex: "#16A34A", Light: "#DCFCE7", Dark: true},
	"aggregate":  {Name: "indigo", Hex: "#4F46E5", Light: "#E0E7FF", Dark: true},
	"saga":       {Name: "violet", Hex: "#7C3AED", Light: "#EDE9FE", Dark: true},
	"policy":     {Name: "teal", Hex: "#0D9488", Light: "#CCFBF1", Dark: true},
	"projection": {Name: "emerald", Hex: "#059669", Light: "#D1FAE5", Dark: true},
	"gateway":    {Name: "yellow", Hex: "#CA8A04", Light: "#FEF9C3", Dark: false},
	"external":   {Name: "gray", Hex: "#4B5563", Light: "#F3F4F6", Dark: true},
	"flow":       {Name: "pink", Hex: "#DB2777", Light: "#FCE7F3", Dark: true},
	"state":      {Name: "purple", Hex: "#9333EA", Light: "#F3E8FF", Dark: true},
	"context":    {Name: "sky", Hex: "#0284C7", Light: "#E0F2FE", Dark: true},
	"team":       {Name: "slate", Hex: "#475569", Light: "#F1F5F9", Dark: true},
}

var teamSwatches = []Swatch{
	{Name: "rose", Hex: "#E11D48", Light: "#FFE4E6", Dark: true},
	{Name: "amber", Hex: "#D97706", Light: "#FEF3C7", Dark: true},
	{Name: "lime", Hex: "#65A30D", Light: "#ECFCCB", Dark: false},
	{Name: "cyan", Hex: "#0891B2", Light: "#CFFAFE", Dark: true},
	{Name: "fuchsia", Hex: "#C026D3", Light: "#FAE8FF", Dark: true},
	{Name: "red", Hex: "#DC2626", Light: "#FEE2E2", Dark: true},
	{Name: "emerald", Hex: "#059669", Light: "#D1FAE5", Dark: true},
	{Name: "blue", Hex: "#2563EB", Light: "#DBEAFE", Dark: true},
}

func Of(kind string) Swatch {
	if swatch, ok := swatches[kind]; ok {
		return swatch
	}

	return swatches["external"]
}

func Kinds() []string {
	return []string{
		"command", "event", "query", "aggregate", "saga", "policy", "projection", "gateway", "external", "flow", "state",
	}
}

func Team(index int) Swatch {
	return teamSwatches[index%len(teamSwatches)]
}
