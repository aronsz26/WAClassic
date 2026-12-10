// WA Classic by aronsz26, https://github.com/aronsz26/WAClassic. Copyright (c) 2026 aronsz26, all rights reserved, see LICENSE.

#import "WAPush.h"
#import <UIKit/UIKit.h>
#import "WAClient.h"
#import "WAPrefs.h"
#import "WAUtil.h"
#import "WAAssets.h"
#import "WALocalize.h"
#include <notify.h>

#define kDir @"/var/mobile/Library/CPNs"

@implementation WAPush

+ (WAPush *)shared {
	static WAPush *push;
	static dispatch_once_t once;
	dispatch_once(&once, ^{ push = [[WAPush alloc] init]; });
	return push;
}

+ (BOOL)installed {
#ifdef WA_IOS4
	return NO; // classic push needs ios 6
#endif
	return [[NSFileManager defaultManager] fileExistsAtPath:@"/usr/libexec/cpnsd"];
}

- (NSString *)channelPath {
	return [kDir stringByAppendingFormat:@"/channels/%@.plist", [[NSBundle mainBundle] bundleIdentifier]];
}

- (void)update {
	if (![WAPush installed]) return;
	WAClient *client = [WAClient shared];
	NSString *path = [self channelPath];
	NSFileManager *fm = [NSFileManager defaultManager];
	if (!client.configured) {
		if ([fm fileExistsAtPath:path]) {
			[fm removeItemAtPath:path error:NULL];
			notify_post("com.aronsz26.cpns.channels");
		}
		return;
	}
	NSMutableArray *urls = [NSMutableArray array];
	for (NSString *u in @[client.homeURL ?: @"", client.awayURL ?: @""])
		if (u.length && ![urls containsObject:u]) [urls addObject:u];
	NSDictionary *channel = @{@"urls": urls, @"pin": client.pin ?: @"", @"header": [@"X-WA4S-Token: " stringByAppendingString:client.token ?: @""],
		@"preview": @(WAPrefBool(WAPrefShowPreview))};
	// a changed channel makes the daemon reconnect, so only write when something really changed
	if (![[NSDictionary dictionaryWithContentsOfFile:path] isEqual:channel]) {
		[fm createDirectoryAtPath:[path stringByDeletingLastPathComponent] withIntermediateDirectories:YES attributes:nil error:NULL];
		[channel writeToFile:path atomically:YES];
		notify_post("com.aronsz26.cpns.channels");
		WALog(@"classic push: channel written (%lu addresses)", (unsigned long)urls.count);
	}
	[self sendPrefs];
	[self ensureNotificationEntry];
}

// iOS 6 gives an app its entry under Settings > Notifications only once the app shows a notification itself.
// with classic push it never does, and without the entry classic push's banners stay invisible.
// so once: an empty notification (no text, no sound, badge unchanged) that only creates the entry
- (void)ensureNotificationEntry {
	NSUserDefaults *d = [NSUserDefaults standardUserDefaults];
	if ([d boolForKey:@"WANotificationEntry"]) return;
	dispatch_async(dispatch_get_main_queue(), ^{
		UIApplication *app = [UIApplication sharedApplication];
		UILocalNotification *n = [[UILocalNotification alloc] init];
		n.applicationIconBadgeNumber = app.applicationIconBadgeNumber;
		[app presentLocalNotificationNow:n];
		[d setBool:YES forKey:@"WANotificationEntry"];
		[d synchronize];
		WALog(@"classic push: notification entry asked for");
	});
}

static NSString *WAPushSound(NSString *pref) {
	NSString *file = WASoundFile(WAPrefString(pref));
	if (!file) return @"";
	return [file isEqualToString:UILocalNotificationDefaultSoundName] ? @"default" : file;
}

