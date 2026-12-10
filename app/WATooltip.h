// WA Classic by aronsz26, https://github.com/aronsz26/WAClassic. Copyright (c) 2026 aronsz26, all rights reserved, see LICENSE.

#import <UIKit/UIKit.h>

// 2.10 tooltip box with arrow + close button
@interface WATooltip : UIView
// arrow tip at point
+ (WATooltip *)showText:(NSString *)text pointingAt:(CGPoint)point inView:(UIView *)view;
- (void)dismiss;
@property (nonatomic, copy) void (^onClose)(void);
@end
