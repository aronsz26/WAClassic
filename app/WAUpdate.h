// WA Classic by aronsz26, https://github.com/aronsz26/WAClassic. Copyright (c) 2026 aronsz26, all rights reserved, see LICENSE.

#import <UIKit/UIKit.h>

// asks update.waclassic.com/latest.json every few hours if there's a newer WA Classic.
// open app: alert with Later / Open Cydia. in the background: one notification per version
#ifdef WA_IOS4
extern NSString *const WAEndingText; // the note about the last update, also in the settings footer
#endif

@interface WAUpdate : NSObject
+ (instancetype)shared;
- (void)checkActive:(BOOL)active;
@end
