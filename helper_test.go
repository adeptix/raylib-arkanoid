package main_test

import (
	"fmt"
	"log"
	"regexp"
	"strings"
	"testing"
	"unicode"
)

func TestConvertCssPalette(t *testing.T) {
	cssText := "--ink-black: #001219ff;\n--dark-teal: #005f73ff;\n--dark-cyan: #0a9396ff;\n--pearl-aqua: #94d2bdff;\n--vanilla-custard: #e9d8a6ff;\n--golden-orange: #ee9b00ff;\n--burnt-caramel: #ca6702ff;\n--rusty-spice: #bb3e03ff;\n--oxidized-iron: #ae2012ff;\n--brown-red: #9b2226ff;"

	re := regexp.MustCompile(`--(?P<name>[^:]+):.*#(?P<hex>[^;]+);`)

	matches := re.FindAllStringSubmatch(cssText, -1)

	for _, match := range matches {
		name := match[1]
		hex := match[2]

		newName := strings.Builder{}
		newName.WriteString("color")

		for _, namePart := range strings.Split(name, "-") {
			for i, ch := range namePart {
				if i == 0 {
					newName.WriteRune(unicode.ToUpper(ch))
				} else {
					newName.WriteRune(ch)
				}
			}
		}

		if len(hex) == 6 {
			hex += "ff"
		} else if len(hex) != 8 {
			log.Printf("wrong hex: %s\n\n", hex)
			continue
		}

		fmt.Printf("%s = rl.GetColor(0x%s)\n", newName.String(), hex)
	}
}
