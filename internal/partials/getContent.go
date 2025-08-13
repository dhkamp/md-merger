package partials

import (
	"fmt"
	"path"
	"regexp"
	"slices"
	"strings"

	"github.com/dhkamp/md-merger/internal/reader"
)

var (
	relativeLinksRx *regexp.Regexp = regexp.MustCompile(`\[([^\]]*?)\]\(([^)]+?)\)`)
)

func GetContent(partials []string, baseDir string) map[string]string {
	var content []byte
	var readErr error

	partialContents := make(map[string]string)

	for i := range len(partials) {
		partial := partials[i]

		if strings.Contains(partial, "*") {
			content, readErr = reader.ReadDir(path.Join(baseDir, strings.Replace(partial, "*", "", -1)), []string{".md", ".txt"})
		} else {
			content, readErr = reader.ReadFile(path.Join(baseDir, partial))
		}

		if readErr != nil {
			// TODO: handle
			fmt.Println(readErr)
		} else {
			mdcontent := updateRelativeLinks(string(content), path.Dir(partial))
			partialContents[partial] = mdcontent
		}

	}

	return partialContents
}

func updateRelativeLinks(content string, baseDir string) string {
	var replaced []string
	newContent := content
	matches := relativeLinksRx.FindAllStringSubmatch(content, -1)

	for _, match := range matches {
		if len(match) >= 3 && !slices.Contains(replaced, match[2]) {
			newContent = strings.ReplaceAll(newContent, match[2], path.Join(baseDir, match[2]))
			replaced = append(replaced, match[2])
		}
	}

	return newContent
}
