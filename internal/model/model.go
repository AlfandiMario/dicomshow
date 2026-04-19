package model

type RowKind string

const (
	KindTag      RowKind = "tag"
	KindSequence RowKind = "sequence"
	KindItem     RowKind = "item"
	KindDelim    RowKind = "delim"
	KindComment  RowKind = "comment"
	KindRaw      RowKind = "raw"
	KindPixel    RowKind = "pixel"
)

type Row struct {
	Raw     string
	Depth   int
	Kind    RowKind
	Tag     string
	VR      string
	Value   string
	Length  string
	VM      string
	Keyword string
	Private bool
	Empty   bool
}

type Summary struct {
	FilePath       string
	TransferSyntax string
	SOPClass       string
	PatientName    string
	PatientID      string
	StudyDate      string
	Modality       string
}
