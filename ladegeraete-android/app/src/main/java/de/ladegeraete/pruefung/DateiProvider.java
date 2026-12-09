package de.ladegeraete.pruefung;

import android.content.ContentProvider;
import android.content.ContentValues;
import android.database.Cursor;
import android.database.MatrixCursor;
import android.net.Uri;
import android.os.ParcelFileDescriptor;
import android.provider.OpenableColumns;

import java.io.File;
import java.io.FileNotFoundException;

/** Stellt genau eine Datei bereit: das Kamerafoto (schreibbar für die Kamera-App, lesbar für die Seite). */
public class DateiProvider extends ContentProvider {
    @Override public boolean onCreate() { return true; }

    private File datei(Uri u) throws FileNotFoundException {
        if ("/foto.jpg".equals(u.getPath())) return new File(getContext().getCacheDir(), "foto.jpg");
        throw new FileNotFoundException();
    }

    @Override public String getType(Uri u) { return "image/jpeg"; }

    @Override public Cursor query(Uri u, String[] proj, String sel, String[] args, String sort) {
        try {
            File f = datei(u);
            MatrixCursor c = new MatrixCursor(new String[]{OpenableColumns.DISPLAY_NAME, OpenableColumns.SIZE});
            c.addRow(new Object[]{"Foto.jpg", f.length()});
            return c;
        } catch (FileNotFoundException e) { return null; }
    }

    @Override public ParcelFileDescriptor openFile(Uri u, String mode) throws FileNotFoundException {
        return ParcelFileDescriptor.open(datei(u), ParcelFileDescriptor.parseMode(mode));
    }

    @Override public Uri insert(Uri u, ContentValues v) { throw new UnsupportedOperationException(); }
    @Override public int delete(Uri u, String s, String[] a) { throw new UnsupportedOperationException(); }
    @Override public int update(Uri u, ContentValues v, String s, String[] a) { throw new UnsupportedOperationException(); }
}
