package curl

import "solod.dev/so/c"

//so:include <curl/curl.h>

//so:embed wait_socket.c
var _ string

//so:extern
func curl_wait_socket(curl *curl, for_write c.Int, timeout_ms int64) c.Int

//so:extern CURL_GLOBAL_DEFAULT
const CURL_GLOBAL_DEFAULT = (1 << 0) | (1 << 1)

//so:extern CURLcode
type CURLcode int

//so:extern CURLE_AGAIN
const CURLE_AGAIN CURLcode = 1

//so:extern
func curl_global_init(int) CURLcode

//so:extern
func curl_easy_cleanup(*curl)

//so:extern
func curl_easy_init() *curl

//so:extern
func curl_easy_setopt(c *curl, opt any, value any)

//so:extern
func curl_easy_perform(*curl) CURLcode

type size_t = c.Size

//so:extern
func curl_easy_recv(curl *curl, buf *byte, size int, n *size_t) CURLcode

//so:extern
func curl_easy_send(curl *curl, buf *byte, size int, n *size_t) CURLcode

//so:extern CURLOPT_URL
const CURLOPT_URL = 0

//so:extern CURLOPT_CONNECT_ONLY
const CURLOPT_CONNECT_ONLY = 0

//so:extern CURLOPT_CONNECTTIMEOUT
const CURLOPT_CONNECTTIMEOUT = 0

//so:extern CURLOPT_TCP_NODELAY
const CURLOPT_TCP_NODELAY = 0

//so:extern CURLOPT_PROXY
const CURLOPT_PROXY = 0

//so:extern CURLOPT_NOSIGNAL
const CURLOPT_NOSIGNAL = 0

//so:extern CURL
type curl struct{}
