package parse

import (
	"regexp"
	"strings"

	"dicomshow/internal/model"
)

var lineRe = regexp.MustCompile(`^\(([0-9a-fA-F]{4},[0-9a-fA-F]{4})\)\s+([A-Za-z0-9_]+)\s+(.*?)\s+#\s*([^,]+),\s*([0-9]+)\s+(.+)$`)

func Dump(text string, filePath string) ([]model.Row, model.Summary) {
	rows := make([]model.Row, 0, 512)
	s := model.Summary{FilePath: filePath}

	lines := strings.Split(text, "\n")
	for _, line := range lines {
		if strings.TrimSpace(line) == "" {
			continue
		}
		row := parseLine(line)
		rows = append(rows, row)
		extractSummary(&s, row)
	}
	return rows, s
}

func parseLine(line string) model.Row {
	depth := countIndentDepth(line)
	trimmed := strings.TrimSpace(line)
	if strings.HasPrefix(trimmed, "#") {
		return model.Row{
			Raw:   line,
			Depth: depth,
			Kind:  model.KindComment,
			Value: trimmed,
		}
	}

	m := lineRe.FindStringSubmatch(trimmed)
	if len(m) != 7 {
		return model.Row{
			Raw:   line,
			Depth: depth,
			Kind:  model.KindRaw,
			Value: trimmed,
		}
	}

	tag := strings.ToLower(m[1])
	vr := m[2]
	value := strings.TrimSpace(m[3])
	length := strings.TrimSpace(m[4])
	vm := strings.TrimSpace(m[5])
	keyword := strings.TrimSpace(m[6])

	kind := classifyKind(tag, value, keyword)
	return model.Row{
		Raw:     line,
		Depth:   depth,
		Kind:    kind,
		Tag:     tag,
		VR:      vr,
		Value:   value,
		Length:  length,
		VM:      vm,
		Keyword: keyword,
		Private: isPrivateTag(tag),
		Empty:   strings.Contains(strings.ToLower(value), "no value available"),
	}
}

func countIndentDepth(line string) int {
	n := 0
	for _, ch := range line {
		if ch != ' ' {
			break
		}
		n++
	}
	return n / 2
}

func isPrivateTag(tag string) bool {
	if len(tag) < 4 {
		return false
	}
	groupHex := tag[0:4]
	last := groupHex[3]
	return last == '1' || last == '3' || last == '5' || last == '7' || last == '9' || last == 'b' || last == 'd' || last == 'f'
}

func classifyKind(tag, value, keyword string) model.RowKind {
	lv := strings.ToLower(value)
	lk := strings.ToLower(keyword)
	switch {
	case tag == "fffe,e000":
		return model.KindItem
	case tag == "fffe,e00d" || tag == "fffe,e0dd":
		return model.KindDelim
	case strings.Contains(lv, "sequence") || strings.HasSuffix(lk, "sequence"):
		return model.KindSequence
	case strings.Contains(lk, "pixeldata") || strings.Contains(lv, "pixelsequence"):
		return model.KindPixel
	default:
		return model.KindTag
	}
}

func extractSummary(s *model.Summary, r model.Row) {
	if r.Kind == model.KindComment && strings.Contains(r.Value, "Used TransferSyntax:") && s.TransferSyntax == "" {
		parts := strings.SplitN(r.Value, ":", 2)
		if len(parts) == 2 {
			s.TransferSyntax = strings.TrimSpace(parts[1])
		}
	}

	switch r.Keyword {
	case "SOPClassUID":
		if s.SOPClass == "" {
			s.SOPClass = cleanValue(r.Value)
		}
	case "PatientName":
		if s.PatientName == "" {
			s.PatientName = cleanValue(r.Value)
		}
	case "PatientID":
		if s.PatientID == "" {
			s.PatientID = cleanValue(r.Value)
		}
	case "StudyDate":
		if s.StudyDate == "" {
			s.StudyDate = cleanValue(r.Value)
		}
	case "Modality":
		if s.Modality == "" {
			s.Modality = cleanValue(r.Value)
		}
	}
}

func cleanValue(v string) string {
	v = strings.TrimSpace(v)
	v = strings.TrimPrefix(v, "=")
	v = strings.TrimSpace(v)
	v = strings.TrimPrefix(v, "[")
	v = strings.TrimSuffix(v, "]")
	return strings.TrimSpace(v)
}
