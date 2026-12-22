package detect

import (
	"testing"

	"github.com/LysCongThanh/migrate-lanes/internal/lane"
)

func TestFlywayDoesNotDisplaceSQLx(t *testing.T) {
	l := lane.FromMemory("main", map[string]string{
		"db/01_initial.sql": "", "db/V1__legacy.sql": "",
	})
	targets := AutoDetect([]*lane.Lane{l})
	if len(targets) != 1 || targets[0].Tool != "sqlx" {
		t.Fatalf("mixed directory: got %+v, want existing sqlx detection", targets)
	}
}

func TestFlyway(t *testing.T) {
	const dir = "db/migration/"
	base := map[string]string{dir + "V068__init.sql": ""}
	cases := []struct {
		name  string
		lanes laneFiles
		want  want
	}{
		{"clean", laneFiles{"a": with(base, map[string]string{dir + "V069__users.sql": ""})}, want{}},
		{"no rename past supported range", laneFiles{
			"a": with(base, map[string]string{dir + "V999999999999999999__a.sql": ""}),
			"b": with(base, map[string]string{dir + "V999999999999999999__b.sql": ""}),
		}, want{kinds: []string{KindDuplicate}, renames: map[string]string{}}},
		{"padded duplicate", laneFiles{
			"a": with(base, map[string]string{dir + "V69__users.sql": ""}),
			"b": with(base, map[string]string{dir + "V069__add_roles.sql": ""}),
		}, want{kinds: []string{KindDuplicate}, renames: map[string]string{dir + "V069__add_roles.sql": dir + "V070__add_roles.sql"}}},
		{"older than base", laneFiles{"a": with(base, map[string]string{dir + "V067__users.sql": ""})},
			want{kinds: []string{KindOutOfOrder}, renames: map[string]string{dir + "V067__users.sql": dir + "V069__users.sql"}}},
		{"base collision", laneFiles{"a": with(base, map[string]string{dir + "V68__users.sql": ""})},
			want{kinds: []string{KindDuplicate}, renames: map[string]string{dir + "V68__users.sql": dir + "V69__users.sql"}}},
		{"ignore repeatable and callbacks", laneFiles{"a": with(base, map[string]string{
			dir + "R__views.sql": "", dir + "afterMigrate.sql": "", dir + "V1_bad.sql": "",
		})}, want{}},
	}
	for _, tc := range cases {
		t.Run(tc.name, func(t *testing.T) {
			assertFindings(t, runDetector(t, NewFlyway(), base, tc.lanes), tc.want)
		})
	}
	for _, name := range []string{"V1.2__users.sql", "V1_2__users.sql", "U68__init.sql", "B68__init.sql", "V18446744073709551615__overflow.sql"} {
		t.Run(name, func(t *testing.T) {
			lanes := laneFiles{"a": with(base, map[string]string{dir + name: "", dir + "V68__other.sql": ""})}
			assertFindings(t, runDetector(t, NewFlyway(), base, lanes), want{kinds: []string{KindParseError}, renames: map[string]string{}})
		})
	}
}
