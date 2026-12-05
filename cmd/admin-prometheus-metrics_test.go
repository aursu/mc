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
	"encoding/json"
	"strings"
	"testing"
)

// `mc admin prometheus metrics --json` parses the server's text format
// with madmin.ParsePrometheusResults, which panicked on a zero
// expfmt.TextParser from prometheus/common v0.66 on (fork/notes/15).
func TestPrometheusMetricsJSON(t *testing.T) {
	const text = `# HELP minio_cluster_capacity_raw_free_bytes Total free capacity online in the cluster
# TYPE minio_cluster_capacity_raw_free_bytes gauge
minio_cluster_capacity_raw_free_bytes{server="127.0.0.1:9000"} 1.2e+10
`
	out := prometheusMetricsReader{Reader: strings.NewReader(text)}.JSON()
	if !json.Valid([]byte(out)) {
		t.Fatalf("not JSON: %s", out)
	}
	for _, want := range []string{"minio_cluster_capacity_raw_free_bytes", "127.0.0.1:9000", "1.2e+10"} {
		if !strings.Contains(out, want) {
			t.Errorf("%q missing from %s", want, out)
		}
	}
}
