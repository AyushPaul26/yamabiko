// Brand draws docs/assets. A drawing is a calculation, so that changing it is a change like any other.
//
//	go run ./tools/brand
package main

import (
	"fmt"
	"log"
	"os"
	"path/filepath"
	"strings"
)

const (
	vermilion = "#E8452C"
	ink       = "#0A0A0B"
	light     = "#ECEDEF"
	dark      = "#15171B"
)

// yamabiko is a mountain with two peaks, and an animal with two ears. The red is its mouth, and around it
// goes the echo. What is cut out shows the background, so it works on any colour. It fits in 512 by 512.
func yamabiko(colour string) string {
	return fmt.Sprintf(`<mask id="m"><rect width="512" height="512" fill="#fff"/>`+
		`<g fill="none" stroke="#000" stroke-width="20" stroke-linecap="round">`+
		`<path d="M178 352a78 78 0 0 1 156 0"/><path d="M134 352a122 122 0 0 1 244 0"/></g>`+
		`<circle cx="164" cy="196" r="15"/><circle cx="348" cy="196" r="15"/></mask>`+
		`<path mask="url(#m)" fill="%[1]s" d="M150 68C171 68 184 86 196 110L208 134C216 150 236 154 256 154S296 150 304 134L316 110C328 86 341 68 362 68C386 68 398 92 406 118L468 368C480 418 456 444 410 444H102C56 444 32 418 44 368L106 118C114 92 126 68 150 68Z"/>`+
		`<circle cx="256" cy="352" r="38" fill="%[2]s"/>`, colour, vermilion)
}

// name is "yamabiko", drawn with one line that is as thick everywhere, and how wide it is. The letters
// stand on 100.
func name(colour string) (string, int) {
	at := 0
	var lines, dots []string
	letter := func(width int, d string) {
		lines = append(lines, fmt.Sprintf(`<path transform="translate(%d)" d="%s"/>`, at, d))
		at += width + 42
	}
	const a = "M76 100V38a38 38 0 0 0-76 0V62a38 38 0 0 0 76 0"
	letter(76, "M0 0V62a38 38 0 0 0 76 0V0M76 62V98a38 38 0 0 1-38 38H26") // y
	letter(76, a)
	letter(112, "M0 100V28a28 28 0 0 1 56 0V100M56 28a28 28 0 0 1 56 0V100") // m
	letter(76, a)
	letter(76, "M0-40V100M0 38a38 38 0 0 1 76 0V62a38 38 0 0 1-76 0") // b
	dots = append(dots, fmt.Sprintf(`<circle cx="%d" cy="-34" r="11"/>`, at))
	letter(0, "M0 0V100")                                     // i
	letter(62, "M0-40V100M58 0L0 60M22 38L62 100")            // k
	letter(76, "M0 38a38 38 0 0 1 76 0V62a38 38 0 0 1-76 0Z") // o
	return fmt.Sprintf(`<g fill="none" stroke="%[1]s" stroke-width="15" stroke-linecap="round" stroke-linejoin="round">%[2]s</g><g fill="%[1]s">%[3]s</g>`,
		colour, strings.Join(lines, ""), strings.Join(dots, "")), at - 42
}

func svg(width, height int, label, inside string) string {
	return fmt.Sprintf(`<svg xmlns="http://www.w3.org/2000/svg" viewBox="0 0 %d %d" width="%d" height="%d" role="img" aria-label="%s">%s</svg>`,
		width, height, width, height, label, inside)
}

const about = "yamabiko: a mountain with two ears, two eyes and an open mouth, and the name"

func drawings() map[string]string {
	logo := func(colour string) string {
		word, wide := name(colour)
		// The creature starts 26 from the left, so the name ends 26 from the right.
		return svg(286+wide*72/100+5+26, 240, about, `<g transform="translate(4 -8) scale(.5)">`+yamabiko(colour)+`</g><g transform="translate(286 92) scale(.72)">`+word+`</g>`)
	}
	word, _ := name(light)
	return map[string]string{
		"logo-light.svg": logo(dark),
		"logo-dark.svg":  logo(light),
		"icon.svg": svg(512, 512, "yamabiko", `<rect width="512" height="512" fill="`+ink+`"/><g transform="translate(66 66) scale(.742)">`+
			yamabiko(light)+`</g>`),
		// macOS leaves a margin around an icon, and does not cut its corners.
		"app.svg": svg(1024, 1024, "yamabiko", `<rect x="100" y="100" width="824" height="824" rx="186" fill="`+ink+`"/><g transform="translate(214 212) scale(1.164)">`+
			yamabiko(light)+`</g>`),
		"social.svg": svg(1280, 640, "yamabiko. Connect to any MCP server. Call it. See every word.", `<rect width="1280" height="640" fill="`+ink+`"/>`+
			`<g transform="translate(150 150) scale(.5)">`+yamabiko(light)+`</g><g transform="translate(440 252) scale(.82)">`+word+`</g>`+
			`<text x="150" y="492" fill="`+light+`" font-family="Geist, system-ui, sans-serif" font-size="42">Connect to any MCP server. Call it. See every word.</text>`),
	}
}

func main() {
	log.SetFlags(0)
	dir := filepath.Join("docs", "assets")
	if err := os.MkdirAll(dir, 0o750); err != nil {
		log.Fatal(err)
	}
	for file, drawing := range drawings() {
		if err := os.WriteFile(filepath.Join(dir, file), []byte(drawing+"\n"), 0o600); err != nil {
			log.Fatal(err)
		}
	}
}
