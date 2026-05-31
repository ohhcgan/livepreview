package diff

import (
	"math"
	"strings"
)

type OperationType string

const (
	Deletion     OperationType = "DELETION"
	Addition     OperationType = "ADDITION"
	Modification OperationType = "MODIFICATION"
	UnModified   OperationType = "UNMODIFIED"
	FileDeleted  OperationType = "FILE_DELETED"
	FileSize     OperationType = "FILE_GROWN|FILE_SHRUNK"
)

type DiffItem struct {
	LineNo    uint
	Operation OperationType
	PrevLine  string
	NewLine   string
}

type DiffItems []DiffItem

func CreateDiff(curr, prev []byte) DiffItems {
	if len(curr) == 0 && len(prev) == 0 {
		return DiffItems{}
	}

	resp := DiffItems{}
	after := strings.Split(string(curr), "\n")
	before := strings.Split(string(prev), "\n")

	lenAfter := len(after)
	lenBefore := len(before)

	maxLines := int(math.Max(float64(lenAfter), float64(lenBefore)))

	for lineNo := range maxLines {
		if lineNo+1 > lenAfter {
			resp = append(resp, DiffItem{
				LineNo:    uint(lineNo) + 1,
				Operation: Deletion,
				PrevLine:  before[lineNo],
			})
		} else if lineNo+1 > lenBefore {
			resp = append(resp, DiffItem{
				LineNo:    uint(lineNo) + 1,
				Operation: Addition,
				NewLine:   after[lineNo],
			})
		} else {
			lineModified := after[lineNo] != before[lineNo]
			if lineModified {
				resp = append(resp, DiffItem{
					LineNo:    uint(lineNo) + 1,
					Operation: Modification,
					PrevLine:  before[lineNo],
					NewLine:   after[lineNo],
				})
			} else {
				resp = append(resp, DiffItem{
					LineNo:    uint(lineNo) + 1,
					Operation: UnModified,
					PrevLine:  before[lineNo],
					NewLine:   after[lineNo],
				})
			}
		}
	}

	return resp
}
