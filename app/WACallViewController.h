// WA Classic by aronsz26, https://github.com/aronsz26/WAClassic. Copyright (c) 2026 aronsz26, all rights reserved, see LICENSE.

#import <UIKit/UIKit.h>

// own call screen in ios 6 phone style (used without the tweak)
@interface WACallViewController : UIViewController
+ (void)showIfNeededInWindow:(UIWindow *)window;
+ (BOOL)showing;
@end
