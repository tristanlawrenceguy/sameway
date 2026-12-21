package app.sameway;

import android.content.Context;
import android.net.ConnectivityManager;
import android.net.LinkProperties;
import android.net.Network;

import java.io.File;
import java.io.IOException;
import java.io.RandomAccessFile;
import java.net.HttpURLConnection;
import java.net.InetAddress;
import java.net.URL;
import java.nio.charset.StandardCharsets;
import java.util.ArrayList;
import java.util.List;
import java.util.Map;
import java.util.TimeZone;
import java.util.concurrent.TimeUnit;

/**
 * Sameway itself, the same program every other computer runs, started on
 * this device and answering at 127.0.0.1 only. The app's window is a
 * browser on its pages; nothing of Sameway is written twice for Android.
 */
final class Engine {
    /** Where the pages are. A port of its own, so the same address every time. */
    static final int PORT = 47826;
    static final String URL_BASE = "http://127.0.0.1:" + PORT;

    private static Process process;

    private Engine() {}

    /** Whether the workspace has been made: false before the first start. */
    static boolean made(Context c) {
        return new File(workspace(c), "workspace.yaml").exists();
    }

    /**
     * Starts Sameway unless it is running, making the workspace the first
     * time. It returns once the program is started, not once it answers.
     */
    static synchronized void start(Context c) throws IOException, InterruptedException {
        if (running()) {
            return;
        }
        File log = log(c);
        if (!made(c)) {
            // --no-detect: there is no model server to look for on a phone.
            Process init = command(c, "init", workspace(c).getAbsolutePath(), "--no-detect")
                    .redirectErrorStream(true).redirectOutput(log).start();
            if (!init.waitFor(2, TimeUnit.MINUTES) || init.exitValue() != 0) {
                init.destroy();
                throw new IOException("the workspace could not be made");
            }
        }
        process = command(c, "--workspace", workspace(c).getAbsolutePath(), "serve", "--addr", "127.0.0.1:" + PORT)
                .redirectErrorStream(true).redirectOutput(ProcessBuilder.Redirect.appendTo(log)).start();
    }

    static synchronized boolean running() {
        return process != null && process.isAlive();
    }

    static synchronized void stop() {
        if (process != null) {
            process.destroy();
            process = null;
        }
    }

    /** Whether Sameway answers yet. */
    static boolean answers() {
        try {
            HttpURLConnection conn = (HttpURLConnection) new URL(URL_BASE + "/manifest.webmanifest").openConnection();
            conn.setConnectTimeout(500);
            conn.setReadTimeout(2000);
            try {
                return conn.getResponseCode() == 200;
            } finally {
                conn.disconnect();
            }
        } catch (IOException e) {
            return false;
        }
    }

    /** The end of what Sameway said as it ran, for when it does not start. */
    static String said(Context c) {
        File log = log(c);
        try (RandomAccessFile f = new RandomAccessFile(log, "r")) {
            long from = Math.max(0, f.length() - 2000);
            f.seek(from);
            byte[] b = new byte[(int) (f.length() - from)];
            f.readFully(b);
            return new String(b, StandardCharsets.UTF_8).trim();
        } catch (IOException e) {
            return "";
        }
    }

    private static File workspace(Context c) {
        return new File(c.getFilesDir(), "workspace");
    }

    private static File log(Context c) {
        File log = new File(c.getFilesDir(), "sameway.log");
        if (log.length() > 1 << 20) {
            log.delete(); // it is for the last start, not a history
        }
        return log;
    }

    /**
     * The program with what it reads from where it runs. Android unpacks
     * it beside the app as libsameway.so; its own folders are the app's,
     * so removing the app removes everything.
     */
    private static ProcessBuilder command(Context c, String... args) {
        List<String> cmd = new ArrayList<>();
        cmd.add(new File(c.getApplicationInfo().nativeLibraryDir, "libsameway.so").getAbsolutePath());
        for (String a : args) {
            cmd.add(a);
        }
        ProcessBuilder pb = new ProcessBuilder(cmd).directory(c.getFilesDir());
        Map<String, String> env = pb.environment();
        File home = c.getFilesDir();
        File config = new File(home, "config");
        config.mkdirs();
        env.put("HOME", home.getAbsolutePath());
        env.put("XDG_CONFIG_HOME", config.getAbsolutePath());
        env.put("XDG_CACHE_HOME", c.getCacheDir().getAbsolutePath());
        env.put("TMPDIR", c.getCacheDir().getAbsolutePath());
        // The person's time zone: Today, what is late and reminders follow it.
        env.put("TZ", TimeZone.getDefault().getID());
        // Where this network's DNS servers are; Android keeps them from a
        // program that is not an app (cmd/sameway/android.go).
        env.put("SAMEWAY_DNS", dns(c));
        // The certificates Android trusts: newer versions keep them here.
        File apex = new File("/apex/com.android.conscrypt/cacerts");
        if (apex.isDirectory()) {
            env.put("SSL_CERT_DIR", apex.getAbsolutePath() + ":/system/etc/security/cacerts");
        }
        return pb;
    }

    private static String dns(Context c) {
        StringBuilder out = new StringBuilder();
        ConnectivityManager cm = c.getSystemService(ConnectivityManager.class);
        Network net = cm == null ? null : cm.getActiveNetwork();
        LinkProperties link = net == null ? null : cm.getLinkProperties(net);
        if (link != null) {
            for (InetAddress a : link.getDnsServers()) {
                String host = a.getHostAddress();
                if (host == null || host.contains("%")) {
                    continue; // an address that only works on one interface
                }
                if (out.length() > 0) {
                    out.append(',');
                }
                out.append(host);
            }
        }
        return out.toString();
    }
}
