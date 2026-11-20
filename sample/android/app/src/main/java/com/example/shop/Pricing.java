package com.example.shop;

public final class Pricing {
    private Pricing() {}

    /** Price in cents after a percentage discount, rounded to the nearest cent. Discount is clamped to 0..100. */
    public static int discounted(int cents, int percent) {
        int p = Math.min(Math.max(percent, 0), 100);
        return (int) Math.round(cents * (100 - p) / 100.0);
    }
}
