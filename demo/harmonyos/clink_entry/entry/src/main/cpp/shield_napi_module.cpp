#include "napi/native_api.h"
#include <cstring>

extern "C" {
int shield_harmony_clink_init(const char *key);
int shield_harmony_stop(void);
int shield_harmony_local_port(void);
}

static napi_value NapiClinkInit(napi_env env, napi_callback_info info) {
  size_t argc = 1;
  napi_value args[1];
  napi_get_cb_info(env, info, &argc, args, nullptr, nullptr);

  size_t len = 0;
  napi_status status = napi_get_value_string_utf8(env, args[0], nullptr, 0, &len);
  if (status != napi_ok || len == 0) {
    napi_value ret;
    napi_create_int32(env, 170, &ret);
    return ret;
  }

  char *buf = new char[len + 1];
  napi_get_value_string_utf8(env, args[0], buf, len + 1, &len);
  int code = shield_harmony_clink_init(buf);
  delete[] buf;

  napi_value ret;
  napi_create_int32(env, code, &ret);
  return ret;
}

static napi_value NapiLocalPort(napi_env env, napi_callback_info info) {
  (void)info;
  int port = shield_harmony_local_port();
  napi_value ret;
  napi_create_int32(env, port, &ret);
  return ret;
}

static napi_value NapiStop(napi_env env, napi_callback_info info) {
  (void)info;
  int code = shield_harmony_stop();
  napi_value ret;
  napi_create_int32(env, code, &ret);
  return ret;
}

EXTERN_C_START
static napi_value Init(napi_env env, napi_value exports) {
  napi_property_descriptor desc[] = {
      {"clinkInit", nullptr, NapiClinkInit, nullptr, nullptr, nullptr, napi_default, nullptr},
      {"localPort", nullptr, NapiLocalPort, nullptr, nullptr, nullptr, napi_default, nullptr},
      {"stop", nullptr, NapiStop, nullptr, nullptr, nullptr, napi_default, nullptr},
  };
  napi_define_properties(env, exports, sizeof(desc) / sizeof(desc[0]), desc);
  return exports;
}
EXTERN_C_END

static napi_module g_module = {
    .nm_version = 1,
    .nm_flags = 0,
    .nm_filename = nullptr,
    .nm_register_func = Init,
    .nm_modname = "shieldtunnel",
    .nm_priv = ((void *)0),
    .reserved = {0},
};

extern "C" __attribute__((constructor)) void RegisterShieldTunnelModule(void) {
  napi_module_register(&g_module);
}
