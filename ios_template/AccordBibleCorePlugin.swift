import Foundation
import Capacitor
import Mobilecore

@objc(AccordBibleCorePlugin)
public class AccordBibleCorePlugin: CAPPlugin, CAPBridgedPlugin {
    public let identifier = "AccordBibleCorePlugin"
    public let jsName = "AccordBibleCore"
    public let pluginMethods: [CAPPluginMethod] = [
        CAPPluginMethod(name: "startServer", returnType: CAPPluginReturnPromise),
        CAPPluginMethod(name: "getServerUrl", returnType: CAPPluginReturnPromise),
        CAPPluginMethod(name: "getPendingDeepLink", returnType: CAPPluginReturnPromise)
    ]

    private static var serverUrl: String = ""
    private static var resolvedDataDir: String = ""

    private func resolveBaseDir() -> String {
        let docs = FileManager.default.urls(for: .documentDirectory, in: .userDomainMask).first!
        let accordbibleDir = docs.appendingPathComponent("accordbible", isDirectory: true)
        if !FileManager.default.fileExists(atPath: accordbibleDir.path) {
            try? FileManager.default.createDirectory(at: accordbibleDir, withIntermediateDirectories: true)
        }
        return accordbibleDir.path
    }

    @objc func startServer(_ call: CAPPluginCall) {
        if AccordBibleCorePlugin.serverUrl.isEmpty {
            let baseDir = resolveBaseDir()
            var err: NSError?
            let url = MobilecoreStartServer(baseDir, &err)
            if let err = err {
                call.reject("Failed to start AccordBible Go core: \(err.localizedDescription)", nil, err)
                return
            }
            AccordBibleCorePlugin.resolvedDataDir = baseDir
            AccordBibleCorePlugin.serverUrl = url
        }
        call.resolve([
            "url": AccordBibleCorePlugin.serverUrl,
            "dataDir": AccordBibleCorePlugin.resolvedDataDir
        ])
    }

    @objc func getServerUrl(_ call: CAPPluginCall) {
        call.resolve(["url": AccordBibleCorePlugin.serverUrl])
    }

    @objc func getPendingDeepLink(_ call: CAPPluginCall) {
        call.resolve([:])
    }
}
