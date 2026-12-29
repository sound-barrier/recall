package notices

import (
	"fmt"
	"strings"
)

// RenderText lays the components out as a plain-text notices file, the form
// the installer puts beside the exe.
func RenderText(comps []Component) string {
	var b strings.Builder
	b.WriteString("Third-party software notices for Recall\n\n")
	b.WriteString("Recall includes the third-party components listed below. Each is\n")
	b.WriteString("distributed under its own license, reproduced here in full.\n")
	for _, c := range comps {
		rule := strings.Repeat("=", 72)
		fmt.Fprintf(&b, "\n%s\n%s %s\nLicense: %s\n%s\n", rule, c.Name, c.Version, c.License, rule)
		for _, t := range c.Texts {
			fmt.Fprintf(&b, "\n--- %s ---\n\n%s\n", t.File, strings.TrimRight(t.Body, "\n"))
		}
	}
	return b.String()
}
