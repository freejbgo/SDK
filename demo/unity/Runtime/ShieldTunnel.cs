// Shield SDK — Unity thin binding (P917). Copy into your Assets/Scripts.
// Requires gomobile mobile.Shield in Plugins (see demo/unity/README.md).

using System;
using UnityEngine;

public static class ShieldTunnel
{
    public const int CodeOk = 150;
    public const int CodeNetwork = 0;
    public const int CodeBadKey = 170;
    public const int CodeNoInstanceID = 2;

#if UNITY_ANDROID && !UNITY_EDITOR
    static AndroidJavaObject Shield() => new AndroidJavaObject("mobile.Shield");
#endif

    public static void SetAutoChangeLocalPort(bool enabled)
    {
#if UNITY_ANDROID && !UNITY_EDITOR
        Shield().Call("setAutoChangeLocalPort", enabled);
#elif UNITY_IOS && !UNITY_EDITOR
        // iOS: bind exports MobileShield — wire via __Internal or generated wrapper if you add one.
        Debug.LogWarning("ShieldTunnel: iOS SetAutoChangeLocalPort — use native plugin or Swift bridge.");
#else
        Debug.Log("ShieldTunnel: stub SetAutoChangeLocalPort");
#endif
    }

    public static int ClinkStart(string key)
    {
        if (string.IsNullOrWhiteSpace(key)) return CodeBadKey;
#if UNITY_ANDROID && !UNITY_EDITOR
        return Shield().Call<int>("clinkInit", key);
#else
        Debug.LogWarning("ShieldTunnel: ClinkStart only on device build with AAR.");
        return -1;
#endif
    }

    public static int Init(string instanceId, string key)
    {
#if UNITY_ANDROID && !UNITY_EDITOR
        return Shield().Call<int>("init", instanceId, key);
#else
        return -1;
#endif
    }

    public static int Stop()
    {
#if UNITY_ANDROID && !UNITY_EDITOR
        return Shield().Call<int>("stop");
#else
        return 0;
#endif
    }

    public static int LocalPort(int ruleIndex)
    {
#if UNITY_ANDROID && !UNITY_EDITOR
        return Shield().Call<int>("localPort", ruleIndex);
#else
        return 0;
#endif
    }

    public static int ResolveListenPort(string ip, int configuredPort)
    {
#if UNITY_ANDROID && !UNITY_EDITOR
        return Shield().Call<int>("resolveListenPort", ip ?? "127.0.0.1", configuredPort);
#else
        return configuredPort;
#endif
    }
}
