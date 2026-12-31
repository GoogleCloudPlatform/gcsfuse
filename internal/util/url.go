// Copyright 2026 Google LLC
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

package util

import (
	"errors"
	"net/url"
	"strings"
)

// RedactedValue replaces sensitive URL components in log and error output.
const RedactedValue = "REDACTED"

// RedactURL returns rawURL with any userinfo removed and every query (and
// fragment-query) value replaced by RedactedValue, keeping scheme, host, port,
// path, and query keys intact. Strings without '@' or '?' are returned
// unchanged; unparseable strings containing '@' or '?' return RedactedValue.
func RedactURL(rawURL string) string {
	if !strings.ContainsAny(rawURL, "@?") {
		return rawURL
	}
	u, err := url.Parse(rawURL)
	if err != nil {
		return RedactedValue
	}
	u.User = nil
	if u.RawQuery != "" || u.ForceQuery {
		u.RawQuery = redactQuery(u.RawQuery)
	}
	if u.Fragment != "" && strings.ContainsAny(u.Fragment, "@?") {
		// unix:// token URLs carry the request path and query in the fragment.
		u.RawFragment = ""
		u.Fragment = RedactURL(u.Fragment)
	}
	return u.String()
}

// RedactURLInString applies RedactURL to s if it looks like an absolute URL
// (contains "://"), returning s unchanged otherwise. It expects a single URL or
// a non-URL string and does not extract multiple URLs embedded in prose.
func RedactURLInString(s string) string {
	if !strings.Contains(s, "://") {
		return s
	}
	return RedactURL(s)
}

// RedactURLError removes userinfo and query values from the URL carried by a
// *url.Error in err while preserving the error chain.
func RedactURLError(err error) error {
	var urlErr *url.Error
	if errors.As(err, &urlErr) {
		urlErr.URL = RedactURL(urlErr.URL)
	}
	return err
}

func redactQuery(rawQuery string) string {
	values, err := url.ParseQuery(rawQuery)
	if err != nil {
		return RedactedValue
	}
	for k, vs := range values {
		for i := range vs {
			vs[i] = RedactedValue
		}
		values[k] = vs
	}
	return values.Encode()
}
