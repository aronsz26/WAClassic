// WA Classic by aronsz26, https://github.com/aronsz26/WAClassic. Copyright (c) 2026 aronsz26, all rights reserved, see LICENSE.

#import <UIKit/UIKit.h>

// settings tab like 2.10
@interface WASettingsRootViewController : UITableViewController
@end

// table from data: sections {header, footer, rows}, rows {title, detail, switch, on/toggle,
// action, disclosure, button, image, subtitle}
@interface WATableController : UITableViewController
@property (nonatomic, copy) NSArray *sections;
- (void)rebuild;
@end

// bubble colors, all chats (jid nil) or one
@interface WABubbleColorsController : WATableController
- (instancetype)initWithJID:(NSString *)jid;
@end

// Settings › Languages: always called that, languages in their own names. switching posts
// WALanguageChangedNotification, the app builds its tabs again
extern NSString *const WALanguageChangedNotification;
@interface WALanguagesController : WATableController
@end
