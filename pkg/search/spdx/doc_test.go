// Copyright 2023 Interlynk.io
//
// Licensed under the Apache License, Version 2.0 (the "License");
// you may not use this file except in compliance with the License.
// You may obtain a copy of the License at
//
//     http://www.apache.org/licenses/LICENSE-2.0
//
// Unless required by applicable law or agreed to in writing, software
// distributed under the License is distributed on an "AS IS" BASIS,
// WITHOUT WARRANTIES OR CONDITIONS OF ANY KIND, either express or implied.
// See the License for the specific language governing permissions and
// limitations under the License.

package spdx

import (
	"context"
	"strings"
	"testing"

	"github.com/interlynk-io/sbomgr/pkg/detect"
	"github.com/interlynk-io/sbomgr/pkg/search/options"
)

// searchOpts is a stub of options.SearchOptions carrying only the fields the
// match engine reads.
type searchOpts struct {
	name       string
	regexp     bool
	ignoreCase bool
}

func (s searchOpts) IsRegularExp() bool       { return s.regexp }
func (s searchOpts) Context() context.Context { return context.Background() }
func (s searchOpts) RootPath() string         { return "" }
func (s searchOpts) DoIgnoreCase() bool       { return s.ignoreCase }
func (s searchOpts) DoInverseMatch() bool     { return false }
func (s searchOpts) DoDirectDeps() bool       { return false }
func (s searchOpts) DoLicense() bool          { return false }
func (s searchOpts) BeQuiet() bool            { return false }
func (s searchOpts) DoFilename() bool         { return false }
func (s searchOpts) DoJson() bool             { return false }
func (s searchOpts) DoPrintErrors() bool      { return false }
func (s searchOpts) DoCount() bool            { return false }
func (s searchOpts) DoStats() bool            { return false }
func (s searchOpts) DoRecurse() bool          { return false }
func (s searchOpts) SpdxOnly() bool           { return false }
func (s searchOpts) CdxOnly() bool            { return false }
func (s searchOpts) CpuToUse() int            { return 1 }
func (s searchOpts) SearchName() string       { return s.name }
func (s searchOpts) SearchCPE() string        { return "" }
func (s searchOpts) SearchPURL() string       { return "" }
func (s searchOpts) SearchHash() string       { return "" }

// mixedCaseName carries a package name with upper case characters, which is
// normal for Go module paths.
const mixedCaseName = `{
  "spdxVersion": "SPDX-2.3",
  "dataLicense": "CC0-1.0",
  "SPDXID": "SPDXRef-DOCUMENT",
  "name": "test-doc",
  "documentNamespace": "https://interlynk.io/test",
  "creationInfo": {"created": "2022-12-14T09:10:44.698186Z", "creators": ["Tool: test"]},
  "packages": [
    {
      "SPDXID": "SPDXRef-Package-semver",
      "name": "github.com/Masterminds/semver/v3",
      "versionInfo": "3.1.1",
      "filesAnalyzed": false
    }
  ]
}`

func searchNames(t *testing.T, doc string, opts searchOpts) []int {
	t.Helper()
	ro := options.NewRuntimeOptions()
	ro.SbomFileFormat = detect.FileFormatJSON
	ro.File = strings.NewReader(doc)

	d, err := loadDoc(ro, opts)
	if err != nil {
		t.Fatal(err)
	}
	return d.searchPackages()
}

func TestIgnoreCaseWithRegexp(t *testing.T) {
	t.Run("upper case pattern matches with ignore-case", func(t *testing.T) {
		got := searchNames(t, mixedCaseName, searchOpts{name: "Masterminds", regexp: true, ignoreCase: true})
		if len(got) != 1 {
			t.Errorf("expected 1 match for \"Masterminds\", got %d", len(got))
		}
	})

	t.Run("lower case pattern still matches with ignore-case", func(t *testing.T) {
		got := searchNames(t, mixedCaseName, searchOpts{name: "masterminds", regexp: true, ignoreCase: true})
		if len(got) != 1 {
			t.Errorf("expected 1 match for \"masterminds\", got %d", len(got))
		}
	})

	t.Run("case is still honoured without ignore-case", func(t *testing.T) {
		got := searchNames(t, mixedCaseName, searchOpts{name: "masterminds", regexp: true})
		if len(got) != 0 {
			t.Errorf("expected no match for a case-sensitive search, got %d", len(got))
		}
	})
}
