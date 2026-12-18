package cli

import (
	"path/filepath"
	"testing"

	"github.com/stretchr/testify/require"
)

// TestReadOnlyFileURI verifies the "file:" URI that opens a document source's
// ingest cache read-only. The Windows drive path is the regression case:
// without a leading slash, SQLite reads "C:" as the URI authority and fails
// with "invalid uri authority: C:". Paths go through filepath.FromSlash, so on
// Windows they have backslashes, as the real cache path does.
func TestReadOnlyFileURI(t *testing.T) {
	testCases := []struct {
		name string
		path string
		want string
	}{
		{
			name: "unix",
			path: "/home/sq/.cache/sq/ingest.db",
			want: "file:///home/sq/.cache/sq/ingest.db?mode=ro",
		},
		{
			name: "windows_drive",
			path: "C:/Users/sq/AppData/Local/sq/ingest.db",
			want: "file:///C:/Users/sq/AppData/Local/sq/ingest.db?mode=ro",
		},
		{
			name: "windows_unc",
			path: "//server/share/sq/ingest.db",
			want: "file:////server/share/sq/ingest.db?mode=ro",
		},
		{
			name: "special_chars",
			path: "/tmp/home#1%2F/ingest.db",
			want: "file:///tmp/home%231%252F/ingest.db?mode=ro",
		},
	}

	for _, tc := range testCases {
		t.Run(tc.name, func(t *testing.T) {
			require.Equal(t, tc.want, readOnlyFileURI(filepath.FromSlash(tc.path)))
		})
	}
}
