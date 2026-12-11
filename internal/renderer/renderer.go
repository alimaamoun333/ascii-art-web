package renderer

import (
	"ascii-art-web/internal/banner"
	"ascii-art-web/internal/justify"
	"ascii-art-web/internal/layout"
	"errors"
	"fmt"
	"strings"
	"sync"
	"unicode/utf8"
)

const glyphHeight = 8

var (
	standardShapes map[rune][]string
	tinnkerShapes  map[rune][]string
	shadowShapes   map[rune][]string
	shapes         = new(sync.Once)
	shapesErr      error
)

// LoadShapes loads all banner styles once using sync.Once.
func LoadShapes() error {
	shapes.Do(func() {
		var err error
		standardShapes, err = banner.Load("banners/standard.txt")
		if err != nil {
			shapesErr = err
			return
		}
		shadowShapes, err = banner.Load("banners/shadow.txt")
		if err != nil {
			shapesErr = err
			return
		}
		tinnkerShapes, err = banner.Load("banners/thinkertoy.txt")
		if err != nil {
			shapesErr = err
			return
		}
	})
	return shapesErr
}

// GetShapes returns the banner map for the requested banner style by accessing the loaded variable.
func GetShapes(bannerName string) (map[rune][]string, error) {
	if err := LoadShapes(); err != nil {
		return nil, err
	}

	switch bannerName {
	case "standard":
		return standardShapes, nil
	case "shadow":
		return shadowShapes, nil
	case "thinkertoy":
		return tinnkerShapes, nil
	default:
		return nil, errors.New("unsupported banner")
	}
}

// ResetShapes resets the sync.Once and clears the loaded variables (useful for testing).
func ResetShapes() {
	shapes = new(sync.Once)
	shapesErr = nil
	standardShapes = nil
	shadowShapes = nil
	tinnkerShapes = nil
}

type Segment struct {
	Text    string
	Colored bool
}

type Row struct {
	Segments []Segment
}

type RenderedBlock struct {
	Rows    []Row
	Justify bool
}

type RenderedLine struct {
	Blocks []RenderedBlock
}

var ErrUnsupportedCharacter = errors.New("unsupported character")
var ErrEmptyText = errors.New("text cannot be empty")
var ErrInvalidColoredRanges = errors.New("invalid colored ranges")

// RenderCharacter returns the glyph rows for one character.
func RenderCharacter(shapes map[rune][]string, char rune) ([]string, error) {
	shape, ok := shapes[char]

	if ok == false {
		return nil, ErrUnsupportedCharacter
	}

	return shape, nil
}

// RenderLine renders one non-empty logical line into 8 ASCII-art rows.
func RenderLine(shapes map[rune][]string, text string) ([]string, error) {
	if text == "" {
		return nil, ErrEmptyText
	}
	rows := make([]string, glyphHeight)

	for _, char := range text {
		shape, err := RenderCharacter(shapes, char)
		if err != nil {
			return nil, err
		}

		for i := range glyphHeight {
			rows[i] += shape[i]
		}
	}

	return rows, nil
}

// Render renders complete text, including logical newlines, into ASCII-art rows.
func Render(shapes map[rune][]string, text string) ([]string, error) {
	if text == "" {
		return nil, ErrEmptyText
	}
	text = strings.ReplaceAll(text, "\r\n", "\n")
	lines := strings.Split(text, "\n")
	rows := []string{}
	for _, line := range lines {
		if line == "" {
			for range glyphHeight {
				rows = append(rows, "")
			}
		} else {
			renderedRows, err := RenderLine(shapes, line)
			if err != nil {
				return nil, err
			}
			rows = append(rows, renderedRows...)

		}

	}
	return rows, nil
}

// if we need a string edit the function to be Render(...) (string, error)  and add test = strings.Join(rows, "\n") and return text

func GenerateArt(text, bannerName string) (string, error) {
	bannerShapes, err := GetShapes(bannerName)
	if err != nil {
		return "", fmt.Errorf("load banner shapes: %w", err)
	}

	rows, err := Render(bannerShapes, text)
	if err != nil {
		return "", fmt.Errorf("render text: %w", err)
	}

	return strings.Join(rows, "\n"), nil
}

func SegmentRow(row string, coloredRanges []layout.Boundary) ([]Segment, error) {
	segments := []Segment{}
	currentIndex := 0

	for _, coloredRange := range coloredRanges {
		if coloredRange.Start < currentIndex ||
			coloredRange.Start >= coloredRange.End ||
			coloredRange.End > len(row) {
			return nil, ErrInvalidColoredRanges
		}

		// Preserve uncolored text before the match.
		if currentIndex < coloredRange.Start {
			segments = append(segments, Segment{
				Text:    row[currentIndex:coloredRange.Start],
				Colored: false,
			})
		}

		// Add the selected colored text.
		segments = append(segments, Segment{
			Text:    row[coloredRange.Start:coloredRange.End],
			Colored: true,
		})

		// Advance past the processed colored text.
		currentIndex = coloredRange.End
	}

	// Preserve text after the last match.
	if currentIndex < len(row) {
		segments = append(segments, Segment{
			Text:    row[currentIndex:],
			Colored: false,
		})
	}

	return segments, nil
}

