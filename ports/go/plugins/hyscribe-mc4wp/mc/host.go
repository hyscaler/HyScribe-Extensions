// SPDX-License-Identifier: AGPL-3.0-or-later

package mc

// Host is what the plugin asks of WordPress. The component answers it
// through the SDK; go test answers it from the values PHP recorded.
type Host interface {
	// Call answers a WordPress function by its name, and user_property,
	// post_property and cookie for the user's, the post's and a cookie's value.
	Call(name string, args ...Value) Value
	// Time is time().
	Time() int64
	// Filter applies the other extensions' callbacks on a hook the plugin
	// fires; Action runs them.
	Filter(hook string, v Value, args ...Value) Value
	Action(hook string, args ...Value)
	// Send is wp_remote_request(): err is set where PHP answers a WP_Error.
	Send(r Request) (Response, error)
	// Transient, SetTransient and DeleteTransient are the transient API.
	Transient(name string) (Value, bool)
	SetTransient(name string, v Value, ttl int64)
	DeleteTransient(name string)
}

// Request is an outbound request as wp_remote_request() takes it.
type Request struct {
	Method, URL string
	Headers     [][2]string
	Body        string
	Timeout     int
}

// Response is what came back: the status and the body.
type Response struct {
	Status int
	Body   string
}

// Server is the part of $_SERVER the plugin reads.
type Server struct {
	UserAgent, RemoteAddr, RequestURI, Accept, AcceptLanguage string
}

// Req is the request being served.
type Req struct {
	Method string
	Post   *Array
	Get    *Array
	Server Server
}

// Request answers $_REQUEST as array_merge( $_GET, $_POST ) joins them.
func (r *Req) Request() *Array { return ArrayMerge(r.Get, r.Post) }
