package audio

import (
	"context"
	"fmt"
	"os"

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

// SaveFileMetatags applies property changes to the file at filePath, saves it, and returns the file's metatags and refreshed
// library entry. A nil or empty value list removes the property.
func SaveFileMetatags(
	ctx context.Context,
	filePath string,
	changes FileMetatags,
) (FileMetatags, *AudioFile, error) {
	if err := ctx.Err(); err != nil {
		return nil, nil, fmt.Errorf("[audio:SaveFileMetatags] context: %w", err)
	}

	file, err := wiretag.Open(filePath)
	if err != nil {
		return nil, nil, fmt.Errorf("[audio:SaveFileMetatags] open %q: %w", filePath, err)
	}
	defer file.Close()

	for propertyKey, propertyValues := range changes {
		if err = ctx.Err(); err != nil {
			return nil, nil, fmt.Errorf("[audio:SaveFileMetatags] context: %w", err)
		}

		if err = file.RemoveProperty(propertyKey); err != nil {
			return nil, nil, fmt.Errorf("[audio:SaveFileMetatags] clear %q: %w", propertyKey, err)
		}

		for _, propertyValue := range propertyValues {
			if err = file.AppendProperty(propertyKey, propertyValue); err != nil {
				return nil, nil, fmt.Errorf("[audio:SaveFileMetatags] write %q: %w", propertyKey, err)
			}
		}
	}

	properties, err := file.Properties()
	if err != nil {
		return nil, nil, fmt.Errorf("[audio:SaveFileMetatags] read properties of %q: %w", filePath, err)
	}

	fileInfo, err := os.Stat(filePath)
	if err != nil {
		return nil, nil, fmt.Errorf("[audio:SaveFileMetatags] stat %q: %w", filePath, err)
	}

	audioFile := &AudioFile{Path: filePath, SizeBytes: fileInfo.Size()}
	setAudioFileTags(audioFile, file)

	if err = file.Save(); err != nil {
		return nil, nil, fmt.Errorf("[audio:SaveFileMetatags] save %q: %w", filePath, err)
	}

	if savedFileInfo, savedStatErr := os.Stat(filePath); savedStatErr == nil {
		audioFile.SizeBytes = savedFileInfo.Size()
	}

	return properties, audioFile, nil
}
