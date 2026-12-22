//go:build darwin && cgo

package gitreader

/*
#cgo LDFLAGS: -framework Foundation -framework CFNetwork
#cgo CFLAGS: -x objective-c
#import <Foundation/Foundation.h>
#import <CFNetwork/CFNetwork.h>

static char *proxyForURL(const char *target) {
	@autoreleasepool {
		NSURL *url = [NSURL URLWithString:[NSString stringWithUTF8String:target]];
		if (!url) return NULL;
		NSDictionary *settings = [(NSDictionary *)CFNetworkCopySystemProxySettings() autorelease];
		if (!settings) return NULL;
		NSArray *list = [(NSArray *)CFNetworkCopyProxiesForURL((CFURLRef)url, (CFDictionaryRef)settings) autorelease];
		NSDictionary *proxy = list.firstObject;
		NSString *type = proxy[(NSString *)kCFProxyTypeKey];
		if (!proxy || [type isEqual:(NSString *)kCFProxyTypeNone]) return strdup("");
		BOOL socks = [type isEqual:(NSString *)kCFProxyTypeSOCKS];
		if (!socks && ![type isEqual:(NSString *)kCFProxyTypeHTTP] && ![type isEqual:(NSString *)kCFProxyTypeHTTPS]) return NULL;
		NSString *host = proxy[(NSString *)kCFProxyHostNameKey];
		NSNumber *port = proxy[(NSString *)kCFProxyPortNumberKey];
		if (!host || !port) return NULL;
		if ([host containsString:@":"] && ![host hasPrefix:@"["]) host = [NSString stringWithFormat:@"[%@]", host];
		return strdup([[NSString stringWithFormat:@"%@://%@:%@", socks ? @"socks5h" : @"http", host, port] UTF8String]);
	}
}
*/
import "C"

import (
	"errors"
	"net/url"
	"unsafe"
)

func systemProxy(target *url.URL) (string, error) {
	address := C.CString(target.String())
	defer C.free(unsafe.Pointer(address))
	proxy := C.proxyForURL(address)
	if proxy == nil {
		return "", errors.New("无法读取系统代理或使用了 PAC 脚本，请在全局设置中指定代理")
	}
	defer C.free(unsafe.Pointer(proxy))
	return C.GoString(proxy), nil
}
