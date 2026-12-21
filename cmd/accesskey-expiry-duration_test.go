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
	"flag"
	"testing"
	"time"

	"github.com/minio/cli"
)

// --expiry-duration takes days and weeks too; before fork note 24 "7d" was
// read as 0, a key without expiry. Values that do not parse end mc with
// an error (fatalIf), which a unit test cannot catch; the release check
// runs them against the binary.
func TestExpiryDuration(t *testing.T) {
	for _, tc := range []struct {
		val  string
		want time.Duration
	}{
		{"", 0},
		{"24h", 24 * time.Hour},
		{"90m", 90 * time.Minute},
		{"7d", 7 * 24 * time.Hour},
		{"1w", 7 * 24 * time.Hour},
		{"1d12h", 36 * time.Hour},
	} {
		set := flag.NewFlagSet("test", flag.ContinueOnError)
		set.String("expiry-duration", "", "")
		if tc.val != "" {
			if err := set.Set("expiry-duration", tc.val); err != nil {
				t.Fatal(err)
			}
		}
		if got := expiryDuration(cli.NewContext(nil, set, nil)); got != tc.want {
			t.Errorf("--expiry-duration %q: got %v, want %v", tc.val, got, tc.want)
		}
	}
}
