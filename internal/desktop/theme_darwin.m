#import <AppKit/AppKit.h>

void dkstSetWindowTheme(void *handle, int light) {
	NSWindow *window = (NSWindow *)handle;
	window.appearance = [NSAppearance appearanceNamed:light ? NSAppearanceNameAqua : NSAppearanceNameDarkAqua];
}
