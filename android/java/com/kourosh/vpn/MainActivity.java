package com.kourosh.vpn;

import android.app.Activity;
import android.content.Intent;
import android.content.SharedPreferences;
import android.net.VpnService;
import android.os.Bundle;
import android.os.Handler;
import android.os.Looper;
import android.view.View;
import android.widget.ArrayAdapter;
import android.widget.Button;
import android.widget.EditText;
import android.widget.LinearLayout;
import android.widget.Spinner;
import android.widget.TextView;
import android.widget.Toast;

import org.json.JSONArray;
import org.json.JSONObject;

public class MainActivity extends Activity {
    private static final int REQ_VPN = 1001;

    private static final String[] COUNTRY_LABELS = {
            "خودکار (انتخاب خودکار)", "آلمان", "هلند", "فرانسه", "آمریکا", "انگلیس",
            "ترکیه", "فنلاند", "سوئد", "امارات", "ژاپن", "سنگاپور"};
    private static final String[] COUNTRY_CODES = {
            "", "DE", "NL", "FR", "US", "GB", "TR", "FI", "SE", "AE", "JP", "SG"};

    private SharedPreferences prefs;
    private EditText edtLinks, edtProxy;
    private Spinner spCountry;
    private Button btnSearch, btnConnect, btnDisconnect;
    private TextView txtStatus, txtBest, txtLogs;
    private LinearLayout cardBest;
    private final Handler handler = new Handler(Looper.getMainLooper());
    private boolean searching = false;
    private String lastLogs = "";

    @Override
    protected void onCreate(Bundle savedInstanceState) {
        super.onCreate(savedInstanceState);
        setContentView(R.layout.activity_main);
        prefs = getSharedPreferences("kourosh", MODE_PRIVATE);

        edtLinks = findViewById(R.id.edtLinks);
        edtProxy = findViewById(R.id.edtProxy);
        spCountry = findViewById(R.id.spCountry);
        btnSearch = findViewById(R.id.btnSearch);
        btnConnect = findViewById(R.id.btnConnect);
        btnDisconnect = findViewById(R.id.btnDisconnect);
        txtStatus = findViewById(R.id.txtStatus);
        txtBest = findViewById(R.id.txtBest);
        txtLogs = findViewById(R.id.txtLogs);
        cardBest = findViewById(R.id.cardBest);

        ArrayAdapter<String> adapter = new ArrayAdapter<>(this, android.R.layout.simple_spinner_item, COUNTRY_LABELS);
        adapter.setDropDownViewResource(android.R.layout.simple_spinner_dropdown_item);
        spCountry.setAdapter(adapter);

        edtLinks.setText(prefs.getString("links", ""));
        edtProxy.setText(prefs.getString("proxy", ""));
        spCountry.setSelection(prefs.getInt("country_pos", 0));

        String summary = prefs.getString("best_summary", "");
        if (!summary.isEmpty()) {
            cardBest.setVisibility(View.VISIBLE);
            txtBest.setText(summary);
        }

        btnSearch.setOnClickListener(new View.OnClickListener() {
            public void onClick(View v) { runSearch(); }
        });
        btnConnect.setOnClickListener(new View.OnClickListener() {
            public void onClick(View v) { requestConnect(); }
        });
        btnDisconnect.setOnClickListener(new View.OnClickListener() {
            public void onClick(View v) { stopVpn(); }
        });

        handler.postDelayed(poller, 600);
    }

    private final Runnable poller = new Runnable() {
        @Override
        public void run() {
            try {
                String st = Core.nativeStatus();
                boolean connected = st != null && st.contains("\"connected\":true");
                boolean running = st != null && st.contains("\"running\":true");
                if (connected) {
                    txtStatus.setText("● متصل — ترافیک از تونل عبور می‌کند");
                    txtStatus.setTextColor(0xFF39D353);
                    btnConnect.setVisibility(View.GONE);
                    btnDisconnect.setVisibility(View.VISIBLE);
                } else if (running) {
                    txtStatus.setText("● هسته فعال است — در حال برقراری تونل ...");
                    txtStatus.setTextColor(0xFFE8C15A);
                    btnConnect.setVisibility(View.VISIBLE);
                    btnDisconnect.setVisibility(View.GONE);
                } else {
                    txtStatus.setText("● وصل نیست");
                    txtStatus.setTextColor(0xFFB9CBBB);
                    btnConnect.setVisibility(View.VISIBLE);
                    btnDisconnect.setVisibility(View.GONE);
                }
                String logs = Core.nativeLogs();
                if (logs != null && !logs.equals(lastLogs)) {
                    lastLogs = logs;
                    txtLogs.setText(logs.isEmpty() ? "گزارشی موجود نیست." : logs);
                }
            } catch (Throwable ignored) {
            }
            handler.postDelayed(this, 1000);
        }
    };