func renderWithRanges(shapes map[rune][]string, text string, ranges []layout.Boundary) ([]Row, error) {
	var rendered []string
	if text == "" {
		rendered = make([]string, glyphHeight)
	} else {
		var err error
		rendered, err = RenderLine(shapes, text)
		if err != nil {
			return nil, err
		}
	}

	boundaries, err := layout.CalculateCharacterBoundaries(shapes, text)
	if err != nil {
		return nil, err
	}

	rows := make([]Row, 0, glyphHeight)
	coloredRanges := make([]layout.Boundary, len(ranges))
	for rowIndex, row := range rendered {
		for i, selected := range ranges {
			converted, err := layout.CharacterRangeToRenderedRange(
				boundaries[rowIndex], selected.Start, selected.End,
			)
			if err != nil {
				return nil, err
			}
			coloredRanges[i] = converted
		}

		segments, err := SegmentRow(row, coloredRanges)
		if err != nil {
			return nil, err
		}
		rows = append(rows, Row{Segments: segments})
	}
	return rows, nil
}

func RenderSelected(shapes map[rune][]string, text string, target string) ([]Row, error) {
	if text == "" {
		return nil, ErrEmptyText
	}
	text = strings.ReplaceAll(text, "\r\n", "\n")

	result := []Row{}
	for _, line := range strings.Split(text, "\n") {
		matches := layout.MergeRanges(layout.FindRanges(line, target))
		ranges := make([]layout.Boundary, len(matches))
		for i, match := range matches {
			// FindRanges returns byte offsets, which are character indices for banner ASCII.
			ranges[i] = layout.Boundary(match)
		}
		rows, err := renderWithRanges(shapes, line, ranges)
		if err != nil {
			return nil, err
		}
		result = append(result, rows...)
	}
	return result, nil
}

func RenderBlocks(shapes map[rune][]string, blocks []justify.TextBlock) ([]RenderedBlock, error) {
	rendered := make([]RenderedBlock, 0, len(blocks))

	for _, block := range blocks {
		var text strings.Builder
		var ranges []layout.Boundary
		position := 0

		for _, segment := range block.Segments {
			text.WriteString(segment.Text)
			end := position + utf8.RuneCountInString(segment.Text)

			if segment.Colored && position < end {
				if last := len(ranges) - 1; last >= 0 && ranges[last].End == position {
					ranges[last].End = end
				} else {
					ranges = append(ranges, layout.Boundary{Start: position, End: end})
				}
			}
			position = end
		}

		blockText := text.String()
		if blockText == "" {
			return nil, fmt.Errorf("render text block: %w", ErrEmptyText)
		}

		// Render each space independently.
		if strings.Trim(blockText, " ") == "" {
			for _, segment := range block.Segments {
				var spaceRanges []layout.Boundary
				if segment.Colored {
					spaceRanges = []layout.Boundary{{Start: 0, End: 1}}
				}
				for range segment.Text {
					rows, err := renderWithRanges(shapes, " ", spaceRanges)
					if err != nil {
						return nil, err
					}

					rendered = append(rendered, RenderedBlock{
						Rows:    rows,
						Justify: block.Justify,
					})
				}
			}
			continue
		}

		var rows []Row
		lineStart := 0
		// GenerateBlocks supplies single-line blocks. Direct callers can supply newlines.
		for rawLine := range strings.SplitAfterSeq(blockText, "\n") {
			line, hasNewline := strings.CutSuffix(rawLine, "\n")
			if hasNewline {
				line = strings.TrimSuffix(line, "\r")
			}

			lineRanges := ranges
			if line != blockText {
				lineRanges = nil
				lineEnd := lineStart + utf8.RuneCountInString(line)
				for len(ranges) > 0 && ranges[0].End <= lineStart {
					ranges = ranges[1:]
				}
				for _, selected := range ranges {
					if selected.Start >= lineEnd {
						break
					}
					start := max(selected.Start, lineStart)
					end := min(selected.End, lineEnd)
					if start < end {
						lineRanges = append(lineRanges, layout.Boundary{Start: start - lineStart, End: end - lineStart})
					}
				}
				lineStart += utf8.RuneCountInString(rawLine)
			}

			lineRows, err := renderWithRanges(shapes, line, lineRanges)
			if err != nil {
				return nil, fmt.Errorf("render text block: %w", err)
			}
			rows = append(rows, lineRows...)
		}

		rendered = append(rendered, RenderedBlock{
			Rows:    rows,
			Justify: block.Justify,
		})
	}

	return rendered, nil
}

func GenerateBlocks(text string, bannerName string, target string) ([]RenderedLine, error) {
	bannerShapes, err := GetShapes(bannerName)
	if err != nil {
		return nil, fmt.Errorf("load banner shapes: %w", err)
	}
	// 1. Normalize newlines for all operations.
	text = strings.ReplaceAll(text, "\r\n", "\n")
	lines := strings.Split(text, "\n")

	renderedLines := []RenderedLine{}

	for _, line := range lines {
		colored := justify.MarkColored(line, target)
		blocks, err := justify.SplitTextBlocks(line, colored)
		if err != nil {
			return nil, fmt.Errorf("split text blocks: %w", err)
		}

		renderedLineBlocks, err := RenderBlocks(bannerShapes, blocks)
		if err != nil {
			return nil, fmt.Errorf("render blocks: %w", err)
		}

		renderedLines = append(renderedLines, RenderedLine{
			Blocks: renderedLineBlocks,
		})
	}

	return renderedLines, nil

}

// PlainText joins the blocks from GenerateBlocks row by row, ignoring color and
// alignment. Each block has exactly glyphHeight rows, and empty lines have no blocks.
func PlainText(lines []RenderedLine) string {
	var text strings.Builder
	for lineIndex, line := range lines {
		// Blank logical lines have no blocks but still occupy a full glyph height.
		for rowIndex := range glyphHeight {
			if lineIndex != 0 || rowIndex != 0 {
				text.WriteByte('\n')
			}
			for _, block := range line.Blocks {
				for _, segment := range block.Rows[rowIndex].Segments {
					text.WriteString(segment.Text)
				}
			}
		}
	}
	return text.String()
}
