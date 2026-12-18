package main

import (
	"testing"

	"github.com/Masterminds/semver/v3"
	"github.com/stretchr/testify/assert"
)

func TestSortTags(t *testing.T) {
	tests := []struct {
		name string
		tags []*semver.Version
		want []*semver.Version
	}{
		{
			name: "only release",
			tags: []*semver.Version{
				semver.MustParse("0.0.1"),
				semver.MustParse("0.0.2"),
				semver.MustParse("0.0.3"),
			},
			want: []*semver.Version{
				semver.MustParse("0.0.3"),
				semver.MustParse("0.0.2"),
				semver.MustParse("0.0.1"),
			},
		},
		{
			name: "only rc",
			tags: []*semver.Version{
				semver.MustParse("0.0.1-RC1"),
				semver.MustParse("0.0.1-RC2"),
				semver.MustParse("0.0.1-RC9"),
				semver.MustParse("0.0.1-RC11"),
			},
			want: []*semver.Version{
				semver.MustParse("0.0.1-RC11"),
				semver.MustParse("0.0.1-RC9"),
				semver.MustParse("0.0.1-RC2"),
				semver.MustParse("0.0.1-RC1"),
			},
		},
		{
			name: "mixed",
			tags: []*semver.Version{
				semver.MustParse("0.0.1-RC1"),
				semver.MustParse("0.0.1-RC2"),
				semver.MustParse("0.0.1-RC9"),
				semver.MustParse("0.0.1-RC11"),
				semver.MustParse("0.0.2"),
				semver.MustParse("0.0.3-RC1"),
				semver.MustParse("0.0.3-RC2"),
				semver.MustParse("0.0.3-RC20"),
				semver.MustParse("0.0.3-RC100"),
				semver.MustParse("0.0.3"),
			},
			want: []*semver.Version{
				semver.MustParse("0.0.3"),
				semver.MustParse("0.0.3-RC100"),
				semver.MustParse("0.0.3-RC20"),
				semver.MustParse("0.0.3-RC2"),
				semver.MustParse("0.0.3-RC1"),
				semver.MustParse("0.0.2"),
				semver.MustParse("0.0.1-RC11"),
				semver.MustParse("0.0.1-RC9"),
				semver.MustParse("0.0.1-RC2"),
				semver.MustParse("0.0.1-RC1"),
			},
		},
		{
			name: "rc hotfix",
			tags: []*semver.Version{
				semver.MustParse("0.0.1-RC1-hotfix"),
				semver.MustParse("0.0.1-RC2-hotfix"),
				semver.MustParse("0.0.1-RC9-hotfix"),
				semver.MustParse("0.0.1-RC11-hotfix"),
			},
			want: []*semver.Version{
				semver.MustParse("0.0.1-RC11-hotfix"),
				semver.MustParse("0.0.1-RC9-hotfix"),
				semver.MustParse("0.0.1-RC2-hotfix"),
				semver.MustParse("0.0.1-RC1-hotfix"),
			},
		},
	}

	for _, tc := range tests {
		t.Run(tc.name, func(t *testing.T) {
			sortTags(tc.tags)
			assert.Equal(t, tc.want, tc.tags)
		})
	}
}

