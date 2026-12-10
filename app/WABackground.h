// WA Classic by aronsz26, https://github.com/aronsz26/WAClassic. Copyright (c) 2026 aronsz26, all rights reserved, see LICENSE.

#import <UIKit/UIKit.h>

// keeps a voip socket to the bridge in bg (/api/updates?only=incoming, 15 min wait).
// ios wakes us on data, we post local notifications
@interface WABackground : NSObject <NSStreamDelegate>
+ (WABackground *)shared;
- (void)start;
- (void)stop;
@end

// "Name: text" / "Sender @ Group: text"
NSString *WANotificationText(NSDictionary *message);
