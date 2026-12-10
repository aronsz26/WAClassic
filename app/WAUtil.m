// WA Classic by aronsz26, https://github.com/aronsz26/WAClassic. Copyright (c) 2026 aronsz26, all rights reserved, see LICENSE.

#import "WADirs.h"
#import "WAUtil.h"

// english format, template for the other languages
static NSDateFormatter *Formatter(NSString *format, NSString *dateTemplate) {
	return WADateFormatter(format, dateTemplate);
}

NSString *WAClockTime(long long ts) {
	static NSDateFormatter *f;
	static NSUInteger gen;
	if (!f || gen != WALanguageGeneration()) {
		f = Formatter(@"HH:mm", @"HHmm");
		gen = WALanguageGeneration();
	}
	return [f stringFromDate:[NSDate dateWithTimeIntervalSince1970:ts]];
}

NSString *WAShortTime(long long ts) {
	static NSDateFormatter *weekday, *date;
	static NSUInteger gen;
	if (!weekday || gen != WALanguageGeneration()) {
		gen = WALanguageGeneration();
		weekday = Formatter(@"EEEE", @"EEEE");
		date = Formatter(@"dd/MM/yy", @"ddMMyy");
	}
	NSDate *d = [NSDate dateWithTimeIntervalSince1970:ts];
	NSCalendar *cal = [NSCalendar currentCalendar];
	NSDate *today = nil;
	[cal rangeOfUnit:NSDayCalendarUnit startDate:&today interval:NULL forDate:[NSDate date]];
	NSTimeInterval diff = [d timeIntervalSinceDate:today];
	if (diff >= 0) return WAClockTime(ts);
	if (diff >= -86400) return WAL(@"Yesterday");
	if (diff >= -6 * 86400) return WACapitalized([weekday stringFromDate:d]);
	return [date stringFromDate:d];
}

NSString *WALastSeen(long long ts) {
	NSDate *d = [NSDate dateWithTimeIntervalSince1970:ts];
	NSDate *today = nil;
	[[NSCalendar currentCalendar] rangeOfUnit:NSDayCalendarUnit startDate:&today interval:NULL forDate:[NSDate date]];
	NSTimeInterval diff = [d timeIntervalSinceDate:today];
	if (diff >= 0) return [NSString stringWithFormat:WAL(@"last seen today at %@"), WAClockTime(ts)];
	if (diff >= -86400) return [NSString stringWithFormat:WAL(@"last seen yesterday at %@"), WAClockTime(ts)];
	return [NSString stringWithFormat:WAL(@"last seen %@ at %@"), WAShortTime(ts), WAClockTime(ts)];
}

NSString *WAFutureTime(long long ts) {
	static NSDateFormatter *date;
	static NSUInteger gen;
	if (!date || gen != WALanguageGeneration()) {
		date = Formatter(@"dd/MM/yy", @"ddMMyy");
		gen = WALanguageGeneration();
	}
	if (ts - [[NSDate date] timeIntervalSince1970] < 86400) return WAClockTime(ts);
	return [date stringFromDate:[NSDate dateWithTimeIntervalSince1970:ts]];
}

NSString *WAKindLabel(NSString *kind) {
	static NSDictionary *labels;
	static NSUInteger gen;
	if (!labels || gen != WALanguageGeneration()) gen = WALanguageGeneration(), labels = @{@"image": WAL(@"Photo"), @"video": WAL(@"Video"), @"audio": WAL(@"Audio"), @"sticker": WAL(@"Sticker"),
		@"document": WAL(@"Document"), @"location": WAL(@"Location"), @"contact": WAL(@"Contact"), @"call": WAL(@"Voice call"),
		@"view-once-photo": WAL(@"Photo, view once – only on your phone"),
		@"view-once-video": WAL(@"Video, view once – only on your phone"),
		@"view-once-media": WAL(@"Media, view once – only on your phone")};
	return labels[kind] ?: WAL(@"Message");
}

// the bridge can't open these, WhatsApp only shows them on the phone
BOOL WAIsViewOnce(NSString *kind) {
	return [@[@"view-once-photo", @"view-once-video", @"view-once-media"] containsObject:kind ?: @""];
}