    @Override
    protected void onDestroy() {
        handler.removeCallbacks(poller);
        super.onDestroy();
    }

    private void runSearch() {
        if (searching) {
            return;
        }
        searching = true;
        btnSearch.setEnabled(false);
        btnSearch.setText("در حال جستجو ...");
        final String linksRaw = edtLinks.getText().toString();
        final String proxy = edtProxy.getText().toString().trim();
        final int pos = spCountry.getSelectedItemPosition();
        final String country = pos >= 0 && pos < COUNTRY_CODES.length ? COUNTRY_CODES[pos] : "";

        prefs.edit().putString("links", linksRaw).putString("proxy", proxy).putInt("country_pos", Math.max(pos, 0)).apply();

        new Thread(new Runnable() {
            public void run() {
                String resultJson = null;
                String error = null;
                try {
                    JSONObject req = new JSONObject();
                    JSONArray links = new JSONArray();
                    for (String line : linksRaw.split("\n")) {
                        String s = line.trim();
                        if (!s.isEmpty()) {
                            links.put(s);
                        }
                    }
                    req.put("links", links);
                    req.put("external_proxy", proxy);
                    req.put("country", country);
                    req.put("real_test", true);
                    req.put("timeout_ms", 1400);
                    resultJson = Core.nativeSearch(req.toString());
                } catch (Throwable t) {
                    error = String.valueOf(t.getMessage());
                }
                final String rj = resultJson;
                final String err = error;
                runOnUiThread(new Runnable() {
                    public void run() {
                        searching = false;
                        btnSearch.setEnabled(true);
                        btnSearch.setText("جستجو");
                        if (rj == null) {
                            Toast.makeText(MainActivity.this, "خطا در جستجو: " + err, Toast.LENGTH_LONG).show();
                            return;
                        }
                        renderResult(rj);
                    }
                });
            }
        }, "kourosh-search").start();
    }

    private void renderResult(String json) {
        try {
            JSONObject res = new JSONObject(json);
            String summary = buildSummary(res);
            cardBest.setVisibility(View.VISIBLE);
            txtBest.setText(summary);
            prefs.edit().putString("best_summary", summary).apply();
            JSONArray logs = res.optJSONArray("logs");
            if (logs != null) {
                StringBuilder sb = new StringBuilder();
                for (int i = 0; i < logs.length(); i++) {
                    sb.append(logs.optString(i)).append('\n');
                }
                lastLogs = sb.toString();
                txtLogs.setText(lastLogs);
            }
            JSONObject best = res.optJSONObject("best");
            if (best == null) {
                Toast.makeText(this, "روشی پیدا نشد. لینک‌ها یا پروکسی بیرونی را بررسی کنید.", Toast.LENGTH_LONG).show();
            } else {
                Toast.makeText(this, "بهترین روش آماده شد. دکمهٔ «اتصال» را بزنید.", Toast.LENGTH_LONG).show();
            }
        } catch (Exception e) {
            Toast.makeText(this, "خطای پردازش نتیجه: " + e.getMessage(), Toast.LENGTH_LONG).show();
        }
    }

