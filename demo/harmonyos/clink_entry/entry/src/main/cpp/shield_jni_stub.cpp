// P926/P931 — default stub; with JNI link shield_jni_mobile.cpp (see shield_jni_mobile.cpp.example).

extern int shield_mobile_jni_clink_init(const char *key);
extern int shield_mobile_jni_stop(void);
extern int shield_mobile_jni_local_port(void);

static int call_clink_init(const char *key) {
  return shield_mobile_jni_clink_init(key);
}

static int call_stop(void) {
  return shield_mobile_jni_stop();
}

static int call_local_port(void) {
  return shield_mobile_jni_local_port();
}

extern "C" {

int shield_harmony_clink_init(const char *key) {
  if (key == nullptr || key[0] == '\0') {
    return 170;
  }
  return call_clink_init(key);
}

int shield_harmony_stop(void) {
  return call_stop();
}

int shield_harmony_local_port(void) {
  return call_local_port();
}

} // extern "C"
