// go:build ignore

#include <curl/curl.h>
#include <stdint.h>

#ifdef _WIN32
#include <winsock2.h>
#else
#include <errno.h>
#include <sys/select.h>
#endif

// Waits for the active socket on `curl` to become readable (for_write == 0)
// or writable (for_write == 1) for up to `timeout_ms` milliseconds.
// If timeout_ms < 0, waits indefinitely.
// Returns: 1 = ready, 0 = timed out, -1 = error.
static inline int curl_wait_socket(CURL* curl,
                                   int for_write,
                                   int64_t timeout_ms) {
  curl_socket_t sockfd = CURL_SOCKET_BAD;
  if (curl_easy_getinfo(curl, CURLINFO_ACTIVESOCKET, &sockfd) != CURLE_OK ||
      sockfd == CURL_SOCKET_BAD) {
    return -1;
  }

#ifndef _WIN32
  if (sockfd < 0 || sockfd >= FD_SETSIZE) {
    return -1;
  }
#endif

  fd_set fds;
  FD_ZERO(&fds);
  FD_SET(sockfd, &fds);

  struct timeval tv;
  struct timeval* tv_ptr = NULL;
  if (timeout_ms >= 0) {
    tv.tv_sec = (long)(timeout_ms / 1000);
    tv.tv_usec = (long)((timeout_ms % 1000) * 1000);
    tv_ptr = &tv;
  }

  int rc;
  for (;;) {
    rc = select((int)sockfd + 1, for_write ? NULL : &fds,
                for_write ? &fds : NULL, NULL, tv_ptr);
#ifndef _WIN32
    if (rc < 0 && errno == EINTR) {
      FD_ZERO(&fds);
      FD_SET(sockfd, &fds);
      continue;
    }
#endif
    break;
  }

  if (rc > 0)
    return 1;
  if (rc == 0)
    return 0;
  return -1;
}
