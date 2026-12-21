package audio

import (
	"context"
	"fmt"
	"os"

	"github.com/kumahooks/wiretag"
)

// Metatags maps uppercase taglib property names to their values.
type Metatags map[string][]string

// Clone returns a copy of the map and its value slices.
func (metatags Metatags) Clone() Metatags {
	metatagsCopy := make(Metatags, len(metatags))
	for property, values := range metatags {
		metatagsCopy[property] = append([]string(nil), values...)
	}

	return metatagsCopy
}

// LoadMetatags opens the file at filePath and returns its string properties.
func LoadMetatags(ctx context.Context, filePath string) (Metatags, error) {
	if err := ctx.Err(); err != nil {
		return nil, fmt.Errorf("[audio:LoadMetatags] context: %w", err)
	}

	file, err := wiretag.Open(filePath)
	if err != nil {
		return nil, fmt.Errorf("[audio:LoadMetatags] open %q: %w", filePath, err)
	}
	defer file.Close()

	properties, err := file.Properties()
	if err != nil {
		return nil, fmt.Errorf("[audio:LoadMetatags] read properties of %q: %w", filePath, err)
	}

	return properties, nil
}

// SaveMetatags applies property changes to the file at filePath, saves it, and returns the file's metatags and refreshed
// library entry. A nil or empty value list removes the property.
func SaveMetatags(
	ctx context.Context,
	filePath string,
	changes Metatags,
) (Metatags, *AudioFile, error) {
	if err := ctx.Err(); err != nil {
		return nil, nil, fmt.Errorf("[audio:SaveMetatags] context: %w", err)
	}

	file, err := wiretag.Open(filePath)
	if err != nil {
		return nil, nil, fmt.Errorf("[audio:SaveMetatags] open %q: %w", filePath, err)
	}
	defer file.Close()

	for propertyKey, propertyValues := range changes {
		if err = ctx.Err(); err != nil {
			return nil, nil, fmt.Errorf("[audio:SaveMetatags] context: %w", err)
		}

		if err = file.RemoveProperty(propertyKey); err != nil {
			return nil, nil, fmt.Errorf("[audio:SaveMetatags] clear %q: %w", propertyKey, err)
		}

		for _, propertyValue := range propertyValues {
			if err = file.AppendProperty(propertyKey, propertyValue); err != nil {
				return nil, nil, fmt.Errorf("[audio:SaveMetatags] write %q: %w", propertyKey, err)
			}
		}
	}

	properties, err := file.Properties()
	if err != nil {
		return nil, nil, fmt.Errorf("[audio:SaveMetatags] read properties of %q: %w", filePath, err)
	}

	fileInfo, err := os.Stat(filePath)
	if err != nil {
		return nil, nil, fmt.Errorf("[audio:SaveMetatags] stat %q: %w", filePath, err)
	}

	audioFile := &AudioFile{Path: filePath, SizeBytes: fileInfo.Size()}
	setAudioFileTags(audioFile, file)

	if err = file.Save(); err != nil {
		return nil, nil, fmt.Errorf("[audio:SaveMetatags] save %q: %w", filePath, err)
	}

	if savedFileInfo, savedStatErr := os.Stat(filePath); savedStatErr == nil {
		audioFile.SizeBytes = savedFileInfo.Size()
	}

	return properties, audioFile, nil
}
