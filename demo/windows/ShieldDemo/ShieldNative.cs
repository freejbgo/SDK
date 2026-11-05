using System.Runtime.InteropServices;

namespace ShieldDemo;

internal static class ShieldNative
{
    private const string Lib = "shield";

    [DllImport(Lib, CallingConvention = CallingConvention.Cdecl, CharSet = CharSet.Ansi)]
    public static extern int Shield_Init(string instance, string key);

    [DllImport(Lib, CallingConvention = CallingConvention.Cdecl)]
    public static extern int Shield_Stop();

    [DllImport(Lib, CallingConvention = CallingConvention.Cdecl)]
    public static extern int Shield_State();

    [DllImport(Lib, CallingConvention = CallingConvention.Cdecl)]
    public static extern int Shield_LocalPort(int index);
}
