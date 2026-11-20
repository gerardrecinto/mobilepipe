import Foundation

enum Pricing {
    /// Price in cents after a percentage discount, rounded to the nearest cent. Discount is clamped to 0...100.
    static func discounted(cents: Int, percent: Int) -> Int {
        let p = min(max(percent, 0), 100)
        return Int((Double(cents) * Double(100 - p) / 100).rounded())
    }
}
