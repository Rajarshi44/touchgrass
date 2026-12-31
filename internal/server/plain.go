package server

import (
	"context"
	"errors"
	"net"
	"net/url"
)

// plain says a failed connection in words a person can act on. Every other error is
// already written for people.
func plain(err error) string {
	var u *url.Error
	if !errors.As(err, &u) {
		return err.Error()
	}
	host := u.URL
	if p, e := url.Parse(u.URL); e == nil && p.Hostname() != "" {
		host = p.Hostname()
	}
	var op *net.OpError
	var dns *net.DNSError
	switch {
	case errors.Is(err, context.Canceled):
		return "Stopped before it finished."
	case u.Timeout():
		return host + " took too long to answer. Try again in a minute."
	case host == "localhost" || host == "127.0.0.1" || host == "::1":
		return "Nothing answers at " + u.URL + ". Is that program running?"
	case errors.As(err, &dns) || errors.As(err, &op):
		return "Could not reach " + host + ". Check your internet connection and try again."
	}
	return err.Error()
}
