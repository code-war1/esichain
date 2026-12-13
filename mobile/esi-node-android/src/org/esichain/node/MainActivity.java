package org.esichain.node;

import android.app.Activity;
import android.app.AlertDialog;
import android.content.Context;
import android.content.Intent;
import android.content.SharedPreferences;
import android.net.Uri;
import android.os.Build;
import android.os.Bundle;
import android.os.PowerManager;
import android.provider.Settings;
import android.view.WindowManager;
import android.webkit.JavascriptInterface;
import android.webkit.WebSettings;
import android.webkit.WebView;
import android.webkit.WebViewClient;

/** The whole UI is assets/ui/index.html (also used for the browser screenshots); this class is the bridge. */
public class MainActivity extends Activity {
    WebView web;
    SharedPreferences prefs;

    @Override protected void onCreate(Bundle b) {
        super.onCreate(b);
        prefs = getSharedPreferences(NodeService.PREFS, MODE_PRIVATE);
        if (Build.VERSION.SDK_INT >= 33) requestPermissions(new String[]{"android.permission.POST_NOTIFICATIONS"}, 1);
        web = new WebView(this);
        WebSettings s = web.getSettings();
        s.setJavaScriptEnabled(true); s.setDomStorageEnabled(true);
        web.setWebViewClient(new WebViewClient());
        web.addJavascriptInterface(new Bridge(), "ESI");
        web.loadUrl("file:///android_asset/ui/index.html");
        setContentView(web);
        applyScreenOn();
    }

    @Override public void onBackPressed() { if (web.canGoBack()) web.goBack(); else super.onBackPressed(); }

    void applyScreenOn() {
        if (prefs.getBoolean("screenOn", false)) getWindow().addFlags(WindowManager.LayoutParams.FLAG_KEEP_SCREEN_ON);
        else getWindow().clearFlags(WindowManager.LayoutParams.FLAG_KEEP_SCREEN_ON);
    }

    class Bridge {
        @JavascriptInterface public String status() { return NodeService.statusJson(MainActivity.this); }
        @JavascriptInterface public void start() {
            Intent i = new Intent(MainActivity.this, NodeService.class).setAction(NodeService.ACTION_START);
            if (Build.VERSION.SDK_INT >= 26) startForegroundService(i); else startService(i);
        }
        @JavascriptInterface public void stop() { startService(new Intent(MainActivity.this, NodeService.class).setAction(NodeService.ACTION_STOP)); }
        @JavascriptInterface public String getPref(String k) { return String.valueOf(prefs.getAll().get(k)); }
        @JavascriptInterface public void setBool(String k, boolean v) {
            prefs.edit().putBoolean(k, v).apply();
            if (k.equals("screenOn")) runOnUiThread(MainActivity.this::applyScreenOn);
            startService(new Intent(MainActivity.this, NodeService.class).setAction(NodeService.ACTION_REFRESH));
        }
        @JavascriptInterface public void setString(String k, String v) { prefs.edit().putString(k, v).apply(); }
        @JavascriptInterface public boolean batteryExempt() {
            PowerManager pm = (PowerManager) getSystemService(Context.POWER_SERVICE);
            return pm.isIgnoringBatteryOptimizations(getPackageName());
        }
        /** The page shows our plain-language explanation first; this opens Android's own yes/no prompt. */
        @JavascriptInterface public void requestBatteryExemption() {
            runOnUiThread(() -> {
                try { startActivity(new Intent(Settings.ACTION_REQUEST_IGNORE_BATTERY_OPTIMIZATIONS, Uri.parse("package:" + getPackageName()))); }
                catch (Exception e) { startActivity(new Intent(Settings.ACTION_IGNORE_BATTERY_OPTIMIZATION_SETTINGS)); }
            });
        }
        @JavascriptInterface public void openEarn() {
            final String url = prefs.getString("walletUrl", NodeService.DEFAULT_WALLET_URL);
            runOnUiThread(() -> web.loadUrl(url));
        }
        @JavascriptInterface public void confirmValidator() {
            runOnUiThread(() -> new AlertDialog.Builder(MainActivity.this).setTitle("Validator mode (advanced)")
                .setMessage("Validators must be online almost all the time. If this phone sleeps, loses Wi-Fi or runs out of battery for long, the validator is jailed and part of the stake is cut (slashed). Most people should leave this off. Continue?")
                .setPositiveButton("I understand, turn on", (d, w) -> { prefs.edit().putBoolean("validator", true).apply(); web.evaluateJavascript("window.onValidatorChanged&&onValidatorChanged(true)", null); })
                .setNegativeButton("Keep it off", null).show());
        }
    }
}
