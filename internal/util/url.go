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

// RedactedValue replaces values that are omitted from log and error output.
const RedactedValue = "REDACTED"

// RedactURL returns rawURL with any userinfo removed and every query and
// fragment-query value replaced by RedactedValue, so that it can be written to
// logs and error messages. Scheme, host, port, path and query keys are kept.
// Strings without userinfo or query are returned unchanged. If rawURL cannot be
// parsed and contains '@' or '?', RedactedValue is returned.
func RedactURL(rawURL string) string {
	if !strings.ContainsAny(rawURL, "@?") {
		return rawURL
	}
	u, err := url.Parse(rawURL)
	if err != nil {
		return RedactedValue
	}
	const syntheticScheme = "http://"
	addedScheme := false
	if u.User == nil && u.Host == "" && strings.Contains(u.Opaque, "@") {
		// Scheme-less values such as "user:pass@proxy:3128" (accepted by Go's
		// HTTP proxy parser) parse as scheme + opaque instead of userinfo + host.
		u2, err := url.Parse(syntheticScheme + rawURL)
		if err != nil || u2.Host == "" {
			return RedactedValue
		}
		u = u2
		addedScheme = true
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
	out := u.String()
	if addedScheme {
		return strings.TrimPrefix(out, syntheticScheme)
	}
	return out
}

// RedactURLsInString applies RedactURL to s if it looks like an absolute URL
// (contains "://"), and returns it unchanged otherwise. It is meant for single
// values such as flags or arguments, not free text: if s also contains '@' or
// '?' but cannot be parsed, the whole value is replaced with RedactedValue so
// that nothing sensitive is printed.
func RedactURLsInString(s string) string {
	if !strings.Contains(s, "://") {
		return s
	}
	return RedactURL(s)
}

// RedactURLError removes userinfo and query values from the URL carried by a
// *url.Error in err, so that the returned error can be logged (call before
// formatting with fmt.Errorf). The error chain is otherwise preserved.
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
