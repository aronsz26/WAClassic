// WA Classic by aronsz26, https://github.com/aronsz26/WAClassic. Copyright (c) 2026 aronsz26, all rights reserved, see LICENSE.

#import <UIKit/UIKit.h>

// favorites tab like 2.10, starts empty, stored on the device only
@interface WAFavoritesViewController : UITableViewController <UISearchBarDelegate, UIActionSheetDelegate>
+ (BOOL)isFavorite:(NSString *)jid;
+ (void)setFavorite:(NSString *)jid on:(BOOL)on;
@end
