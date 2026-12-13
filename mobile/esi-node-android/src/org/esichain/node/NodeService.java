package org.esichain.node;

import android.app.Notification;
import android.app.NotificationChannel;
import android.app.NotificationManager;
import android.app.PendingIntent;
import android.app.Service;
import android.content.Context;
import android.content.Intent;
import android.content.IntentFilter;
import android.content.SharedPreferences;
import android.content.pm.ServiceInfo;
import android.net.ConnectivityManager;
import android.net.NetworkCapabilities;
import android.net.TrafficStats;
import android.os.BatteryManager;
import android.os.Build;
import android.os.IBinder;
import android.os.PowerManager;
import java.io.*;
import java.net.HttpURLConnection;
import java.net.URL;
import java.nio.charset.StandardCharsets;
import org.json.JSONObject;

/**
 * Runs a pruned, state-synced esichaind full node (NOT a validator) as a foreground service.
 * The binary ships as lib/arm64-v8a/libesichaind.so so Android lets us execute it from nativeLibraryDir.
 * By default it only runs on Wi-Fi + charging; otherwise it pauses (stops the process) and resumes later.
 */
public class NodeService extends Service {
    public static final String PREFS = "esi", ACTION_START = "start", ACTION_STOP = "stop", ACTION_REFRESH = "refresh";
    // Test defaults: 10.0.2.2 is "the computer" as seen from the Android emulator. Change in Settings for a real network.
    public static final String DEFAULT_SEED_RPC = "http://10.0.2.2:26657", DEFAULT_WALLET_URL = "http://10.0.2.2:8787/wallet/";
    static final String CHANNEL = "esi-node";
    static volatile boolean wanted = false, running = false;
    static volatile String pausedReason = "";
    static volatile long rx0 = -1, tx0 = -1;
    Process proc; PowerManager.WakeLock wl; Thread loop;

    @Override public IBinder onBind(Intent i) { return null; }

    @Override public int onStartCommand(Intent intent, int flags, int id) {
        String a = intent == null ? ACTION_START : intent.getAction();
        if (ACTION_STOP.equals(a)) { wanted = false; stopNode(); releaseWake(); stopForeground(true); stopSelf(); return START_NOT_STICKY; }
        if (ACTION_START.equals(a)) wanted = true;
        if (!wanted) { stopSelf(); return START_NOT_STICKY; }
        Notification n = note("Starting…");
        if (Build.VERSION.SDK_INT >= 29) startForeground(1, n, ServiceInfo.FOREGROUND_SERVICE_TYPE_DATA_SYNC); else startForeground(1, n);
        if (loop == null) { loop = new Thread(this::run, "esi-loop"); loop.start(); }
        return START_STICKY;
    }

    void run() {
        while (wanted) {
            try { tick(); } catch (Exception e) { pausedReason = "Error: " + e.getMessage(); }
            try { Thread.sleep(10000); } catch (InterruptedException e) { break; }
        }
        loop = null;
    }

    void tick() throws Exception {
        SharedPreferences p = getSharedPreferences(PREFS, MODE_PRIVATE);
        boolean wifiOnly = p.getBoolean("wifiOnly", true), chargingOnly = p.getBoolean("chargingOnly", true);
        Intent bat = registerReceiver(null, new IntentFilter(Intent.ACTION_BATTERY_CHANGED));
        int plugged = bat == null ? 0 : bat.getIntExtra(BatteryManager.EXTRA_PLUGGED, 0);
        float tempC = bat == null ? 0 : bat.getIntExtra(BatteryManager.EXTRA_TEMPERATURE, 0) / 10f;
        String why = "";
        if (wifiOnly && !onWifi(this)) why = "Waiting for Wi-Fi";
        else if (chargingOnly && plugged == 0) why = "Waiting for charger";
        else if (tempC >= 45f) why = "Paused: phone is too hot (" + tempC + "°C)";
        pausedReason = why;
        if (why.isEmpty()) { ensureSetup(p); startNode(); } else stopNode();
        if (p.getBoolean("keepAwake", true) && running) acquireWake(); else releaseWake();
        JSONObject s = new JSONObject(statusJson(this));
        String text = !why.isEmpty() ? why : (s.optBoolean("synced") ? "Synced · " + s.optInt("peers") + " peers · block " + s.optString("height")
                : "Catching up · " + s.optInt("peers") + " peers");
        ((NotificationManager) getSystemService(NOTIFICATION_SERVICE)).notify(1, note(text));
    }

