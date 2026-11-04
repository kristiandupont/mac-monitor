#import <Cocoa/Cocoa.h>
#import <QuartzCore/QuartzCore.h>
#import <ServiceManagement/ServiceManagement.h>
#include "statusbar.h"

extern void onMenuItemClicked(int itemID);
extern void onMenuWillOpen(void);

static NSStatusItem* gItem        = nil;
static NSMenu*       gMenu        = nil;
static NSView*       gIconView    = nil;
static CALayer*      gRotateLayer = nil;
static CALayer*      gMaskLayer   = nil;

@interface MenuTarget : NSObject <NSMenuDelegate>
@end
@implementation MenuTarget
- (void)menuItemClicked:(id)sender {
    onMenuItemClicked((int)((NSMenuItem*)sender).tag);
}
- (void)menuWillOpen:(NSMenu*)menu {
    onMenuWillOpen();
}
@end
static MenuTarget* gTarget = nil;

// Runs block now on the main thread (so items updated from menuWillOpen are
// right before the menu draws), otherwise queues it there.
static void onMain(dispatch_block_t block) {
    if ([NSThread isMainThread]) {
        block();
    } else {
        dispatch_async(dispatch_get_main_queue(), block);
    }
}

void initCocoaApp(void) {
    [NSApplication sharedApplication];
    [NSApp setActivationPolicy:NSApplicationActivationPolicyAccessory];
}

void setupStatusItem(const char* tooltip) {
    gTarget = [[MenuTarget alloc] init];
    gItem = [[NSStatusBar systemStatusBar]
        statusItemWithLength:NSSquareStatusItemLength];
    gItem.button.toolTip = [NSString stringWithUTF8String:tooltip];
    gItem.button.wantsLayer = YES;

    // Layer-backed subview for the fan icon. We rotate a dedicated CALayer sublayer
    // (gRotateLayer) rather than the NSView-backed layer itself — NSView-backed layers
    // have anchorPoint={0,0} so rotation would be around the corner instead of center.
    gIconView = [[NSView alloc] initWithFrame:NSMakeRect(0, 0, 22, 22)];
    gIconView.wantsLayer = YES;
    gIconView.translatesAutoresizingMaskIntoConstraints = NO;
    [gItem.button addSubview:gIconView];
    [NSLayoutConstraint activateConstraints:@[
        [gIconView.centerXAnchor constraintEqualToAnchor:gItem.button.centerXAnchor],
        [gIconView.centerYAnchor constraintEqualToAnchor:gItem.button.centerYAnchor],
        [gIconView.widthAnchor constraintEqualToConstant:22],
        [gIconView.heightAnchor constraintEqualToConstant:22],
    ]];

    gRotateLayer = [CALayer layer];
    gRotateLayer.bounds = CGRectMake(0, 0, 22, 22);
    gRotateLayer.anchorPoint = CGPointMake(0.5, 0.5);
    gRotateLayer.position = CGPointMake(11, 11);
    [gIconView.layer addSublayer:gRotateLayer];

    // The fan image's alpha channel acts as a mask over backgroundColor.
    // Tinting is then just updating backgroundColor — a free GPU property change.
    gMaskLayer = [CALayer layer];
    gMaskLayer.frame = gRotateLayer.bounds;
    gMaskLayer.contentsGravity = kCAGravityResizeAspect;
    gMaskLayer.contentsScale = [NSScreen mainScreen].backingScaleFactor;
    gRotateLayer.mask = gMaskLayer;

    gMenu = [[NSMenu alloc] initWithTitle:@""];
    [gMenu setAutoenablesItems:NO];
    gMenu.delegate = gTarget;
    gItem.menu = gMenu;
}

void runCocoaApp(void) { [NSApp run]; }

void quitCocoaApp(void) {
    dispatch_async(dispatch_get_main_queue(), ^{
        [[NSStatusBar systemStatusBar] removeStatusItem:gItem];
        [NSApp terminate:nil];
    });
}

void loadBaseImage(const unsigned char* data, int len) {
    NSData*  nsdata = [NSData dataWithBytes:data length:len];
    NSImage* img    = [[NSImage alloc] initWithData:nsdata];
    [img setSize:NSMakeSize(22, 22)];
    gMaskLayer.contents = img;
}

void setIconFrame(float angleDeg, float r, float g, float b) {
    float capturedAngle = angleDeg;
    float cr = r, cg = g, cb = b;
    dispatch_async(dispatch_get_main_queue(), ^{
        [CATransaction begin];
        [CATransaction setDisableActions:YES];
        NSColor* tint = [NSColor colorWithSRGBRed:cr green:cg blue:cb alpha:1.0];
        gRotateLayer.backgroundColor = tint.CGColor;
        float rad = capturedAngle * (float)M_PI / 180.0f;
        gRotateLayer.transform = CATransform3DMakeRotation(rad, 0, 0, 1);
        [CATransaction commit];
    });
}

void addMenuItemCStr(const char* title, int itemID) {
    NSMenuItem* item = [[NSMenuItem alloc]
        initWithTitle:[NSString stringWithUTF8String:title]
        action:@selector(menuItemClicked:)
        keyEquivalent:@""];
    item.target  = gTarget;
    item.tag     = itemID;
    item.enabled = YES;
    [gMenu addItem:item];
}

void addCheckboxMenuItemCStr(const char* title, int itemID, int checked) {
    NSMenuItem* item = [[NSMenuItem alloc]
        initWithTitle:[NSString stringWithUTF8String:title]
        action:@selector(menuItemClicked:)
        keyEquivalent:@""];
    item.target  = gTarget;
    item.tag     = itemID;
    item.enabled = YES;
    item.state   = checked ? NSControlStateValueOn : NSControlStateValueOff;
    [gMenu addItem:item];
}

