import SwiftUI

struct ContentView: View {
    var body: some View {
        Text("Total: \(Pricing.discounted(cents: 1999, percent: 10)) cents")
            .padding()
    }
}
