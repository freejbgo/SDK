// Shield SDK — Unity thin binding (P917/P918). See demo/unity/README.md.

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

#if UNITY_IOS && !UNITY_EDITOR
    [System.Runtime.InteropServices.DllImport("__Internal")]
    private static extern int shield_unity_clink_init(string key);

    [System.Runtime.InteropServices.DllImport("__Internal")]
    private static extern int shield_unity_init(string instanceId, string key);

    [System.Runtime.InteropServices.DllImport("__Internal")]
    private static extern int shield_unity_stop();

    [System.Runtime.InteropServices.DllImport("__Internal")]
    private static extern int shield_unity_local_port(int index);

    [System.Runtime.InteropServices.DllImport("__Internal")]
    private static extern int shield_unity_resolve_listen_port(string ip, int port);

    [System.Runtime.InteropServices.DllImport("__Internal")]
    private static extern void shield_unity_set_auto_change_local_port(int enabled);
#endif

    public static void SetAutoChangeLocalPort(bool enabled)
    {
#if UNITY_ANDROID && !UNITY_EDITOR
        Shield().Call("setAutoChangeLocalPort", enabled);
#elif UNITY_IOS && !UNITY_EDITOR
        shield_unity_set_auto_change_local_port(enabled ? 1 : 0);
#else
        Debug.Log("ShieldTunnel: stub SetAutoChangeLocalPort");
#endif
    }

    public static int ClinkStart(string key)
    {
        if (string.IsNullOrWhiteSpace(key)) return CodeBadKey;
#if UNITY_ANDROID && !UNITY_EDITOR
        return Shield().Call<int>("clinkInit", key);
#elif UNITY_IOS && !UNITY_EDITOR
        return shield_unity_clink_init(key);
#else
        Debug.LogWarning("ShieldTunnel: ClinkStart needs device build + native libs.");
        return -1;
#endif
    }

    public static int Init(string instanceId, string key)
    {
#if UNITY_ANDROID && !UNITY_EDITOR
        return Shield().Call<int>("init", instanceId, key);
#elif UNITY_IOS && !UNITY_EDITOR
        return shield_unity_init(instanceId, key);
#else
        return -1;
#endif
    }

    public static int Stop()
    {
#if UNITY_ANDROID && !UNITY_EDITOR
        return Shield().Call<int>("stop");
#elif UNITY_IOS && !UNITY_EDITOR
        return shield_unity_stop();
#else
        return 0;
#endif
    }

    public static int LocalPort(int ruleIndex)
    {
#if UNITY_ANDROID && !UNITY_EDITOR
        return Shield().Call<int>("localPort", ruleIndex);
#elif UNITY_IOS && !UNITY_EDITOR
        return shield_unity_local_port(ruleIndex);
#else
        return 0;
#endif
    }

    public static int ResolveListenPort(string ip, int configuredPort)
    {
#if UNITY_ANDROID && !UNITY_EDITOR
        return Shield().Call<int>("resolveListenPort", ip ?? "127.0.0.1", configuredPort);
#elif UNITY_IOS && !UNITY_EDITOR
        return shield_unity_resolve_listen_port(ip ?? "127.0.0.1", configuredPort);
#else
        return configuredPort;
#endif
    }
}
