package server

import (
	"errors"
	"fmt"
	"net"
	"net/url"
	"strings"
	"testing"
)

func TestPlainErrors(t *testing.T) {
	dial := &net.OpError{Op: "dial", Net: "tcp", Err: errors.New("refused")}
	for _, c := range []struct {
		err  error
		want string
	}{
		{errors.New("say what to change"), "say what to change"},
		{fmt.Errorf("could not download: %w", &url.Error{Op: "Get", URL: "https://www.uscis.gov/a/b.csv", Err: dial}), "Could not reach www.uscis.gov."},
		{&url.Error{Op: "Post", URL: "http://127.0.0.1:11434/v1", Err: dial}, "Is that program running?"},
	} {
		if got := plain(c.err); !strings.Contains(got, c.want) || strings.Contains(got, "dial tcp") {
			t.Errorf("%v: %q", c.err, got)
		}
	}
}
