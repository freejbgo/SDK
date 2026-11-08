// Unity iOS native bridge (P918). Link ShieldMobile.xcframework (gomobile bind_ios.sh).
#import <Foundation/Foundation.h>

#if __has_include(<Mobile/Mobile.h>)
#import <Mobile/Mobile.h>
#define SHIELD_MOBILE 1
#else
#define SHIELD_MOBILE 0
#endif

static MobileShield *shieldInstance(void) {
#if SHIELD_MOBILE
  static MobileShield *s;
  static dispatch_once_t once;
  dispatch_once(&once, ^{
    s = [[MobileShield alloc] init];
  });
  return s;
#else
  return nil;
#endif
}

extern "C" {

int shield_unity_clink_init(const char *key) {
  if (key == NULL || key[0] == '\0') {
    return 170;
  }
#if SHIELD_MOBILE
  NSString *k = [NSString stringWithUTF8String:key];
  return (int)[shieldInstance() clinkInit:k];
#else
  return -1;
#endif
}

int shield_unity_init(const char *instanceId, const char *key) {
#if SHIELD_MOBILE
  NSString *i = instanceId ? [NSString stringWithUTF8String:instanceId] : @"";
  NSString *k = key ? [NSString stringWithUTF8String:key] : @"";
  return (int)[shieldInstance() init:i key:k];
#else
  return -1;
#endif
}

int shield_unity_stop(void) {
#if SHIELD_MOBILE
  return (int)[shieldInstance() stop];
#else
  return 0;
#endif
}

int shield_unity_local_port(int index) {
#if SHIELD_MOBILE
  return (int)[shieldInstance() localPort:index];
#else
  return 0;
#endif
}

int shield_unity_resolve_listen_port(const char *ip, int port) {
#if SHIELD_MOBILE
  NSString *h = ip ? [NSString stringWithUTF8String:ip] : @"127.0.0.1";
  return (int)[shieldInstance() resolveListenPort:h port:port];
#else
  return port;
#endif
}

void shield_unity_set_auto_change_local_port(int enabled) {
#if SHIELD_MOBILE
  [shieldInstance() setAutoChangeLocalPort:(enabled != 0)];
#endif
}

} // extern "C"
