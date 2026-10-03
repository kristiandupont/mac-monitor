void initCocoaApp(void);
void setupStatusItem(const char* tooltip);
void runCocoaApp(void);
void quitCocoaApp(void);

// Load the single fan base image (white @2x PNG). Call after setupStatusItem.
void loadBaseImage(const unsigned char* data, int len);
// Set rotation angle (degrees) and sRGB tint color. GPU-composited.
void setIconFrame(float angleDeg, float r, float g, float b);

void addMenuItemCStr(const char* title, int itemID);
void addCheckboxMenuItemCStr(const char* title, int itemID, int checked);
void setMenuItemChecked(int itemID, int checked);
void setMenuItemEnabled(int itemID, int enabled);
void setMenuItemHidden(int itemID, int hidden);
// Call during setup, before runCocoaApp.
void setMenuItemIndent(int itemID, int level);
void addMenuSeparatorItem(void);

// Modal dialogs. Call from a background thread; they block until dismissed.
// promptForPassword returns a malloc'd string (caller frees), or NULL if
// cancelled. It asks twice and checks the entries match and are long enough.
char* promptForPassword(const char* title, const char* info, const char* button, int minLength);
void  showAlert(const char* title, const char* info);

// NSUserDefaults persistence helpers.
void saveUserDefaultBool(const char* key, int value);
int  loadUserDefaultBool(const char* key, int defaultValue);

// Launch-at-login via SMAppService (requires running inside an .app bundle).
void setLaunchAtLogin(int enable);
int  getLaunchAtLogin(void);

// Returns 1 if the current appearance is Dark Aqua, 0 otherwise.
int  appIsDarkMode(void);
