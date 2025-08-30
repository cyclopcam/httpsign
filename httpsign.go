package httpsign

import (
	"bytes"
	"io"
	"net/http"
	"sort"
)

// Canonicalize a message that is being sent.
// The body may be nil.
func CanonicalizeSender(r *http.Request, body []byte) []byte {
	canonicalized := bytes.Buffer{}
	canonicalized.WriteString(r.Method)
	canonicalized.WriteString("\n")
	canonicalized.WriteString(r.URL.Path)
	canonicalized.WriteString("\n")
	keys := []string{}
	for k := range r.URL.Query() {
		keys = append(keys, k)
	}
	sort.Strings(keys)
	for _, k := range keys {
		canonicalized.WriteString(k + ":" + r.URL.Query().Get(k) + "\n")
	}
	canonicalized.WriteString("\n")
	canonicalized.WriteString(r.URL.Fragment)
	canonicalized.WriteString("\n")
	if body != nil {
		canonicalized.Write(body)
	}
	canonicalized.WriteString("\n")
	return canonicalized.Bytes()
}

// Canonicalize a message that is being received.
// We read the entire body, and replace r.Body with a bytes.Reader
func CanonicalizeReceiver(r *http.Request) ([]byte, error) {
	var body []byte
	if r.Body != nil {
		var err error
		body, err = io.ReadAll(r.Body)
		if err != nil {
			return nil, err
		}
		r.Body = io.NopCloser(bytes.NewReader(body))
	}
	return CanonicalizeSender(r, body), nil
}