void setMenuItemChecked(int itemID, int checked) {
    onMain(^{
        NSMenuItem* item = [gMenu itemWithTag:itemID];
        if (item) {
            item.state = checked ? NSControlStateValueOn : NSControlStateValueOff;
        }
    });
}

void setMenuItemEnabled(int itemID, int enabled) {
    onMain(^{
        [gMenu itemWithTag:itemID].enabled = enabled ? YES : NO;
    });
}

void setMenuItemHidden(int itemID, int hidden) {
    onMain(^{
        [gMenu itemWithTag:itemID].hidden = hidden ? YES : NO;
    });
}

void setMenuItemIndent(int itemID, int level) {
    [gMenu itemWithTag:itemID].indentationLevel = level;
}

void addMenuSeparatorItem(void) {
    [gMenu addItem:[NSMenuItem separatorItem]];
}

void saveUserDefaultBool(const char* key, int value) {
    NSString* k = [NSString stringWithUTF8String:key];
    [[NSUserDefaults standardUserDefaults] setBool:(BOOL)value forKey:k];
}

int loadUserDefaultBool(const char* key, int defaultValue) {
    NSString* k = [NSString stringWithUTF8String:key];
    if (![[NSUserDefaults standardUserDefaults] objectForKey:k]) {
        return defaultValue;
    }
    return [[NSUserDefaults standardUserDefaults] boolForKey:k] ? 1 : 0;
}

void setLaunchAtLogin(int enable) {
    SMAppService* service = [SMAppService mainAppService];
    NSError* error = nil;
    if (enable) {
        [service registerAndReturnError:&error];
    } else {
        [service unregisterAndReturnError:&error];
    }
    if (error) {
        NSLog(@"Launch at login: %@", error);
    }
}

int getLaunchAtLogin(void) {
    return [SMAppService mainAppService].status == SMAppServiceStatusEnabled ? 1 : 0;
}

int appIsDarkMode(void) {
    NSAppearanceName best = [NSApp.effectiveAppearance bestMatchFromAppearancesWithNames:@[
        NSAppearanceNameAqua, NSAppearanceNameDarkAqua
    ]];
    return [best isEqualToString:NSAppearanceNameDarkAqua] ? 1 : 0;
}

// ── dialogs ──────────────────────────────────────────────────────────────────

// Dialogs run via performSelectorOnMainThread rather than dispatch_sync: a
// modal loop inside a main-queue block would stall setIconFrame's main-queue
// updates (the fan icon) until the dialog closed.
@interface Dialog : NSObject
@property (copy) NSString* title;
@property (copy) NSString* info;
@property (copy) NSString* button;
@property (assign) int minLength;
@property (copy) NSString* result;
@end

@implementation Dialog
- (void)activate {
    if (@available(macOS 14.0, *)) {
        [NSApp activate];
    } else {
        [NSApp activateIgnoringOtherApps:YES];
    }
}

- (void)promptPassword {
    [self activate];
    NSSecureTextField* pw = [[NSSecureTextField alloc] initWithFrame:NSMakeRect(0, 30, 260, 24)];
    NSSecureTextField* confirm = [[NSSecureTextField alloc] initWithFrame:NSMakeRect(0, 0, 260, 24)];
    pw.placeholderString = @"Password";
    confirm.placeholderString = @"Confirm password";
    pw.nextKeyView = confirm;
    confirm.nextKeyView = pw;
    NSView* fields = [[NSView alloc] initWithFrame:NSMakeRect(0, 0, 260, 54)];
    [fields addSubview:pw];
    [fields addSubview:confirm];

    NSString* problem = nil;
    while (YES) {
        NSAlert* alert = [[NSAlert alloc] init];
        alert.messageText = self.title;
        alert.informativeText = problem ? [NSString stringWithFormat:@"%@\n\n%@", self.info, problem] : self.info;
        [alert addButtonWithTitle:self.button];
        [alert addButtonWithTitle:@"Cancel"];
        alert.accessoryView = fields;
        [alert layout];
        alert.window.initialFirstResponder = pw;
        if ([alert runModal] != NSAlertFirstButtonReturn) {
            self.result = nil;
            return;
        }
        if ((int)pw.stringValue.length < self.minLength) {
            problem = [NSString stringWithFormat:@"⚠️ Use at least %d characters.", self.minLength];
        } else if (![pw.stringValue isEqualToString:confirm.stringValue]) {
            problem = @"⚠️ The passwords don't match.";
        } else {
            self.result = pw.stringValue;
            return;
        }
        confirm.stringValue = @"";
    }
}

- (void)showAlert {
    [self activate];
    NSAlert* alert = [[NSAlert alloc] init];
    alert.messageText = self.title;
    alert.informativeText = self.info;
    [alert runModal];
}
@end

char* promptForPassword(const char* title, const char* info, const char* button, int minLength) {
    Dialog* d = [[Dialog alloc] init];
    d.title = [NSString stringWithUTF8String:title];
    d.info = [NSString stringWithUTF8String:info];
    d.button = [NSString stringWithUTF8String:button];
    d.minLength = minLength;
    [d performSelectorOnMainThread:@selector(promptPassword) withObject:nil waitUntilDone:YES];
    return d.result ? strdup(d.result.UTF8String) : NULL;
}

void showAlert(const char* title, const char* info) {
    Dialog* d = [[Dialog alloc] init];
    d.title = [NSString stringWithUTF8String:title];
    d.info = [NSString stringWithUTF8String:info];
    [d performSelectorOnMainThread:@selector(showAlert) withObject:nil waitUntilDone:YES];
}
