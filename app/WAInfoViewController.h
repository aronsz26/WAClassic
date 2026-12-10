// WA Classic by aronsz26, https://github.com/aronsz26/WAClassic. Copyright (c) 2026 aronsz26, all rights reserved, see LICENSE.

#import <UIKit/UIKit.h>

// contact / group info like 2.10
@interface WAInfoViewController : UITableViewController <UIActionSheetDelegate>
- (instancetype)initWithJID:(NSString *)jid name:(NSString *)name group:(BOOL)group;
@end
