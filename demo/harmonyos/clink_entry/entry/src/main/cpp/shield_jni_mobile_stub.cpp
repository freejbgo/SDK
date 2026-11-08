// Default no-JVM stubs when shield_jni_mobile.cpp is not linked (P931).

extern "C" {

int shield_mobile_jni_clink_init(const char *key) {
  (void)key;
  return 0;
}

int shield_mobile_jni_stop(void) {
  return 0;
}

int shield_mobile_jni_local_port(void) {
  return 0;
}

} // extern "C"
