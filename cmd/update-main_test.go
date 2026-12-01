// Copyright (c) 2015-2026 MinIO, Inc.
//
// This file is part of MinIO Object Storage stack
//
// This program is free software: you can redistribute it and/or modify
// it under the terms of the GNU Affero General Public License as published by
// the Free Software Foundation, either version 3 of the License, or
// (at your option) any later version.
//
// This program is distributed in the hope that it will be useful
// but WITHOUT ANY WARRANTY; without even the implied warranty of
// MERCHANTABILITY or FITNESS FOR A PARTICULAR PURPOSE.  See the
// GNU Affero General Public License for more details.
//
// You should have received a copy of the GNU Affero General Public License
// along with this program.  If not, see <http://www.gnu.org/licenses/>.

package cmd

import (
	"runtime"
	"testing"
)

// The release information file names the release; only the fork's tag form
// is accepted, because the tag goes into the download URL.
func TestParseReleaseDataTag(t *testing.T) {
	const sha = "8391b5633bc36ba13e7e3f493133c5308859b00407cc94e670fbfca25bc80e16"
	for _, tc := range []struct {
		data, tag string
		ok        bool
	}{
		{sha + " mc.RELEASE.2026-12-01T08-16-46Z.aursu.3", "RELEASE.2026-12-01T08-16-46Z.aursu.3", true},
		{sha + "  mc.RELEASE.2025-08-13T08-35-41Z\n", "RELEASE.2025-08-13T08-35-41Z", true},
		{sha + " mc.RELEASE.2026-12-01T08-16-46Z.aursu.3/../../x", "", false},
		{sha + " mc.RELEASE.2026-12-01T08-16-46Z.a.b.c", "", false},
		{sha + " minio.RELEASE.2026-12-01T08-16-46Z.aursu.3", "", false},
		{sha + " mc.RELEASE.yesterday", "", false},
	} {
		_, _, tag, err := parseReleaseData(tc.data)
		if tc.ok != (err == nil) {
			t.Errorf("%q: error %v, want ok=%v", tc.data, err, tc.ok)
			continue
		}
		if tc.ok && tag != tc.tag {
			t.Errorf("%q: tag %q, want %q", tc.data, tag, tc.tag)
		}
	}
}

// The binary comes from the GitHub Release by default, from next to a custom
// release information file otherwise; in a container, the update is a pull
// of the fork's image.
func TestGetDownloadURL(t *testing.T) {
	const tag = "RELEASE.2026-12-01T08-16-46Z.aursu.3"
	if IsDocker() {
		if got, want := getDownloadURL("", tag), "docker pull ghcr.io/aursu/mc:"+tag; got != want {
			t.Errorf("in a container: %q, want %q", got, want)
		}
		return
	}
	for _, tc := range []struct{ custom, want string }{
		{"", "https://github.com/aursu/mc/releases/download/" + tag + "/mc-" + runtime.GOOS + "-" + runtime.GOARCH},
		{"https://mirror.example/client/mc/release/linux-amd64/mc.sha256sum", "https://mirror.example/client/mc/release/linux-amd64/mc." + tag},
	} {
		if got := getDownloadURL(tc.custom, tag); got != tc.want {
			t.Errorf("custom %q: %q, want %q", tc.custom, got, tc.want)
		}
	}
}

// The default release information file is on the fork's site.
func TestReleaseInfoURL(t *testing.T) {
	want := "https://aursu.github.io/client/mc/release/" + runtime.GOOS + "-" + runtime.GOARCH + "/mc.sha256sum"
	if runtime.GOOS != "windows" && mcReleaseInfoURL != want && mcReleaseInfoURL != mcReleaseURL+"mc.fips.sha256sum" {
		t.Errorf("mcReleaseInfoURL %q, want %q", mcReleaseInfoURL, want)
	}
}
