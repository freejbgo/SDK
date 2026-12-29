/* Reference only — production exports come from go build -buildmode=c-shared ./cmd/clinkdll.
 * Symbol names align with legacy ClinkAPI.h; semantics differ where noted in docs/sdk-core-v2-clink.md.
 */
#ifndef CLINK_API_REFERENCE_H
#define CLINK_API_REFERENCE_H

#include <stdint.h>

#ifdef _WIN32
#define CLINKAPI_API __declspec(dllexport)
#else
#define CLINKAPI_API
#endif

#ifdef __cplusplus
extern "C" {
#endif

CLINKAPI_API int clinkStart(const char *key);
CLINKAPI_API int clinkStop(void);
CLINKAPI_API int dunGetRunState(void);
CLINKAPI_API void dunSetAutoChangePort(int val);
CLINKAPI_API uint32_t dunGetClientIP(uintptr_t conn);
/* P913: 16-byte network-order address; returns 16 or 0. Not in legacy public clink headers; this repo extends the API. */
CLINKAPI_API int dunGetClientIPv6(uintptr_t conn, unsigned char *buf, int buflen);
CLINKAPI_API int dunGetCurrentTCPPort(const char *ip, int port);
CLINKAPI_API int dunGetCurrentUDPPort(const char *ip, int port);
CLINKAPI_API void setPortConflictAlert(int val);

#ifdef __cplusplus
}
#endif

#endif
