package fanza

import (
	"testing"

	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"
)

// ABF-115 (Prestige) is the regression case for the r18.dev fallback:
// DMM's GraphQL entry for it is null and its mono page is region-blocked,
// so only the r18.dev JSON mirror can answer it.
func TestFANZA_GetMovieInfoByID_R18DevFallback(t *testing.T) {
	info, err := New().GetMovieInfoByID("abf-115")
	require.NoError(t, err)
	require.NotNil(t, info)
	assert.Equal(t, "ABF-115", info.Number)
	assert.Equal(t, "絶対忠実秘書 野々浦暖", info.Title)
	assert.Equal(t, "Prestige", info.Maker)
	assert.Contains(t, info.Actors, "野々浦暖")
	assert.NotEmpty(t, info.CoverURL)
	assert.NotEmpty(t, info.PreviewImages)
}

func TestFANZA_SearchMovie_R18DevFallback(t *testing.T) {
	results, err := New().SearchMovie("ABF-115")
	require.NoError(t, err)
	require.NotEmpty(t, results)
	assert.Equal(t, "ABF-115", results[0].Number)
}
