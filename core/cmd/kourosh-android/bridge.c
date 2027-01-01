#include <jni.h>
#include <stdlib.h>

extern char *KSearch(char *req);
extern char *KConnect(int fd, char *cfg);
extern int KStop(void);
extern char *KStatus(void);
extern char *KLogs(void);
extern void KFree(void *p);

static jstring toJString(JNIEnv *env, char *c) {
    if (c == NULL) return NULL;
    jstring out = (*env)->NewStringUTF(env, c);
    KFree(c);
    return out;
}

JNIEXPORT jstring JNICALL Java_com_kourosh_vpn_Core_nativeSearch(JNIEnv *env, jclass cls, jstring req) {
    (void)cls;
    const char *s = (*env)->GetStringUTFChars(env, req, NULL);
    if (s == NULL) return NULL;
    char *r = KSearch((char *)s);
    (*env)->ReleaseStringUTFChars(env, req, s);
    return toJString(env, r);
}

JNIEXPORT jstring JNICALL Java_com_kourosh_vpn_Core_nativeConnect(JNIEnv *env, jclass cls, jint fd, jstring cfg) {
    (void)cls;
    const char *s = (*env)->GetStringUTFChars(env, cfg, NULL);
    if (s == NULL) return NULL;
    char *r = KConnect((int)fd, (char *)s);
    (*env)->ReleaseStringUTFChars(env, cfg, s);
    return toJString(env, r);
}

JNIEXPORT void JNICALL Java_com_kourosh_vpn_Core_nativeStop(JNIEnv *env, jclass cls) {
    (void)env; (void)cls;
    KStop();
}

JNIEXPORT jstring JNICALL Java_com_kourosh_vpn_Core_nativeStatus(JNIEnv *env, jclass cls) {
    (void)cls;
    return toJString(env, KStatus());
}

JNIEXPORT jstring JNICALL Java_com_kourosh_vpn_Core_nativeLogs(JNIEnv *env, jclass cls) {
    (void)cls;
    return toJString(env, KLogs());
}
