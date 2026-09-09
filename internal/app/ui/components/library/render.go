package library

func (model *Model) Render(windowWidth int, windowHeight int) string {
	renderedLibrary := ""

	for artist := range model.library.ByArtist {
		renderedLibrary += artist + "\n"
	}

	return model.style.header.Render(renderedLibrary)
}
