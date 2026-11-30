import Cocoa
import FlutterMacOS

@main
class AppDelegate: FlutterAppDelegate {
  private var statusItem: NSStatusItem?

  override func applicationWillFinishLaunching(_ notification: Notification) {
    super.applicationWillFinishLaunching(notification)
    // The window is only ordered out when closed, never torn down. Keep it
    // alive so it can be ordered back in later.
    mainFlutterWindow?.isReleasedWhenClosed = false
    installStatusItem()
  }

  override func applicationDidFinishLaunching(_ notification: Notification) {
    super.applicationDidFinishLaunching(notification)
    NSApp.windows.forEach { $0.isReleasedWhenClosed = false }
    installStatusItem()
    installShowWindowMenuItem()
  }

  override func applicationShouldTerminateAfterLastWindowClosed(_ sender: NSApplication) -> Bool {
    return false
  }

  // Reopening the app must bring the hidden window back, since closing the
  // window only orders it out. There is no Dock icon in agent mode.
  override func applicationShouldHandleReopen(
    _ sender: NSApplication,
    hasVisibleWindows flag: Bool
  ) -> Bool {
    showWindow()
    return true
  }

  override func applicationSupportsSecureRestorableState(_ app: NSApplication) -> Bool {
    return true
  }

  /// The window the Flutter UI lives in. `mainFlutterWindow` is connected by
  /// MainMenu.xib; the scan is a fallback in case that outlet is ever missing.
  private var beettyWindow: NSWindow? {
    if let window = mainFlutterWindow {
      return window
    }
    return NSApp.windows.first { $0 is MainFlutterWindow }
  }

  private func installStatusItem() {
    guard statusItem == nil else {
      return
    }

    let item = NSStatusBar.system.statusItem(withLength: NSStatusItem.squareLength)
    if let button = item.button {
      if let image = NSImage(named: "StatusIcon") {
        image.size = NSSize(width: 20, height: 20)
        button.image = image
      } else if let image = NSImage(
        systemSymbolName: "dot.radiowaves.left.and.right",
        accessibilityDescription: "Beetty"
      ) {
        image.isTemplate = true
        button.image = image
      } else {
        button.title = "B"
      }
    }

    let menu = NSMenu()
    let show = NSMenuItem(title: "Show Beetty", action: #selector(showWindow), keyEquivalent: "o")
    show.target = self
    menu.addItem(show)
    menu.addItem(NSMenuItem.separator())
    let quit = NSMenuItem(title: "Quit Beetty", action: #selector(quit), keyEquivalent: "q")
    quit.target = self
    menu.addItem(quit)
    item.menu = menu
    statusItem = item
  }

  /// A menu-bar app should also be recoverable from its own menu bar when the
  /// status item is unavailable.
  private func installShowWindowMenuItem() {
    guard let menu = NSApp.windowsMenu else {
      return
    }
    guard !menu.items.contains(where: { $0.action == #selector(showWindow) }) else {
      return
    }
    let show = NSMenuItem(title: "Show Beetty", action: #selector(showWindow), keyEquivalent: "o")
    show.target = self
    menu.addItem(show)
  }

  @objc private func showWindow() {
    NSApp.unhide(nil)
    NSApp.activate(ignoringOtherApps: true)
    guard let window = beettyWindow else {
      return
    }
    if window.isMiniaturized {
      window.deminiaturize(nil)
    }
    window.makeKeyAndOrderFront(nil)
  }

  @objc private func quit() {
    NSApp.terminate(nil)
  }
}
