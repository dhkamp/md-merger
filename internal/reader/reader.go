package reader

import (
	"os"
	"path/filepath"
	"slices"
)

func ReadFile(path string) ([]byte, error) {
	content, err := os.ReadFile(path)
	if err != nil {
		return nil, err
	}
	return content, nil
}

func ReadDir(path string, extensions []string) ([]byte, error) {
	var content []byte

	err := filepath.Walk(path, func(item_path string, info os.FileInfo, file_err error) error {
		// Skip if the path is the folder to get items from or if the extension does not match the allowed extensions
		if item_path == path || !slices.Contains(extensions, filepath.Ext(item_path)) {
			return nil
		}
		if file_err != nil {
			return file_err
		}

		if info.IsDir() {
			file_contents, read_err := ReadDir(item_path, extensions)
			if read_err == nil {
				content = append(content, file_contents...)
			}
		} else {
			file_contents, read_err := ReadFile(item_path)
			if read_err == nil {
				content = append(content, file_contents...)
			}
		}

		return nil
	})

	if err != nil {
		return nil, err
	} else {
		return content, nil
	}

}
