package app.sameway;

import android.Manifest;
import android.app.Activity;
import android.content.ActivityNotFoundException;
import android.content.Intent;
import android.content.pm.PackageManager;
import android.graphics.Insets;
import android.net.Uri;
import android.os.Build;
import android.os.Bundle;
import android.view.Gravity;
import android.view.View;
import android.view.ViewGroup;
import android.view.WindowInsets;
import android.webkit.ValueCallback;
import android.webkit.WebChromeClient;
import android.webkit.WebResourceRequest;
import android.webkit.WebSettings;
import android.webkit.WebView;
import android.webkit.WebViewClient;
import android.widget.Button;
import android.widget.FrameLayout;
import android.widget.LinearLayout;
import android.widget.ScrollView;
import android.widget.TextView;

/**
 * The window: Sameway's own pages, as a browser shows them, once the
 * program answers. Until then it says what it is doing in words a screen
 * reader says too, and if it cannot start, what Sameway said and a way
 * to try again.
 */
public final class MainActivity extends Activity {
    private static final int PICK_FILE = 1;
    private static final int ASK_NOTICES = 2;

    private WebView web;
    private LinearLayout waiting;
    private TextView status;
    private TextView detail;
    private Button again;
    private ValueCallback<Uri[]> picked;
    private boolean shown;

    @Override
    protected void onCreate(Bundle saved) {
        super.onCreate(saved);
        FrameLayout root = new FrameLayout(this);
        root.setOnApplyWindowInsetsListener(MainActivity::keepClear);
        web = pages();
        root.addView(web, new FrameLayout.LayoutParams(ViewGroup.LayoutParams.MATCH_PARENT, ViewGroup.LayoutParams.MATCH_PARENT));
        root.addView(waitingView(), new FrameLayout.LayoutParams(ViewGroup.LayoutParams.MATCH_PARENT, ViewGroup.LayoutParams.MATCH_PARENT));
        setContentView(root);
        if (Build.VERSION.SDK_INT >= Build.VERSION_CODES.TIRAMISU
                && checkSelfPermission(Manifest.permission.POST_NOTIFICATIONS) != PackageManager.PERMISSION_GRANTED) {
            requestPermissions(new String[] {Manifest.permission.POST_NOTIFICATIONS}, ASK_NOTICES);
        }
        if (saved != null) {
            web.restoreState(saved);
        }
        begin();
    }

    @Override
    protected void onStart() {
        super.onStart();
        // Stopped from its notice, or by Quit Sameway on a page: start again.
        if (shown && !Engine.running()) {
            shown = false;
            begin();
        }
    }

    /** Starts Sameway and shows its pages when it answers. */
    private void begin() {
        boolean first = !Engine.made(this);
        say(getString(first ? R.string.first_start : R.string.starting), "", false);
        EngineService.start(this);
        new Thread(() -> {
            long until = System.currentTimeMillis() + (first ? 180_000 : 60_000);
            boolean up = false;
            while (!up && System.currentTimeMillis() < until) {
                up = Engine.answers();
                if (!up) {
                    try {
                        Thread.sleep(300);
                    } catch (InterruptedException e) {
                        return;
                    }
                }
            }
            boolean ok = up;
            runOnUiThread(() -> {
                if (ok) {
                    show();
                } else {
                    say(getString(R.string.failed), Engine.said(this), true);
                }
            });
        }, "sameway-wait").start();
    }

    private void show() {
        shown = true;
        waiting.setVisibility(View.GONE);
        web.setVisibility(View.VISIBLE);
        if (web.getUrl() == null) {
            web.loadUrl(Engine.URL_BASE + "/");
        }
        web.requestFocus();
    }

    private void say(String what, String more, boolean failed) {
        web.setVisibility(View.GONE);
        waiting.setVisibility(View.VISIBLE);
        status.setText(what);
        status.announceForAccessibility(what);
        detail.setText(more);
        detail.setVisibility(more.isEmpty() ? View.GONE : View.VISIBLE);
        again.setVisibility(failed ? View.VISIBLE : View.GONE);
    }

