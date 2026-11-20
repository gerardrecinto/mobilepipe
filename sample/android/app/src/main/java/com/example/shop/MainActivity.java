package com.example.shop;

import android.app.Activity;
import android.os.Bundle;
import android.widget.TextView;

public class MainActivity extends Activity {
    @Override
    protected void onCreate(Bundle state) {
        super.onCreate(state);
        TextView t = new TextView(this);
        t.setText("Total: " + Pricing.discounted(1999, 10) + " cents");
        setContentView(t);
    }
}
