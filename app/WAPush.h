// WA Classic by aronsz26, https://github.com/aronsz26/WAClassic. Copyright (c) 2026 aronsz26, all rights reserved, see LICENSE.

#import <Foundation/Foundation.h>

// Classic Push (CPNs, com.aronsz26.cpns): a small daemon that keeps the connection to the bridge
// for us and shows our notifications, so the app needs no voip socket in the background.
// We give it our channel (addresses, pin, token) and tell the bridge our notification settings and texts.
@interface WAPush : NSObject
+ (WAPush *)shared;
+ (BOOL)installed;
// channel + settings, only writes/sends what changed. call when settings or the language might have changed
- (void)update;
// classic push is connected to our bridge right now (then the background socket stays off)
- (BOOL)carriesNotifications;
// classic push started us in the background for an incoming call (wake file under a minute old); clears it
- (BOOL)takeWake;
// for settings: "Connected", "Connecting…", "Not connected" (nil when classic push isn't installed), and since when
- (NSString *)stateText;
- (NSDate *)lastContact;
@end
