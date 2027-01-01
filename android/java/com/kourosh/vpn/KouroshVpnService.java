package com.kourosh.vpn;

import android.app.Notification;
import android.app.NotificationChannel;
import android.app.NotificationManager;
import android.app.PendingIntent;
import android.content.Intent;
import android.net.VpnService;
import android.os.Build;
import android.os.ParcelFileDescriptor;

/**
 * VpnService that routes all device traffic into the TUN interface. The Go
 * core reads the TUN fd, runs tun2socks (gVisor netstack) and sends every TCP
 * and UDP flow through the selected method (xray-core outbound, chained
 * protocols or the Kourosh-53 hybrid).
 *
 * The app excludes itself from the VPN so the core's own sockets always go out
 * directly and never loop back into the tunnel.
 */
public class KouroshVpnService extends VpnService {
    public static final String ACTION_CONNECT = "com.kourosh.vpn.CONNECT";
    public static final String ACTION_DISCONNECT = "com.kourosh.vpn.DISCONNECT";
    private static final String CHANNEL_ID = "kourosh_vpn";
    private static final int NOTIF_ID = 1101;

    private ParcelFileDescriptor pfd;
    private Thread starter;

    @Override
    public int onStartCommand(Intent intent, int flags, int startId) {
        String action = intent != null && intent.getAction() != null ? intent.getAction() : ACTION_CONNECT;
        if (ACTION_DISCONNECT.equals(action)) {
            disconnect();
            return START_NOT_STICKY;
        }
        connect();
        return START_STICKY;
    }

    private synchronized void connect() {
        if (pfd != null) {
            return;
        }
        try {
            Builder b = new Builder();
            b.setSession("کوروش بزرگ");
            b.addAddress("10.10.0.2", 30);
            b.addRoute("0.0.0.0", 0);
            b.addDnsServer("1.1.1.1");
            b.addDnsServer("8.8.8.8");
            b.setMtu(1500);
            try {
                b.addDisallowedApplication(getPackageName());
            } catch (Exception ignored) {
            }
            pfd = b.establish();
            if (pfd == null) {
                stopSelf();
                return;
            }
            startForeground(NOTIF_ID, buildNotification());
            final int fd = pfd.getFd();
            starter = new Thread(new Runnable() {
                public void run() {
                    String result = Core.nativeConnect(fd, "");
                    if (result == null || !result.contains("\"ok\":true")) {
                        disconnect();
                    }
                }
            }, "kourosh-connect");
            starter.start();
        } catch (Exception e) {
            closeQuietly();
            stopSelf();
        }
    }

    private synchronized void disconnect() {
        try {
            Core.nativeStop();
        } catch (Throwable ignored) {
        }
        closeQuietly();
        stopForeground(true);
        stopSelf();
    }

    private void closeQuietly() {
        if (pfd != null) {
            try {
                pfd.close();
            } catch (Exception ignored) {
            }
            pfd = null;
        }
    }

    private Notification buildNotification() {
        NotificationManager nm = (NotificationManager) getSystemService(NOTIFICATION_SERVICE);
        if (Build.VERSION.SDK_INT >= Build.VERSION_CODES.O) {
            NotificationChannel ch = new NotificationChannel(CHANNEL_ID, "کوروش بزرگ", NotificationManager.IMPORTANCE_LOW);
            nm.createNotificationChannel(ch);
        }
        Intent open = new Intent(this, MainActivity.class);
        PendingIntent pi = PendingIntent.getActivity(this, 0, open, PendingIntent.FLAG_UPDATE_CURRENT | PendingIntent.FLAG_IMMUTABLE);
        Notification.Builder nb;
        if (Build.VERSION.SDK_INT >= Build.VERSION_CODES.O) {
            nb = new Notification.Builder(this, CHANNEL_ID);
        } else {
            nb = new Notification.Builder(this);
        }
        return nb.setContentTitle("کوروش بزرگ")
                .setContentText("اتصال فعال است — ترافیک از تونل عبور می‌کند")
                .setSmallIcon(android.R.drawable.ic_lock_lock)
                .setContentIntent(pi)
                .setOngoing(true)
                .build();
    }

    @Override
    public void onRevoke() {
        disconnect();
        super.onRevoke();
    }

    @Override
    public void onDestroy() {
        disconnect();
        super.onDestroy();
    }
}
