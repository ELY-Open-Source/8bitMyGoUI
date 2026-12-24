package gallery

import (
	"slices"

	s "github.com/egoist/mygo/style"
	"github.com/egoist/mygo/ui"

	"github.com/ELY-Open-Source/8bitMyGoUI/diagram"
	"github.com/ELY-Open-Source/8bitMyGoUI/input"
	"github.com/ELY-Open-Source/8bitMyGoUI/pixel"
)

var diagramEntries = []Entry{
	{501, "Mermaid", "Mermaid 图", "diagram", "Mermaid source on the dot grid: a quest as a flowchart, a trade, a bag.", demoMermaid},
}

// mermaidSamples are a hero's day in Mermaid.
var mermaidSamples = []struct{ id, name, source string }{
	{"quest", "QUEST", "flowchart TD\n  Inn[Rest at the inn] --> Gate{Gate open?}\n  Gate -- no --> Key[Find the key]\n  Key --> Gate\n" +
		"  Gate -- yes --> Boss([Fight the boss])\n  style Boss fill:#c73a3a,stroke:#33283a,color:#fff"},
	{"trade", "TRADE", "sequenceDiagram\n  participant Hero\n  participant Shop\n  Hero->>Shop: 3 potions\n  Shop-->>Hero: 45 gold\n  Hero->>Shop: Pay 45\n  Shop-->>Hero: Thanks"},
	{"bag", "BAG", "pie title Bag by weight\n  \"Potions\" : 12\n  \"Armor\" : 30\n  \"Loot\" : 18"},
}

func demoMermaid(log func(string)) {
	k := pixel.K()
	options := make([]input.Option, len(mermaidSamples))
	for i, m := range mermaidSamples {
		options[i] = input.Option{ID: m.id, Label: m.name}
	}
	at := ui.NewSignal(mermaidSamples[0].id)
	ui.Column().Style(s.Gap(k.D(8))).Children(func() {
		input.Segmented("Diagram", options, at).OnChange(func() {
			i := slices.IndexFunc(options, func(o input.Option) bool { return o.ID == at.Peek() })
			log("drew " + options[i].Label)
		})
		pixel.DynamicOn(at.Get, func(id string) {
			for _, m := range mermaidSamples {
				if m.id == id {
					diagram.Mermaid(m.source, diagram.MermaidOptions{Label: m.name})
				}
			}
		})
	})
}