NSString *WACallText(NSDictionary *m) {
	NSString *outcome = m[@"text"];
	BOOL mine = [m[@"fromMe"] boolValue];
	if ([outcome isEqualToString:@"answered"]) {
		NSInteger secs = [m[@"secs"] integerValue];
		NSString *len = secs >= 3600 ? [NSString stringWithFormat:@"%ld:%02ld:%02ld", (long)(secs / 3600), (long)(secs / 60 % 60), (long)(secs % 60)]
			: [NSString stringWithFormat:@"%ld:%02ld", (long)(secs / 60), (long)(secs % 60)];
		return [NSString stringWithFormat:mine ? WAL(@"Outgoing voice call · %@") : WAL(@"Incoming voice call · %@"), len];
	}
	if ([outcome isEqualToString:@"missed"]) return WAL(@"Missed voice call");
	if ([outcome isEqualToString:@"declined"]) return WAL(@"Declined voice call");
	if ([outcome isEqualToString:@"elsewhere"]) return WAL(@"Voice call on another device");
	if ([outcome isEqualToString:@"cancelled"]) return WAL(@"Cancelled voice call");
	if ([outcome isEqualToString:@"unanswered"]) return WAL(@"Voice call not answered");
	return WAL(@"Voice call");
}

UIColor *WAColor(unsigned rgb) {
	return [UIColor colorWithRed:((rgb >> 16) & 0xFF) / 255.0 green:((rgb >> 8) & 0xFF) / 255.0 blue:(rgb & 0xFF) / 255.0 alpha:1];
}

UIColor *WANameColor(NSString *jid) {
	static const unsigned colors[] = {0xC0392B, 0x2471A3, 0x1E8449, 0xA04000, 0x7D3C98, 0x117A65, 0xB7950B, 0x6E2C00};
	NSUInteger h = jid.hash;
	return WAColor(colors[h % (sizeof(colors) / sizeof(colors[0]))]);
}

void WALog(NSString *format, ...) {
	va_list args;
	va_start(args, format);
	NSString *msg = [[NSString alloc] initWithFormat:format arguments:args];
	va_end(args);
	static NSDateFormatter *f;
	if (!f) {
		f = [[NSDateFormatter alloc] init];
		f.dateFormat = @"HH:mm:ss";
	}
	NSString *path = [WA_DATA_DIR stringByAppendingPathComponent:@"log.txt"];
	NSString *line = [NSString stringWithFormat:@"%@ [%d] %@\n", [f stringFromDate:[NSDate date]],
		(int)[UIApplication sharedApplication].applicationState, msg];
	NSFileHandle *h = [NSFileHandle fileHandleForWritingAtPath:path];
	if (!h) {
		[line writeToFile:path atomically:NO encoding:NSUTF8StringEncoding error:NULL];
		return;
	}
	// throws when the disk is full, a log line isn't worth a crash
	@try {
		if ([h seekToEndOfFile] > 200000) [h truncateFileAtOffset:0];
		[h writeData:[line dataUsingEncoding:NSUTF8StringEncoding]];
	} @catch (NSException *e) {
	}
	@try { [h closeFile]; } @catch (NSException *e) {}
}

NSString *WAEmojiForDisplay(NSString *emoji) {
	if (!emoji.length) return emoji;
	NSMutableString *out = [NSMutableString string];
	NSUInteger i = 0;
	while (i < emoji.length) {
		NSRange r = [emoji rangeOfComposedCharacterSequenceAtIndex:i];
		// drop FE0E/FE0F and skin tones
		for (NSUInteger j = r.location; j < NSMaxRange(r);) {
			unichar c = [emoji characterAtIndex:j];
			if (CFStringIsSurrogateHighCharacter(c) && j + 1 < NSMaxRange(r)) {
				unichar lo = [emoji characterAtIndex:j + 1];
				UTF32Char cp = CFStringGetLongCharacterForSurrogatePair(c, lo);
				if (cp < 0x1F3FB || cp > 0x1F3FF) [out appendString:[emoji substringWithRange:NSMakeRange(j, 2)]];
				j += 2;
			} else {
				if (c != 0xFE0E && c != 0xFE0F) [out appendFormat:@"%C", c];
				j++;
			}
		}
		i = NSMaxRange(r);
	}
	return out.length ? out : emoji;
}

void WAClearScrollDelegates(UIView *root, id owner) {
	if ([root isKindOfClass:[UIScrollView class]] && ((UIScrollView *)root).delegate == owner) {
		((UIScrollView *)root).delegate = nil;
		if ([root isKindOfClass:[UITableView class]] && ((UITableView *)root).dataSource == owner) ((UITableView *)root).dataSource = nil;
	}
	for (UIView *v in root.subviews) WAClearScrollDelegates(v, owner);
}
