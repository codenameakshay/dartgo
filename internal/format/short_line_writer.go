// Port of short/line_writer.dart.
package format

// LineWriter, given a series of chunks, splits them into lines and writes the result to
// a buffer.
//
// The Dart code has a writer with its own buffer for every block and every column it
// tries, and copies the text of the block into the surrounding one. Here the splits of
// all blocks are chosen first, and then written to one buffer.
type LineWriter struct {
	memory *shortMemory

	buffer []byte

	lineEnding string

	// pageWidth is the number of characters allowed in a single line.
	pageWidth int

	// selectionStart and selectionEnd are the offsets where the selection starts and ends
	// in the formatted code, or -1.
	selectionStart, selectionEnd int

	// splitters are the line splitters that are not in use.
	splitters []*LineSplitter
}

// NewLineWriter creates a line writer.
func NewLineWriter(memory *shortMemory, pageWidth int, lineEnding string) *LineWriter {
	return &LineWriter{
		memory: memory, lineEnding: lineEnding, pageWidth: pageWidth,
		selectionStart: -1, selectionEnd: -1,
	}
}

// blockResult is the result of formatting a series of chunks at a column.
type blockResult struct {
	column int

	// cost is the numeric cost of the chosen solution.
	cost int

	// columns has, for every chunk, its column if it is split, or else -1.
	columns []int32
}

// length is the number of UTF-16 code units that have been written to the output.
func (w *LineWriter) length() int32 { return int32(Length16(string(w.buffer))) }

// formatBlock gets the results of formatting block at starting column.
//
// If that block has already been formatted, reuses the results.
//
// The column is the column for the delimiters. The contents of the block are always
// implicitly one level deeper than that.
func (w *LineWriter) formatBlock(block *BlockChunk, column int) blockResult {
	for i := range block.formatted {
		if block.formatted[i].column == column {
			return block.formatted[i]
		}
	}

	result := w.splitLines(block.children, column)
	block.formatted = append(block.formatted, result)
	return result
}

// writeLines writes chunks, the top-level code, to the buffer.
func (w *LineWriter) writeLines(chunks []*Chunk, isCompilationUnit bool) {
	result := w.splitLines(chunks, 0)
	w.buffer = make([]byte, 0, len(w.memory.text)+len(w.memory.text)/2)
	w.write(chunks, result)

	// Be a good citizen, end with a newline.
	if isCompilationUnit {
		w.buffer = append(w.buffer, w.lineEnding...)
	}
}

// splitLines takes all of the chunks and divides them into sublists and line splits
// each list. blockIndentation is the number of characters of additional indentation to
// apply to each line.
//
// Since this is linear and line splitting is worse it's good to feed the line splitter
// smaller lists of chunks when possible.
func (w *LineWriter) splitLines(chunks []*Chunk, blockIndentation int) blockResult {
	result := blockResult{column: blockIndentation, columns: w.memory.columns.take(len(chunks))}

	// Now that we know what hard splits there will be, break the chunks into
	// independently splittable lines.
	start := 0
	for i := 1; i <= len(chunks); i++ {
		if i < len(chunks) && !chunks[i].canDivide {
			continue
		}

		// Run the line splitter.
		splitter := w.newLineSplitter(chunks[start:i], blockIndentation)
		splits := splitter.apply()
		result.cost += splits.cost
		result.columns = append(result.columns, splits.columns...)
		splitter.release()
		start = i
	}
	return result
}

// write writes each of the chunks with the splits of result between them.
func (w *LineWriter) write(chunks []*Chunk, result blockResult) {
	bufferStart := len(w.buffer)
	for i, chunk := range chunks {
		column := int(result.columns[i])
		isSplit := column != -1

		// Write the block chunk's children first.
		if block := chunk.block; block != nil {
			if !isSplit {
				// This block didn't split (which implies none of the child blocks
				// of that block split either, recursively), so write them all inline.
				w.writeChunksUnsplit(block)
			} else {
				w.buffer = append(w.buffer, w.lineEnding...)

				// Include the formatted block contents.
				w.write(block.children, w.formatBlock(block, column))
			}
		}

		if isSplit {
			// Don't write an initial single newline at the beginning of the output.
			// If this is for a block, then the newline will be written before
			// writing the block. If it's the top level output, then it shouldn't
			// have an extra leading newline.
			if len(w.buffer) != bufferStart {
				w.buffer = append(w.buffer, w.lineEnding...)
				if chunk.isDouble {
					w.buffer = append(w.buffer, w.lineEnding...)
				}
			}

			w.writeSpaces(column)
		} else if chunk.spaceWhenUnsplit {
			w.buffer = append(w.buffer, ' ')
		}

		w.writeChunk(chunk)
	}
}

func (w *LineWriter) writeSpaces(n int) {
	for ; n > len(spaces64); n -= len(spaces64) {
		w.buffer = append(w.buffer, spaces64...)
	}
	w.buffer = append(w.buffer, spaces64[:max(n, 0)]...)
}

// writeChunksUnsplit writes the child chunks of block (and any child chunks of them,
// recursively) without any splitting.
func (w *LineWriter) writeChunksUnsplit(block *BlockChunk) {
	for _, chunk := range block.children {
		if chunk.spaceWhenUnsplit {
			w.buffer = append(w.buffer, ' ')
		}

		// Recurse into the block.
		if chunk.block != nil {
			w.writeChunksUnsplit(chunk.block)
		}

		w.writeChunk(chunk)
	}
}

// writeChunk writes chunk to the output and updates the selection if the chunk contains
// a selection marker.
func (w *LineWriter) writeChunk(chunk *Chunk) {
	if chunk.selectionStart >= 0 {
		w.selectionStart = int(w.length() + chunk.selectionStart)
	}
	if chunk.selectionEnd >= 0 {
		w.selectionEnd = int(w.length() + chunk.selectionEnd)
	}

	w.buffer = append(w.buffer, w.memory.chunkText(chunk)...)
}
