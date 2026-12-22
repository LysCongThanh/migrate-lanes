package detect

import (
	"path"
	"regexp"

	"github.com/LysCongThanh/migrate-lanes/internal/lane"
)

// NewFlyway handles Flyway's integer SQL versions. Include V in the raw
// capture so renumber replaces the whole prefix and preserves the double _.
func NewFlyway() Detector {
	return &flywayDetector{&versionedDetector{
		tool:         "flyway",
		pattern:      regexp.MustCompile(`^(V[0-9]+)(__.+)\.sql$`),
		formatPrefix: func(digits string) string { return "V" + digits },
		advice:       "renumber only unapplied Flyway migrations",
	}}
}

type flywayDetector struct{ *versionedDetector }

// A multipart version cannot be compared by stripping its separators.
// Avoid proposing a rename without also understanding companion files.
var unsupportedFlyway = regexp.MustCompile(`^(V[0-9]+([._][0-9]+)+|V[0-9]{19,}|[UB][0-9][0-9._]*)__.+\.sql$`)

func (d *flywayDetector) Analyze(dir string, base *lane.Lane, lanes []*lane.Lane) []Finding {
	for _, l := range append([]*lane.Lane{base}, lanes...) {
		for _, file := range l.Files {
			if path.Dir(file) == dir && unsupportedFlyway.MatchString(path.Base(file)) {
				return []Finding{{Tool: d.tool, Dir: dir, Kind: KindParseError,
					Message: "Flyway scan requires integer V versions (up to 18 digits) without undo or baseline files",
					Entries: []Entry{{Lane: l.Name, File: file}}}}
			}
		}
	}
	findings := d.versionedDetector.Analyze(dir, base, lanes)
	// Incrementing the largest supported integer can exceed the input range.
	for i, f := range findings {
		for _, r := range f.Renames {
			if unsupportedFlyway.MatchString(path.Base(r.To)) {
				findings[i].Renames = nil
				findings[i].Advice = "choose an unused version manually; next version exceeds 18 digits"
				break
			}
		}
	}
	return findings
}
