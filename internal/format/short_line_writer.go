// Port of short/line_writer.dart.
package format

import "strings"

// LineWriter, given a series of chunks, splits them into lines and writes the result to
// a buffer.
type LineWriter struct {
	buffer []byte

	chunks []*Chunk

	lineEnding string

	// pageWidth is the number of characters allowed in a single line.
	pageWidth int

	// blockIndentation is the number of characters of additional indentation to apply to
	// each line when formatting a block.
	blockIndentation int

	// selectionStart and selectionEnd are the offsets where the selection starts and ends
	// in the formatted code, or -1.
	selectionStart, selectionEnd int
}

// NewLineWriter creates a line writer for chunks.
func NewLineWriter(pageWidth int, lineEnding string, chunks []*Chunk, blockIndentation int) *LineWriter {
	return &LineWriter{
		chunks: chunks, lineEnding: lineEnding, pageWidth: pageWidth, blockIndentation: blockIndentation,
		selectionStart: -1, selectionEnd: -1,
	}
}

// formatResult is the result of formatting a series of chunks.
type formatResult struct {
	// text is the resulting formatted text, including newlines and leading whitespace to
	// reach the proper column.
	text string

	// cost is the numeric cost of the chosen solution.
	cost int

	// selectionStart and selectionEnd are where the selection starts and ends in text, or
	// -1.
	selectionStart, selectionEnd int
}

// blockResult is a formatResult of a block for one starting column.
type blockResult struct {
	column int
	formatResult
}

// length is the number of UTF-16 code units that have been written to the output.
func (w *LineWriter) length() int { return Length16(string(w.buffer)) }

// formatBlock gets the results of formatting the child block of chunk at starting
// column. The results are kept on the chunk, which stands in for the block cache.
//
// The column is the column for the delimiters. The contents of the block are always
// implicitly one level deeper than that.
func (w *LineWriter) formatBlock(chunk *Chunk, column int) formatResult {
	for i := range chunk.formatted {
		if chunk.formatted[i].column == column {
			return chunk.formatted[i].formatResult
		}
	}

	writer := NewLineWriter(w.pageWidth, w.lineEnding, chunk.children, column)
	result := writer.writeLines(false)
	chunk.formatted = append(chunk.formatted, blockResult{column, result})
	return result
}

// writeLines takes all of the chunks and divides them into sublists and line splits
// each list.
func (w *LineWriter) writeLines(isCompilationUnit bool) formatResult {
	// Now that we know what hard splits there will be, break the chunks into
	// independently splittable lines.
	totalCost := 0
	start := 0

	for i, chunk := range w.chunks {
		if !chunk.canDivide {
			continue
		}

		totalCost += w.completeLine(start, i)
		start = i
	}

	if start < len(w.chunks) {
		totalCost += w.completeLine(start, len(w.chunks))
	}

	// Be a good citizen, end with a newline.
	if isCompilationUnit {
		w.buffer = append(w.buffer, w.lineEnding...)
	}

	return formatResult{string(w.buffer), totalCost, w.selectionStart, w.selectionEnd}
}

// completeLine runs the LineSplitter on the chunks from start to end and writes them.
func (w *LineWriter) completeLine(start, end int) int {
	chunks := w.chunks[start:end]

	// Run the line splitter.
	splitter := NewLineSplitter(w, chunks, w.blockIndentation)
	splits := splitter.apply()

	// Write each chunk with the appropriate splits between them.
	for i, chunk := range chunks {
		// Write the block chunk's children first.
		if chunk.isBlock {
			if !splits.shouldSplitAt(i) {
				// This block didn't split (which implies none of the child blocks
				// of that block split either, recursively), so write them all inline.
				w.writeChunksUnsplit(chunk)
			} else {
				w.buffer = append(w.buffer, w.lineEnding...)

				// Include the formatted block contents.
				block := w.formatBlock(chunk, splits.getColumn(i))

				// If this block contains one of the selection markers, tell the
				// writer where it ended up in the final output.
				if block.selectionStart >= 0 {
					w.selectionStart = w.length() + block.selectionStart
				}
				if block.selectionEnd >= 0 {
					w.selectionEnd = w.length() + block.selectionEnd
				}

				w.buffer = append(w.buffer, block.text...)
			}
		}

		if splits.shouldSplitAt(i) {
			// Don't write an initial single newline at the beginning of the output.
			// If this is for a block, then the newline will be written before
			// writing the block. If it's the top level output, then it shouldn't
			// have an extra leading newline.
			if len(w.buffer) != 0 {
				w.buffer = append(w.buffer, w.lineEnding...)
				if chunk.isDouble {
					w.buffer = append(w.buffer, w.lineEnding...)
				}
			}

			w.writeSpaces(splits.getColumn(i))
		} else if chunk.spaceWhenUnsplit {
			w.buffer = append(w.buffer, ' ')
		}

		w.writeChunk(chunk)
	}

	return splits.cost
}

func (w *LineWriter) writeSpaces(n int) {
	if n > len(spaces64) {
		w.buffer = append(w.buffer, strings.Repeat(" ", n)...)
	} else if n > 0 {
		w.buffer = append(w.buffer, spaces64[:n]...)
	}
}

// writeChunksUnsplit writes the child chunks of block (and any child chunks of them,
// recursively) without any splitting.
func (w *LineWriter) writeChunksUnsplit(block *Chunk) {
	for _, chunk := range block.children {
		if chunk.spaceWhenUnsplit {
			w.buffer = append(w.buffer, ' ')
		}

		// Recurse into the block.
		if chunk.isBlock {
			w.writeChunksUnsplit(chunk)
		}

		w.writeChunk(chunk)
	}
}

// writeChunk writes chunk to the output and updates the selection if the chunk contains
// a selection marker.
func (w *LineWriter) writeChunk(chunk *Chunk) {
	if chunk.selectionStart >= 0 {
		w.selectionStart = w.length() + chunk.selectionStart
	}
	if chunk.selectionEnd >= 0 {
		w.selectionEnd = w.length() + chunk.selectionEnd
	}

	w.buffer = append(w.buffer, chunk.text...)
	w.buffer = append(w.buffer, chunk.parts...)
}
