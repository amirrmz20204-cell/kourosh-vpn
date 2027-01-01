package com.kourosh.vpn;

/** Native bridge to the Go core (libkourosh.so). */
public final class Core {
    static {
        System.loadLibrary("kourosh");
    }

    private Core() {}

    public static native String nativeSearch(String requestJson);
    public static native String nativeConnect(int fd, String configJson);
    public static native void nativeStop();
    public static native String nativeStatus();
    public static native String nativeLogs();
}
