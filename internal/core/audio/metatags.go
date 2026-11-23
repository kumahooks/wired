package audio

import (
	"context"
	"fmt"

	"github.com/kumahooks/wiretag"
)

// FileMetatags maps uppercase taglib property names to their values.
type FileMetatags map[string][]string

// LoadFileMetatags opens the file at filePath and returns its string properties.
func LoadFileMetatags(ctx context.Context, filePath string) (FileMetatags, error) {
	if err := ctx.Err(); err != nil {
		return nil, fmt.Errorf("[audio:LoadFileMetatags] context: %w", err)
	}

	file, err := wiretag.Open(filePath)
	if err != nil {
		return nil, fmt.Errorf("[audio:LoadFileMetatags] open %q: %w", filePath, err)
	}
	defer file.Close()

	properties, err := file.Properties()
	if err != nil {
		return nil, fmt.Errorf("[audio:LoadFileMetatags] read properties of %q: %w", filePath, err)
	}

	return properties, nil
}
