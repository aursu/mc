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
	"strings"
	"testing"

	"github.com/minio/pkg/v3/policy"
)

// mc parses a policy document itself before it sends it (access key create
// and edit with --policy) and when it prints one (svcacct info, sts-info
// with --policy). It must accept every action the aursu/minio server
// accepts. See fork/notes/22-minio-pkg-fork.md.
func TestPolicyParseServerActions(t *testing.T) {
	for _, action := range []string{
		"s3:ForceDeleteObject",
		"s3:ForceDeleteBucket",
	} {
		t.Run(action, func(t *testing.T) {
			doc := `{"Version":"2012-10-17","Statement":[{"Effect":"Allow","Action":["` +
				action + `"],"Resource":["arn:aws:s3:::bucket/*"]}]}`
			p, err := policy.ParseConfig(strings.NewReader(doc))
			if err != nil {
				t.Fatalf("ParseConfig: %v", err)
			}
			if p.IsEmpty() {
				t.Fatal("policy parsed as empty")
			}
		})
	}
}
