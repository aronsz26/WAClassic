// WA Classic by aronsz26, https://github.com/aronsz26/WAClassic. Copyright (c) 2026 aronsz26, all rights reserved, see LICENSE.

#import <UIKit/UIKit.h>

// edit group subject (25 chars)
@interface WASubjectEditController : UITableViewController <UITextFieldDelegate>
- (instancetype)initWithGroup:(NSString *)jid subject:(NSString *)subject;
@property (nonatomic, copy) void (^onSaved)(NSString *subject);
@end
