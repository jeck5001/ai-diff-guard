package diff

import (
	"bufio"
	"fmt"
	"io"
	"strconv"
	"strings"
)

type Line struct {
	Type    LineType
	Content string
	NewNo   int // line number in the new file
}

type LineType int

const (
	LineContext LineType = iota
	LineAdd
	LineDelete
)

type Hunk struct {
	NewStart int
	NewCount int
	Lines    []Line
}

type FileDiff struct {
	OldName    string
	NewName    string
	Additions  int
	Deletions  int
	IsRename   bool
	IsBinary   bool
	Hunks      []Hunk
}

type DiffResult struct {
	Files      []*FileDiff
	TotalAdd   int
	TotalDel   int
}

func Parse(r io.Reader) (*DiffResult, error) {
	scanner := bufio.NewScanner(r)
	scanner.Buffer(make([]byte, 0, 1024*1024), 1024*1024)

	result := &DiffResult{}
	var current *FileDiff

	for scanner.Scan() {
		line := scanner.Text()

		switch {
		case strings.HasPrefix(line, "diff --git "):
			if current != nil {
				result.Files = append(result.Files, current)
				result.TotalAdd += current.Additions
				result.TotalDel += current.Deletions
			}
			current = parseDiffHeader(line)

		case current == nil:
			continue

		case strings.HasPrefix(line, "old mode") || strings.HasPrefix(line, "new mode"):
			continue

		case strings.HasPrefix(line, "rename from "):
			current.OldName = strings.TrimPrefix(line, "rename from ")
			current.IsRename = true

		case strings.HasPrefix(line, "rename to "):
			current.NewName = strings.TrimPrefix(line, "rename to ")
			current.IsRename = true

		case strings.HasPrefix(line, "Binary files"):
			current.IsBinary = true

		case strings.HasPrefix(line, "--- "):
			if name := strings.TrimPrefix(line, "--- "); name != "/dev/null" {
				current.OldName = strings.TrimPrefix(name, "a/")
			}

		case strings.HasPrefix(line, "+++ "):
			if name := strings.TrimPrefix(line, "+++ "); name != "/dev/null" {
				current.NewName = strings.TrimPrefix(name, "b/")
			}

		case strings.HasPrefix(line, "@@ "):
			hunk, err := parseHunkHeader(line)
			if err != nil {
				return nil, fmt.Errorf("parse hunk header: %w", err)
			}
			current.Hunks = append(current.Hunks, *hunk)

		case len(current.Hunks) > 0:
			hunk := &current.Hunks[len(current.Hunks)-1]
			parseLine(hunk, line, current)
		}
	}

	if current != nil {
		result.Files = append(result.Files, current)
		result.TotalAdd += current.Additions
		result.TotalDel += current.Deletions
	}

	if err := scanner.Err(); err != nil {
		return nil, fmt.Errorf("reading diff: %w", err)
	}

	return result, nil
}

func parseDiffHeader(line string) *FileDiff {
	// diff --git a/path b/path
	parts := strings.SplitN(line, " b/", 2)
	fd := &FileDiff{}
	if len(parts) == 2 {
		fd.NewName = parts[1]
		// extract old name from "diff --git a/..."
		prefix := strings.TrimPrefix(parts[0], "diff --git a/")
		fd.OldName = prefix
	}
	return fd
}

func parseHunkHeader(line string) (*Hunk, error) {
	// @@ -old_start,old_count +new_start,new_count @@
	atAt := strings.Index(line, "@@")
	if atAt == -1 {
		return nil, fmt.Errorf("missing @@ in hunk header")
	}
	rest := line[atAt+2:]
	secondAtAt := strings.Index(rest, "@@")
	if secondAtAt == -1 {
		return nil, fmt.Errorf("missing closing @@ in hunk header")
	}
	header := strings.TrimSpace(rest[:secondAtAt])

	parts := strings.Split(header, " ")
	hunk := &Hunk{}

	for _, p := range parts {
		if strings.HasPrefix(p, "+") {
			nums := strings.SplitN(strings.TrimPrefix(p, "+"), ",", 2)
			start, err := strconv.Atoi(nums[0])
			if err != nil {
				return nil, fmt.Errorf("parse new start: %w", err)
			}
			hunk.NewStart = start
			if len(nums) == 2 {
				count, err := strconv.Atoi(nums[1])
				if err != nil {
					return nil, fmt.Errorf("parse new count: %w", err)
				}
				hunk.NewCount = count
			} else {
				hunk.NewCount = 1
			}
		}
	}

	return hunk, nil
}

func parseLine(hunk *Hunk, line string, fd *FileDiff) {
	currentNewNo := hunk.NewStart
	for _, l := range hunk.Lines {
		if l.Type != LineDelete {
			currentNewNo++
		}
	}

	switch {
	case strings.HasPrefix(line, "+"):
		hunk.Lines = append(hunk.Lines, Line{
			Type:    LineAdd,
			Content: strings.TrimPrefix(line, "+"),
			NewNo:   currentNewNo,
		})
		fd.Additions++

	case strings.HasPrefix(line, "-"):
		hunk.Lines = append(hunk.Lines, Line{
			Type:    LineDelete,
			Content: strings.TrimPrefix(line, "-"),
			NewNo:   0,
		})
		fd.Deletions++

	case strings.HasPrefix(line, " "):
		hunk.Lines = append(hunk.Lines, Line{
			Type:    LineContext,
			Content: strings.TrimPrefix(line, " "),
			NewNo:   currentNewNo,
		})

	case line == `\ No newline at end of file`:
		// ignore
	}
}
