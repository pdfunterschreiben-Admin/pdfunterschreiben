package de.ladegeraete.pruefung;

import android.annotation.SuppressLint;
import android.app.Activity;
import android.content.Intent;
import android.net.Uri;
import android.os.Bundle;
import android.webkit.WebChromeClient;
import android.webkit.WebResourceRequest;
import android.webkit.WebSettings;
import android.webkit.WebView;
import android.webkit.WebViewClient;

/**
 * Ladegeräte-Prüfung für Android: zeigt die Handy-Seite (GitHub Pages). Entwürfe und die Kopplung
 * liegen im App-Speicher (localStorage) und bleiben erhalten. Die Seite lädt sich bei jedem Start
 * neu (Cache als Rückfall ohne Netz), die App selbst muss daher selten aktualisiert werden.
 */
public class MainActivity extends Activity {
    static final String HOST = "service-mappe.github.io";
    static final String SEITE = "https://" + HOST + "/pruefung/?app=android";
    private WebView web;

    @SuppressLint("SetJavaScriptEnabled")
    @Override
    protected void onCreate(Bundle state) {
        super.onCreate(state);
        web = new WebView(this);
        setContentView(web);
        WebSettings s = web.getSettings();
        s.setJavaScriptEnabled(true);
        s.setDomStorageEnabled(true);
        s.setCacheMode(WebSettings.LOAD_DEFAULT);
        web.setWebChromeClient(new WebChromeClient());
        web.setWebViewClient(new WebViewClient() {
            @Override
            public boolean shouldOverrideUrlLoading(WebView v, WebResourceRequest r) {
                Uri u = r.getUrl();
                if (HOST.equals(u.getHost())) return false;
                try { startActivity(new Intent(Intent.ACTION_VIEW, u)); } catch (Exception e) { /* ignorieren */ }
                return true;
            }
        });
        if (state != null) web.restoreState(state); else laden(getIntent());
    }

    private void laden(Intent in) {
        String url = SEITE;
        Uri d = in == null ? null : in.getData();
        if (d != null && HOST.equals(d.getHost())) {
            String f = d.getEncodedFragment();   // #p=…&k=… (Kopplung per QR-Link)
            url = "https://" + HOST + "/pruefung/" + (f != null ? "#" + f : "");
        }
        web.loadUrl(url);
    }

    @Override
    protected void onNewIntent(Intent in) {
        super.onNewIntent(in);
        setIntent(in);
        laden(in);
    }

    @Override
    protected void onSaveInstanceState(Bundle out) {
        super.onSaveInstanceState(out);
        web.saveState(out);
    }

    @Override
    public void onBackPressed() {
        if (web.canGoBack()) web.goBack(); else super.onBackPressed();
    }
}
