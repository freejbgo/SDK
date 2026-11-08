// P926 — link mobile.Shield when shield-mobile.aar / libgojni.so is added to entry/libs (see README).

static int call_clink_init(const char *key) {
  (void)key;
  // JNI to mobile.Shield.clinkInit — enable after embedding gomobile AAR/so.
  return 0;
}

static int call_stop(void) {
  return 0;
}

static int call_local_port(void) {
  return 0;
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