// our texts in the app's language, the bridge builds the notifications with them
- (void)sendPrefs {
	NSString *dev = [[NSString stringWithContentsOfFile:[kDir stringByAppendingPathComponent:@"device-id"] encoding:NSUTF8StringEncoding error:NULL]
		stringByTrimmingCharactersInSet:[NSCharacterSet whitespaceAndNewlineCharacterSet]];
	if (!dev.length) return; // the daemon hasn't run yet
	NSMutableDictionary *labels = [NSMutableDictionary dictionary];
	for (NSString *kind in @[@"image", @"video", @"audio", @"sticker", @"document", @"location", @"contact",
			@"view-once-photo", @"view-once-video", @"view-once-media"])
		labels[kind] = WAKindLabel(kind);
	labels[@"message"] = WAL(@"Message");
	labels[@"from"] = WAL(@"Message from %@");
	// the app's own call notifications are in english too (WACall notifyRinging)
	labels[@"call"] = @"%@: Incoming voice call";
	labels[@"videoCall"] = @"%@: Incoming video call";
	labels[@"missed"] = @"%@: Missed voice call";
	labels[@"missedVideo"] = @"%@: Missed video call";
	NSDictionary *prefs = @{@"messages": @(WAPrefBool(WAPrefMessageAlerts)), @"groups": @(WAPrefBool(WAPrefGroupAlerts)),
		@"msgSound": WAPushSound(WAPrefMessageSound), @"groupSound": WAPushSound(WAPrefGroupSound),
		@"callSound": WABundleFile(@"Ringtone.caf") ? @"Ringtone.caf" : @"default",
		@"video": @(WAVideoCallsEnabled()), @"labels": labels};
	NSData *body = [NSJSONSerialization dataWithJSONObject:@{@"dev": dev, @"prefs": prefs} options:0 error:NULL];
	// same bridge and same settings as last time: nothing to send
	NSString *key = [NSString stringWithFormat:@"%@|%@", [WAClient shared].serverURL, [[NSString alloc] initWithData:body encoding:NSUTF8StringEncoding]];
	NSUserDefaults *d = [NSUserDefaults standardUserDefaults];
	if ([[d stringForKey:@"pushPrefsSent"] isEqualToString:key]) return;
	[[WAClient shared] post:@"/api/push/prefs" params:nil data:body contentType:@"application/json" completion:^(id json, NSError *error) {
		if (error || ![json isKindOfClass:[NSDictionary class]]) {
			WALog(@"classic push: settings not sent (%@)", error.localizedDescription ?: @"old bridge?");
			return;
		}
		[d setObject:key forKey:@"pushPrefsSent"];
		WALog(@"classic push: settings sent");
	}];
}

// the daemon writes status/<bundle>.plist on every change and every pong (pings every ~30 min)
- (BOOL)carriesNotifications {
	if (![WAPush installed] || ![WAClient shared].configured) return NO;
	NSString *path = [kDir stringByAppendingFormat:@"/status/%@.plist", [[NSBundle mainBundle] bundleIdentifier]];
	NSDictionary *status = [NSDictionary dictionaryWithContentsOfFile:path];
	if (![status[@"state"] isEqualToString:@"connected"]) return NO;
	return [[NSDate date] timeIntervalSince1970] - [status[@"updated"] doubleValue] < 70 * 60;
}

- (NSDictionary *)status {
	return [NSDictionary dictionaryWithContentsOfFile:[kDir stringByAppendingFormat:@"/status/%@.plist", [[NSBundle mainBundle] bundleIdentifier]]];
}

- (NSString *)stateText {
	if (![WAPush installed]) return nil;
	if ([self carriesNotifications]) return WAL(@"Connected");
	NSString *state = [self status][@"state"];
	if (state && ![state isEqualToString:@"off"] && ![state isEqualToString:@"connected"]) return WAL(@"Connecting…"); // waiting, upgrading, hello
	return WAL(@"Not connected");
}

- (NSDate *)lastContact {
	double t = [[self status][@"lastContact"] doubleValue];
	return t > 0 ? [NSDate dateWithTimeIntervalSince1970:t] : nil;
}

- (BOOL)takeWake {
	NSString *path = [kDir stringByAppendingFormat:@"/wake/%@.plist", [[NSBundle mainBundle] bundleIdentifier]];
	NSDictionary *wake = [NSDictionary dictionaryWithContentsOfFile:path];
	if (!wake) return NO;
	[[NSFileManager defaultManager] removeItemAtPath:path error:NULL];
	NSDate *time = wake[@"time"];
	return [time isKindOfClass:[NSDate class]] && -[time timeIntervalSinceNow] < 60;
}

@end
