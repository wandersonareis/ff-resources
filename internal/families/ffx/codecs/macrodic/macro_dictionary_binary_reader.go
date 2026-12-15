package macrodic

// MapStrings parses a single chunk of binary data into an array of MacroString.
// It resolves the chunk through the container FileAt boundary scan and converts
// the file segments.
func (c *MacroDictionaryBinaryFile) MapStrings(chunkIndex int) []*MacroString {
	f, err := c.FileAt(chunkIndex)
	if err != nil || len(f.Segments) == 0 {
		return nil
	}
	return f.ToMacroStrings()
}

// MapAllStrings maps all chunks in the container to their respective MacroString arrays.
// Returns a 2D slice where each row corresponds to a chunk's strings.
func (c *MacroDictionaryBinaryFile) MapAllStrings() [][]*MacroString {
	if c.Bytes == nil || len(c.ChunkOffsets) == 0 {
		return nil
	}
	result := make([][]*MacroString, len(c.ChunkOffsets))
	for i := range c.ChunkOffsets {
		result[i] = c.MapStrings(i)
	}
	return result
}