    File home() { return new File(getFilesDir(), "node"); }
    String bin() { return getApplicationInfo().nativeLibraryDir + "/libesichaind.so"; }

    /** First run: init, copy genesis, configure pruning + state sync from a trusted RPC (light-client verified by CometBFT). */
    void ensureSetup(SharedPreferences p) throws Exception {
        File h = home();
        if (new File(h, "config/esi-setup-done").exists()) return;
        exec(bin(), "init", "phone-" + Build.MODEL.replaceAll("[^A-Za-z0-9]", ""), "--chain-id", "esi-testnet-local", "--default-denom", "uesi", "--home", h.getPath());
        copyAsset("node/genesis.json", new File(h, "config/genesis.json"));
        String peers = readAsset("node/peers.txt").trim();
        String rpc = p.getString("seedRpc", DEFAULT_SEED_RPC);
        JSONObject st = new JSONObject(http(rpc + "/status")).getJSONObject("result").getJSONObject("sync_info");
        long trust = Math.max(1, st.getLong("latest_block_height") - 50);
        String hash = new JSONObject(http(rpc + "/block?height=" + trust)).getJSONObject("result").getJSONObject("block_id").getString("hash");
        String rpcHost = rpc.replace("http://", "");
        Toml c = new Toml(new File(h, "config/config.toml"));
        c.set("p2p", "persistent_peers", "\"" + peers + "\"");
        c.set("p2p", "addr_book_strict", "false");
        c.set("p2p", "max_num_inbound_peers", "10"); c.set("p2p", "max_num_outbound_peers", "5");
        c.set("statesync", "enable", "true");
        c.set("statesync", "rpc_servers", "\"" + rpcHost + "," + rpcHost + "\"");
        c.set("statesync", "trust_height", String.valueOf(trust));
        c.set("statesync", "trust_hash", "\"" + hash + "\"");
        c.set("tx_index", "indexer", "\"null\"");
        c.set("rpc", "pprof_laddr", "\"\"");
        c.save();
        Toml app = new Toml(new File(h, "config/app.toml"));
        app.set(null, "minimum-gas-prices", "\"0.005uesi\"");
        app.set(null, "pruning", "\"custom\""); app.set(null, "pruning-keep-recent", "\"100\""); app.set(null, "pruning-interval", "\"10\"");
        app.set(null, "min-retain-blocks", "1000");
        app.save();
        new File(h, "config/esi-setup-done").createNewFile();
    }

    synchronized void startNode() throws IOException {
        if (proc != null && proc.isAlive()) { running = true; return; }
        ProcessBuilder pb = new ProcessBuilder(bin(), "start", "--home", home().getPath());
        pb.redirectErrorStream(true); pb.redirectOutput(new File(getFilesDir(), "node.log"));
        proc = pb.start(); running = true;
        if (rx0 < 0) { rx0 = TrafficStats.getUidRxBytes(getApplicationInfo().uid); tx0 = TrafficStats.getUidTxBytes(getApplicationInfo().uid); }
    }
    synchronized void stopNode() { if (proc != null) { proc.destroy(); proc = null; } running = false; }

    void acquireWake() { if (wl == null) { wl = ((PowerManager) getSystemService(POWER_SERVICE)).newWakeLock(PowerManager.PARTIAL_WAKE_LOCK, "esi:node"); wl.setReferenceCounted(false); } if (!wl.isHeld()) wl.acquire(); }
    void releaseWake() { if (wl != null && wl.isHeld()) wl.release(); }
    @Override public void onDestroy() { wanted = false; stopNode(); releaseWake(); super.onDestroy(); }

    Notification note(String text) {
        NotificationManager nm = (NotificationManager) getSystemService(NOTIFICATION_SERVICE);
        if (Build.VERSION.SDK_INT >= 26) nm.createNotificationChannel(new NotificationChannel(CHANNEL, "ESI node", NotificationManager.IMPORTANCE_LOW));
        PendingIntent pi = PendingIntent.getActivity(this, 0, new Intent(this, MainActivity.class), PendingIntent.FLAG_IMMUTABLE);
        Notification.Builder b = Build.VERSION.SDK_INT >= 26 ? new Notification.Builder(this, CHANNEL) : new Notification.Builder(this);
        return b.setContentTitle("ESI node running").setContentText(text).setSmallIcon(android.R.drawable.stat_notify_sync)
                .setOngoing(true).setContentIntent(pi).build();
    }

