import Cocoa
import FlutterMacOS

class MainFlutterWindow: NSWindow {
  override func awakeFromNib() {
    // Closing hides the window instead of destroying it, so the app can be
    // reopened from the menu bar item or the Dock icon.
    self.isReleasedWhenClosed = false

    let flutterViewController = FlutterViewController()
    let windowFrame = self.frame
    self.contentViewController = flutterViewController
    self.setFrame(windowFrame, display: true)

    RegisterGeneratedPlugins(registry: flutterViewController)

    super.awakeFromNib()
  }

  override func performClose(_ sender: Any?) {
    orderOut(nil)
  }
}
