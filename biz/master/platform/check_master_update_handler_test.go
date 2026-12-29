package platform

import (
	"testing"

	"github.com/stretchr/testify/require"
)

func TestCompareVersions(t *testing.T) {
	cases := []struct {
		a, b string
		want int
		ok   bool
	}{
		{"v1.0.4", "v1.0.4", 0, true},
		{"v1.0.5", "v1.0.4", 1, true},
		{"v1.0.3", "v1.0.4", -1, true},
		{"v1.1.0", "v1.0.9", 1, true},
		{"1.0.2", "v1.0.2", 0, true},
		{"v1.0.4-rc1", "v1.0.4", 0, true},
		{"dev-build", "v1.0.4", 0, false},
		{"v1.0", "v1.0.4", 0, false},
	}
	for _, tc := range cases {
		got, ok := compareVersions(tc.a, tc.b)
		require.Equal(t, tc.ok, ok, tc.a+" vs "+tc.b)
		if tc.ok {
			require.Equal(t, tc.want, got, tc.a+" vs "+tc.b)
		}
	}
}

func TestLatestVersionFromCNBPage(t *testing.T) {
	body := `{"tag_ref":"refs/tags/v1.0.2"} {"tag_ref":"refs/tags/v1.0.10"} {"tag_ref":"refs/tags/v1.0.9"} {"tag_ref":"refs/tags/latest"}`
	got, err := latestVersionFromCNBPage(body)
	require.NoError(t, err)
	require.Equal(t, "v1.0.10", got)

	_, err = latestVersionFromCNBPage(`{"tag_ref":"refs/tags/latest"}`)
	require.Error(t, err)
}