    private String buildSummary(JSONObject res) {
        StringBuilder sb = new StringBuilder();
        try {
            sb.append("بهترین DNS روی پورت ۵۳: ").append(orDash(res.optString("best_dns"))).append('\n');
            sb.append("تعداد روش‌های آزمایش‌شده: ").append(res.optInt("total_found"))
                    .append(" — قابل دسترس: ").append(res.optInt("reachable"))
                    .append(" — آزمون واقعی موفق: ").append(res.optInt("verified_ok")).append('\n');
            JSONObject best = res.optJSONObject("best");
            if (best != null) {
                sb.append("\nروش برتر: ").append(best.optString("name")).append('\n');
                String kind = best.optString("kind");
                String kindFa = "kourosh53".equals(kind) ? "کوروش-۵۳ (ترکیبی)" : "chain".equals(kind) ? "زنجیره‌ای" : "external".equals(kind) ? "پروکسی بیرونی" : "مستقیم";
                sb.append("نوع: ").append(kindFa).append(" — پروتکل: ").append(best.optString("protocol")).append('\n');
                sb.append("سرور: ").append(orDash(best.optString("server"))).append(":").append(best.optInt("port")).append('\n');
                if (!best.optString("resolved_ip").isEmpty()) {
                    sb.append("IP (از DNS-53): ").append(best.optString("resolved_ip"));
                    if (!best.optString("dns_resolver").isEmpty()) {
                        sb.append(" از ").append(best.optString("dns_resolver"));
                    }
                    sb.append('\n');
                }
                sb.append("پینگ: ").append(best.optLong("tcp_ms")).append(" میلی‌ثانیه");
                sb.append(best.optBoolean("verified")
                        ? " — آزمون واقعی موفق در " + best.optLong("real_ms") + " میلی‌ثانیه"
                        : " — آزمون واقعی انجام نشد");
                sb.append('\n');
                if (!best.optString("exit_ip").isEmpty()) {
                    sb.append("IP خروج: ").append(best.optString("exit_ip"));
                    if (!best.optString("exit_country").isEmpty()) {
                        sb.append(" (").append(best.optString("exit_country")).append(")");
                    }
                    sb.append('\n');
                }
                JSONArray chain = best.optJSONArray("chain");
                if (chain != null && chain.length() > 0) {
                    sb.append("زنجیره: ");
                    for (int i = 0; i < chain.length(); i++) {
                        if (i > 0) sb.append(" ← ");
                        sb.append(chain.optString(i));
                    }
                    sb.append('\n');
                }
            }
            JSONArray dns = res.optJSONArray("dns");
            if (dns != null && dns.length() > 0) {
                sb.append("\nبهترین ریزالورهای پورت ۵۳:\n");
                int n = Math.min(4, dns.length());
                for (int i = 0; i < n; i++) {
                    JSONObject d = dns.optJSONObject(i);
                    if (d == null) continue;
                    sb.append("  ").append(d.optString("server")).append(" — ")
                            .append(d.optBoolean("ok") ? d.optLong("rtt_ms") + "ms" : "بی‌پاسخ").append('\n');
                }
            }
            JSONArray cands = res.optJSONArray("candidates");
            if (cands != null && cands.length() > 0) {
                sb.append("\nروش‌های آزمایش‌شده:\n");
                for (int i = 0; i < cands.length(); i++) {
                    JSONObject c = cands.optJSONObject(i);
                    if (c == null) continue;
                    sb.append("  • ").append(c.optString("name")).append(" — ")
                            .append(c.optBoolean("verified") ? "موفق (" + c.optLong("real_ms") + "ms)" : c.optBoolean("reachable") ? c.optLong("tcp_ms") + "ms" : "غیرقابل دسترس");
                    if (!c.optString("exit_country").isEmpty()) {
                        sb.append(" — خروج: ").append(c.optString("exit_country"));
                    }
                    sb.append('\n');
                }
            }
        } catch (Exception ignored) {
        }
        return sb.toString();
    }

    private static String orDash(String s) {
        return s == null || s.isEmpty() ? "—" : s;
    }

    private void requestConnect() {
        if (searching) {
            Toast.makeText(this, "جستجو در حال اجراست؛ کمی صبر کنید.", Toast.LENGTH_SHORT).show();
            return;
        }
        Intent prep = VpnService.prepare(this);
        if (prep != null) {
            startActivityForResult(prep, REQ_VPN);
        } else {
            startVpn();
        }
    }

    @Override
    protected void onActivityResult(int requestCode, int resultCode, Intent data) {
        super.onActivityResult(requestCode, resultCode, data);
        if (requestCode == REQ_VPN) {
            if (resultCode == RESULT_OK) {
                startVpn();
            } else {
                Toast.makeText(this, "دسترسی VPN داده نشد.", Toast.LENGTH_LONG).show();
            }
        }
    }

    private void startVpn() {
        Intent i = new Intent(this, KouroshVpnService.class);
        i.setAction(KouroshVpnService.ACTION_CONNECT);
        startService(i);
        txtStatus.setText("● در حال اتصال ...");
        txtStatus.setTextColor(0xFFE8C15A);
    }

    private void stopVpn() {
        Intent i = new Intent(this, KouroshVpnService.class);
        i.setAction(KouroshVpnService.ACTION_DISCONNECT);
        startService(i);
    }
}
