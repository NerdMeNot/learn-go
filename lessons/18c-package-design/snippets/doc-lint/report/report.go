package report

// this type holds a report.
type Report struct {
	Lines []string
}

// Returns a new report.
func New() *Report { return &Report{} }

// The most lines a report keeps.
const MaxLines = 100

// Add adds a line to the report, up to MaxLines.
func (r *Report) Add(line string) {
	if len(r.Lines) < MaxLines {
		r.Lines = append(r.Lines, line)
	}
}
