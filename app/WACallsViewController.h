// WA Classic by aronsz26, https://github.com/aronsz26/WAClassic. Copyright (c) 2026 aronsz26, all rights reserved, see LICENSE.

#import <UIKit/UIKit.h>

// calls tab, takes the place of status
// recent calls from /api/calls (bridge), hidden rows are this iphone only
@interface WACallsViewController : UITableViewController <UIActionSheetDelegate>
// dev builds: notifypost test hooks missed, all, new, edit
- (void)devCommand:(NSString *)what;
@end
