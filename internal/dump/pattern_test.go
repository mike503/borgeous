package dump

import "testing"

func TestMatchGlob(t *testing.T) {
	cases := []struct {
		pat, name string
		want      bool
	}{
		{"test_*", "test_foo", true},
		{"test_*", "prod", false},
		{"foo.junk", "foo.junk", true},
		{"*.sessions", "app.sessions", true},
		{"foo.bar*", "foo.bar_cache", true},
		{"app.public.sessions", "app.public.sessions", true},
	}
	for _, tc := range cases {
		if got := MatchGlob(tc.pat, tc.name); got != tc.want {
			t.Errorf("MatchGlob(%q,%q)=%v want %v", tc.pat, tc.name, got, tc.want)
		}
	}
}

func TestClassifyTable(t *testing.T) {
	omit, schema := ClassifyTable("foo.junk", []string{"foo.junk"}, []string{"foo.junk"})
	if !omit || schema {
		t.Errorf("skip_tables should win: omit=%v schema=%v", omit, schema)
	}
	omit, schema = ClassifyTable("foo.bar", nil, []string{"foo.bar*"})
	if omit || !schema {
		t.Errorf("skip_table_data: omit=%v schema=%v", omit, schema)
	}
}
