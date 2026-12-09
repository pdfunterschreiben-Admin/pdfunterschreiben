package de.ladegeraete.pruefung;

import android.annotation.SuppressLint;
import android.app.Activity;
import android.content.ClipData;
import android.content.Intent;
import android.net.Uri;
import android.os.Bundle;
import android.provider.MediaStore;
import android.webkit.ValueCallback;
import android.webkit.WebChromeClient;
import android.webkit.WebResourceRequest;
import android.webkit.WebSettings;
import android.webkit.WebView;
import android.webkit.WebViewClient;

import java.io.File;

/**
 * Ladegeräte-Prüfung für Android: zeigt die Handy-Seite (GitHub Pages). Entwürfe und die Kopplung
 * liegen im App-Speicher (localStorage) und bleiben erhalten. Die Seite lädt sich bei jedem Start
 * neu (Cache als Rückfall ohne Netz), die App selbst muss daher selten aktualisiert werden.
 */
public class MainActivity extends Activity {
    static final String HOST = "service-mappe.github.io";
    static final String SEITE = "https://" + HOST + "/pruefung/?app=android";
    private WebView web;
    private ValueCallback<Uri[]> auswahl;
    private Uri fotoUri;
    private Updater updater;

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
        web.setWebChromeClient(new WebChromeClient() {
            @Override
            public boolean onShowFileChooser(WebView v, ValueCallback<Uri[]> cb, FileChooserParams p) {
                if (auswahl != null) auswahl.onReceiveValue(null);
                auswahl = cb;
                return fotoWaehlen(p != null && p.isCaptureEnabled());
            }
        });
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
        updater = new Updater(this);
        updater.pruefen(false);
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
    protected void onResume() {
        super.onResume();
        if (updater != null) updater.weiter();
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

    /** Kamera starten (bei „capture“) oder Auswahl „Foto aufnehmen / Bild wählen“ zeigen. */
    private boolean fotoWaehlen(boolean nurKamera) {
        try {
            File f = new File(getCacheDir(), "foto.jpg");
            if (f.exists()) f.delete();
            fotoUri = Uri.parse("content://de.ladegeraete.pruefung.dateien/foto.jpg");
            Intent kamera = new Intent(MediaStore.ACTION_IMAGE_CAPTURE);
            kamera.putExtra(MediaStore.EXTRA_OUTPUT, fotoUri);
            kamera.setClipData(ClipData.newRawUri("foto", fotoUri));
            kamera.addFlags(Intent.FLAG_GRANT_READ_URI_PERMISSION | Intent.FLAG_GRANT_WRITE_URI_PERMISSION);
            Intent bild = new Intent(Intent.ACTION_GET_CONTENT);
            bild.setType("image/*");
            bild.addCategory(Intent.CATEGORY_OPENABLE);
            Intent start;
            if (nurKamera && kamera.resolveActivity(getPackageManager()) != null) {
                start = kamera;
            } else {
                start = Intent.createChooser(bild, "Foto aufnehmen oder Bild wählen");
                if (kamera.resolveActivity(getPackageManager()) != null)
                    start.putExtra(Intent.EXTRA_INITIAL_INTENTS, new Intent[]{kamera});
            }
            startActivityForResult(start, 2);
            return true;
        } catch (Exception e) {
            if (auswahl != null) auswahl.onReceiveValue(null);
            auswahl = null;
            return false;
        }
    }

    @Override
    protected void onActivityResult(int req, int res, Intent data) {
        super.onActivityResult(req, res, data);
        if (req != 2 || auswahl == null) return;
        Uri u = null;
        if (res == RESULT_OK) {
            u = data != null && data.getData() != null ? data.getData() : fotoUri;
            if (u == fotoUri && !new File(getCacheDir(), "foto.jpg").exists()) u = null;
        }
        auswahl.onReceiveValue(u != null ? new Uri[]{u} : null);
        auswahl = null;
    }
}