    private View waitingView() {
        int pad = Math.round(24 * getResources().getDisplayMetrics().density);
        waiting = new LinearLayout(this);
        waiting.setOrientation(LinearLayout.VERTICAL);
        waiting.setGravity(Gravity.CENTER_HORIZONTAL);
        waiting.setPadding(pad, pad * 3, pad, pad);
        status = new TextView(this);
        status.setTextSize(20);
        status.setGravity(Gravity.CENTER_HORIZONTAL);
        waiting.addView(status);
        again = new Button(this);
        again.setText(R.string.try_again);
        again.setMinHeight(Math.round(48 * getResources().getDisplayMetrics().density));
        again.setOnClickListener(v -> begin());
        LinearLayout.LayoutParams lp = new LinearLayout.LayoutParams(ViewGroup.LayoutParams.WRAP_CONTENT, ViewGroup.LayoutParams.WRAP_CONTENT);
        lp.topMargin = pad;
        waiting.addView(again, lp);
        detail = new TextView(this);
        detail.setTextIsSelectable(true);
        detail.setPadding(0, pad, 0, 0);
        ScrollView scroll = new ScrollView(this);
        scroll.addView(detail);
        waiting.addView(scroll);
        return waiting;
    }

    private WebView pages() {
        WebView w = new WebView(this);
        WebSettings s = w.getSettings();
        s.setJavaScriptEnabled(true); // the pages' own script: progressive enhancement, from this device
        s.setDomStorageEnabled(true);
        s.setSupportZoom(true);
        s.setBuiltInZoomControls(true);
        s.setDisplayZoomControls(false);
        // The size of text the person chose for their phone is the pages' too.
        s.setTextZoom(Math.round(100 * getResources().getConfiguration().fontScale));
        w.setWebViewClient(new WebViewClient() {
            @Override
            public boolean shouldOverrideUrlLoading(WebView view, WebResourceRequest req) {
                Uri u = req.getUrl();
                if ("127.0.0.1".equals(u.getHost()) && u.getPort() == Engine.PORT) {
                    return false;
                }
                outside(u); // a link elsewhere opens in the person's browser, not in here
                return true;
            }
        });
        w.setWebChromeClient(new WebChromeClient() {
            @Override
            public boolean onShowFileChooser(WebView view, ValueCallback<Uri[]> callback, FileChooserParams params) {
                if (picked != null) {
                    picked.onReceiveValue(null);
                }
                picked = callback;
                try {
                    startActivityForResult(params.createIntent(), PICK_FILE);
                } catch (ActivityNotFoundException e) {
                    picked = null;
                    return false;
                }
                return true;
            }
        });
        // A file to keep (a spreadsheet, a calendar, an archive) is the
        // browser's to download: it knows where the person keeps files.
        w.setDownloadListener((url, agent, disposition, type, length) -> outside(Uri.parse(url)));
        return w;
    }

    private void outside(Uri u) {
        try {
            startActivity(new Intent(Intent.ACTION_VIEW, u));
        } catch (ActivityNotFoundException e) {
            // nothing on this phone opens it
        }
    }

    @Override
    protected void onActivityResult(int request, int result, Intent data) {
        if (request == PICK_FILE && picked != null) {
            picked.onReceiveValue(WebChromeClient.FileChooserParams.parseResult(result, data));
            picked = null;
        }
    }

    @Override
    public void onBackPressed() {
        if (web.getVisibility() == View.VISIBLE && web.canGoBack()) {
            web.goBack();
        } else {
            super.onBackPressed();
        }
    }

    @Override
    protected void onSaveInstanceState(Bundle out) {
        super.onSaveInstanceState(out);
        web.saveState(out);
    }

    /** Keeps the pages clear of the status bar, the gesture bar, a notch and the keyboard. */
    private static WindowInsets keepClear(View v, WindowInsets insets) {
        if (Build.VERSION.SDK_INT >= Build.VERSION_CODES.R) {
            Insets i = insets.getInsets(WindowInsets.Type.systemBars() | WindowInsets.Type.displayCutout() | WindowInsets.Type.ime());
            v.setPadding(i.left, i.top, i.right, i.bottom);
            return WindowInsets.CONSUMED;
        }
        v.setPadding(insets.getSystemWindowInsetLeft(), insets.getSystemWindowInsetTop(), insets.getSystemWindowInsetRight(), insets.getSystemWindowInsetBottom());
        return insets.consumeSystemWindowInsets();
    }
}
