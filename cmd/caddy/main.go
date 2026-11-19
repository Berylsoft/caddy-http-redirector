// Command caddy builds a Caddy server with the redirector module compiled in.
// It is only for local development and testing; production builds should use
// xcaddy with this module:
//
//	xcaddy build --with github.com/Berylsoft/caddy-http-redirector
package main

import (
	_ "github.com/Berylsoft/caddy-http-redirector"
	caddycmd "github.com/caddyserver/caddy/v2/cmd"
	_ "github.com/caddyserver/caddy/v2/modules/standard"
)

func main() {
	caddycmd.Main()
}
