package notices

import (
	"fmt"
	"strings"
)

// SourceOffer is the written offer that goes with every list that links a
// component's source. The links satisfy GPLv3 and LGPLv3 §6(d) on their
// own; the offer covers anyone who receives Recall when a link has gone
// stale.
const SourceOffer = "Components with a Source link are licensed under terms, such as the " +
	"GNU GPL or LGPL, that entitle you to their complete corresponding source code. " +
	"Each link points to the source of the exact version Recall ships. For at least " +
	"three years after the last Recall release that ships a component, its maintainers " +
	"will also provide that source on request, at no charge beyond the cost of " +
	"providing it: open an issue at https://github.com/sound-barrier/recall/issues."

// HasSource reports whether any component links its source, which is when
// SourceOffer applies.
func HasSource(comps []Component) bool {
	for _, c := range comps {
		if c.Source != "" {
			return true
		}
	}
	return false
}

// RenderText lays the components out as a plain-text notices file, the form
// the installer puts beside the exe.
func RenderText(comps []Component) string {
	var b strings.Builder
	b.WriteString("Third-party software notices for Recall\n\n")
	b.WriteString("Recall includes the third-party components listed below. Each is\n")
	b.WriteString("distributed under its own license, reproduced here in full.\n")
	if HasSource(comps) {
		fmt.Fprintf(&b, "\n%s\n", SourceOffer)
	}
	for _, c := range comps {
		rule := strings.Repeat("=", 72)
		fmt.Fprintf(&b, "\n%s\n%s %s\nLicense: %s\n", rule, c.Name, c.Version, c.License)
		if c.Source != "" {
			fmt.Fprintf(&b, "Source: %s\n", c.Source)
		}
		b.WriteString(rule + "\n")
		for _, t := range c.Texts {
			fmt.Fprintf(&b, "\n--- %s ---\n\n%s\n", t.File, strings.TrimRight(t.Body, "\n"))
		}
	}
	return b.String()
}
