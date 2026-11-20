package com.example.shop;

import static org.junit.Assert.assertEquals;

import org.junit.Test;

public class PricingTest {
    @Test public void tenPercentOff() { assertEquals(1799, Pricing.discounted(1999, 10)); }

    @Test public void discountIsClamped() {
        assertEquals(0, Pricing.discounted(1000, 150));
        assertEquals(1000, Pricing.discounted(1000, -5));
    }
}