    static boolean onWifi(Context c) {
        ConnectivityManager cm = (ConnectivityManager) c.getSystemService(CONNECTIVITY_SERVICE);
        NetworkCapabilities nc = cm.getNetworkCapabilities(cm.getActiveNetwork());
        return nc != null && (nc.hasTransport(NetworkCapabilities.TRANSPORT_WIFI) || nc.hasTransport(NetworkCapabilities.TRANSPORT_ETHERNET));
    }

    public static String statusJson(Context c) {
        JSONObject o = new JSONObject();
        try {
            o.put("wanted", wanted); o.put("running", running); o.put("paused", pausedReason);
            Intent bat = c.registerReceiver(null, new IntentFilter(Intent.ACTION_BATTERY_CHANGED));
            if (bat != null) {
                int lvl = bat.getIntExtra(BatteryManager.EXTRA_LEVEL, -1), sc = bat.getIntExtra(BatteryManager.EXTRA_SCALE, 100);
                o.put("battery", lvl * 100 / Math.max(1, sc)); o.put("charging", bat.getIntExtra(BatteryManager.EXTRA_PLUGGED, 0) != 0);
                o.put("tempC", bat.getIntExtra(BatteryManager.EXTRA_TEMPERATURE, 0) / 10.0);
            }
            o.put("wifi", onWifi(c));
            o.put("batteryExempt", ((PowerManager) c.getSystemService(POWER_SERVICE)).isIgnoringBatteryOptimizations(c.getPackageName()));
            int uid = c.getApplicationInfo().uid;
            long used = rx0 < 0 ? 0 : (TrafficStats.getUidRxBytes(uid) - rx0) + (TrafficStats.getUidTxBytes(uid) - tx0);
            o.put("dataMB", Math.round(used / 1048576.0 * 10) / 10.0);
            o.put("diskMB", dirSize(new File(c.getFilesDir(), "node")) / 1048576);
            if (running) {
                JSONObject r = new JSONObject(http("http://127.0.0.1:26657/status")).getJSONObject("result");
                o.put("height", r.getJSONObject("sync_info").getString("latest_block_height"));
                o.put("synced", !r.getJSONObject("sync_info").getBoolean("catching_up"));
                o.put("peers", new JSONObject(http("http://127.0.0.1:26657/net_info")).getJSONObject("result").getInt("n_peers"));
            }
        } catch (Exception e) { try { o.put("rpc", "starting"); } catch (Exception ignored) {} }
        return o.toString();
    }

    static long dirSize(File f) { if (f.isFile()) return f.length(); long s = 0; File[] l = f.listFiles(); if (l != null) for (File x : l) s += dirSize(x); return s; }
    static String http(String u) throws IOException {
        HttpURLConnection c = (HttpURLConnection) new URL(u).openConnection(); c.setConnectTimeout(3000); c.setReadTimeout(5000);
        try (InputStream in = c.getInputStream()) { return new String(readAll(in), StandardCharsets.UTF_8); }
    }
    static byte[] readAll(InputStream in) throws IOException { ByteArrayOutputStream b = new ByteArrayOutputStream(); byte[] buf = new byte[65536]; int n; while ((n = in.read(buf)) > 0) b.write(buf, 0, n); return b.toByteArray(); }
    void exec(String... cmd) throws Exception { Process pr = new ProcessBuilder(cmd).redirectErrorStream(true).start(); readAll(pr.getInputStream()); pr.waitFor(); }
    void copyAsset(String a, File to) throws IOException { try (InputStream in = getAssets().open(a); OutputStream out = new FileOutputStream(to)) { out.write(readAll(in)); } }
    String readAsset(String a) throws IOException { try (InputStream in = getAssets().open(a)) { return new String(readAll(in), StandardCharsets.UTF_8); } }

    /** Minimal TOML line editor: replaces "key = ..." inside [section] (null = top level). */
    static class Toml {
        final File f; final java.util.List<String> lines;
        Toml(File f) throws IOException { this.f = f; lines = new java.util.ArrayList<>(java.nio.file.Files.readAllLines(f.toPath())); }
        void set(String sect, String key, String val) {
            String cur = null;
            for (int i = 0; i < lines.size(); i++) {
                String t = lines.get(i).trim();
                if (t.startsWith("[") && t.endsWith("]") && !t.startsWith("[[")) cur = t.substring(1, t.length() - 1);
                else if (t.startsWith(key + " = ") && java.util.Objects.equals(cur, sect)) { lines.set(i, key + " = " + val); return; }
            }
            throw new IllegalStateException("missing " + sect + "." + key);
        }
        void save() throws IOException { java.nio.file.Files.write(f.toPath(), lines); }
    }
}