func TestGenNewTag(t *testing.T) {
	tests := []struct {
		name           string
		rawTags        []string
		isRelease      bool
		isReleaseMinor bool
		isHotfix       bool
		wantOldTag     string
		wantNewTag     string
	}{
		{
			name:           "release empty",
			rawTags:        []string{},
			isRelease:      true,
			isReleaseMinor: false,
			wantOldTag:     "",
			wantNewTag:     "v0.0.1",
		},
		{
			name:           "release minor empty",
			rawTags:        []string{},
			isRelease:      true,
			isReleaseMinor: true,
			wantOldTag:     "",
			wantNewTag:     "v0.1.0",
		},
		{
			name: "release with previous release",
			rawTags: []string{
				"v0.0.1",
			},
			isRelease:      true,
			isReleaseMinor: false,
			wantOldTag:     "v0.0.1",
			wantNewTag:     "v0.0.2",
		},
		{
			name: "release minor with previous release",
			rawTags: []string{
				"v0.0.1",
			},
			isRelease:      true,
			isReleaseMinor: true,
			wantOldTag:     "v0.0.1",
			wantNewTag:     "v0.1.0",
		},
		{
			name: "release with previous release",
			rawTags: []string{
				"v0.0.1",
				"v0.0.1-RC1",
			},
			isRelease:      true,
			isReleaseMinor: false,
			wantOldTag:     "v0.0.1",
			wantNewTag:     "v0.0.2",
		},
		{
			name: "release minor with previous release",
			rawTags: []string{
				"v0.0.1",
				"v0.0.1-RC1",
			},
			isRelease:      true,
			isReleaseMinor: true,
			wantOldTag:     "v0.0.1",
			wantNewTag:     "v0.1.0",
		},
		{
			name: "release with previous rc",
			rawTags: []string{
				"v0.0.1",
				"v0.0.1-RC1",
				"v0.0.2-RC1",
			},
			isRelease:      true,
			isReleaseMinor: false,
			wantOldTag:     "v0.0.2-RC1",
			wantNewTag:     "v0.0.2",
		},
		{
			name: "release minor with previous rc",
			rawTags: []string{
				"v0.0.1",
				"v0.0.1-RC1",
				"v0.0.2-RC1",
			},
			isRelease:      true,
			isReleaseMinor: true,
			wantOldTag:     "v0.0.2-RC1",
			wantNewTag:     "v0.1.0",
		},
		{
			name:       "rc empty",
			rawTags:    []string{},
			isRelease:  false,
			wantOldTag: "",
			wantNewTag: "v0.0.1-RC1",
		},
		{
			name: "rc with previous release",
			rawTags: []string{
				"v0.0.1",
			},
			isRelease:  false,
			wantOldTag: "v0.0.1",
			wantNewTag: "v0.0.2-RC1",
		},
		{
			name: "rc with previous release",
			rawTags: []string{
				"v0.0.1",
				"v0.0.1-RC1",
			},
			isRelease:  false,
			wantOldTag: "v0.0.1",
			wantNewTag: "v0.0.2-RC1",
		},
		{
			name: "rc with previous rc",
			rawTags: []string{
				"v0.0.1",
				"v0.0.1-RC1",
				"v0.0.2-RC1",
			},
			isRelease:  false,
			wantOldTag: "v0.0.2-RC1",
			wantNewTag: "v0.0.2-RC2",
		},
		{
			name:       "release hotfix empty",
			rawTags:    []string{},
			isRelease:  true,
			isHotfix:   true,
			wantOldTag: "",
			wantNewTag: "v0.0.1-hotfix",
		},
		{
			name: "release hotfix with previous release",
			rawTags: []string{
				"v0.0.1",
			},
			isRelease:  true,
			isHotfix:   true,
			wantOldTag: "v0.0.1",
			wantNewTag: "v0.0.2-hotfix",
		},
		{
			name: "rc hotfix with previous release",
			rawTags: []string{
				"v0.0.1",
			},
			isRelease:  false,
			isHotfix:   true,
			wantOldTag: "v0.0.1",
			wantNewTag: "v0.0.2-RC1-hotfix",
		},
		{
			name: "release hotfix with previous hotfix",
			rawTags: []string{
				"v0.0.1-hotfix",
			},
			isRelease:  true,
			isHotfix:   true,
			wantOldTag: "v0.0.1-hotfix",
			wantNewTag: "v0.0.2-hotfix",
		},
		{
			name: "release with previous hotfix",
			rawTags: []string{
				"v0.0.1-hotfix",
			},
			isRelease:  true,
			wantOldTag: "v0.0.1-hotfix",
			wantNewTag: "v0.0.2",
		},
		{
			name: "rc hotfix with previous hotfix",
			rawTags: []string{
				"v0.0.1-hotfix",
			},
			isRelease:  false,
			isHotfix:   true,
			wantOldTag: "v0.0.1-hotfix",
			wantNewTag: "v0.0.2-RC1-hotfix",
		},
		{
			name: "rc hotfix with previous rc hotfix",
			rawTags: []string{
				"v0.0.1-RC1-hotfix",
			},
			isRelease:  false,
			isHotfix:   true,
			wantOldTag: "v0.0.1-RC1-hotfix",
			wantNewTag: "v0.0.1-RC2-hotfix",
		},
	}

	for _, tc := range tests {
		t.Run(tc.name, func(t *testing.T) {
			gotOldTag, gotNewTag := genNewTag(tc.rawTags, tc.isRelease, tc.isReleaseMinor, tc.isHotfix)
			assert.Equal(t, tc.wantOldTag, gotOldTag)
			assert.Equal(t, tc.wantNewTag, gotNewTag)
		})
	}
}
