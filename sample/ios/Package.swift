// swift-tools-version:5.9
// Lets the app's logic run its XCTests on any Mac with `swift test`, no simulator needed.
import PackageDescription

let package = Package(
    name: "Shop",
    platforms: [.macOS(.v13)],
    targets: [
        .target(name: "Shop", path: "Shop", exclude: ["ShopApp.swift", "ContentView.swift"]),
        .testTarget(name: "ShopTests", dependencies: ["Shop"], path: "ShopTests"),
    ]
)
