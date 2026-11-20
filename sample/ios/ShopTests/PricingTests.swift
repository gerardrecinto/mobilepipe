import XCTest
@testable import Shop

final class PricingTests: XCTestCase {
    func testTenPercentOff() { XCTAssertEqual(Pricing.discounted(cents: 1999, percent: 10), 1799) }
    func testDiscountIsClamped() {
        XCTAssertEqual(Pricing.discounted(cents: 1000, percent: 150), 0)
        XCTAssertEqual(Pricing.discounted(cents: 1000, percent: -5), 1000)
    }
}
