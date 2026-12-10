// WA Classic by aronsz26, https://github.com/aronsz26/WAClassic. Copyright (c) 2026 aronsz26, all rights reserved, see LICENSE.
// the app's own folder. WA Dev Entor (ENTOR=1) keeps its own, so it can run next to WA Dev. assets stay shared
#ifdef WA_ENTOR
#define WA_DATA_DIR @"/var/mobile/Library/WA4S-Entor"
#else
#define WA_DATA_DIR @"/var/mobile/Library/WA4S"
#endif
