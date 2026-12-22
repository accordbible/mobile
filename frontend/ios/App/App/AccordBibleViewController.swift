import UIKit
import WebKit
import Capacitor

struct AccordBibleRouter: Router {
    var basePath: String = ""

    func route(for path: String) -> String {
        if path.isEmpty || path == "/" {
            return basePath + "/index.html"
        }
        let pathUrl = URL(fileURLWithPath: path)
        if pathUrl.pathExtension.isEmpty {
            return basePath + "/index.html"
        }
        return basePath + path
    }
}

class AccordBibleViewController: CAPBridgeViewController {
    override open func router() -> Router {
        return AccordBibleRouter()
    }

    override open func webViewConfiguration(for instanceConfiguration: InstanceConfiguration) -> WKWebViewConfiguration {
        let config = super.webViewConfiguration(for: instanceConfiguration)
        config.allowsInlineMediaPlayback = true
        config.mediaTypesRequiringUserActionForPlayback = []
        return config
    }

    override open func capacitorDidLoad() {
        bridge?.registerPluginInstance(AccordBibleCorePlugin())
    }
}
