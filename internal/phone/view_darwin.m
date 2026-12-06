#import <AppKit/AppKit.h>
#import <QuartzCore/QuartzCore.h>
#import <WebKit/WebKit.h>

@interface DKSTPhone : NSObject <WKScriptMessageHandlerWithReply>
@property(nonatomic, strong) NSView *clip;
@property(nonatomic, strong) NSView *viewport;
@property(nonatomic, strong) WKWebView *browser;
@property(nonatomic, strong) NSURL *relay;
@property(nonatomic, strong) NSURL *target;
@property(nonatomic, strong) NSURLSession *client;
@end

@implementation DKSTPhone

static NSInteger originPort(NSURL *url) {
    return url.port ? url.port.integerValue : ([url.scheme.lowercaseString isEqual:@"https"] ? 443 : 80);
}

- (void)userContentController:(WKUserContentController *)controller
       didReceiveScriptMessage:(WKScriptMessage *)message
                  replyHandler:(void (^)(id, NSString *))reply {
    NSURL *source = message.frameInfo.request.URL;
    if (!message.frameInfo.mainFrame ||
        ![source.scheme.lowercaseString isEqual:self.target.scheme.lowercaseString] ||
        ![source.host.lowercaseString isEqual:self.target.host.lowercaseString] ||
        originPort(source) != originPort(self.target) ||
        ![message.body isKindOfClass:NSDictionary.class]) {
        reply(nil, @"Invalid phone browser origin");
        return;
    }

    NSDictionary *body = message.body;
    NSString *type = body[@"type"];
    if (![type isEqual:@"call"] && ![type isEqual:@"events"]) {
        reply(nil, @"Unknown phone message");
        return;
    }
    NSMutableURLRequest *request = [NSMutableURLRequest requestWithURL:
        [NSURL URLWithString:type relativeToURL:self.relay].absoluteURL];
    if ([type isEqual:@"call"]) {
        NSError *error;
        id args = body[@"args"];
        if (![args isKindOfClass:NSArray.class]) {
            reply(nil, @"Invalid SDK arguments");
            return;
        }
        NSData *data = [NSJSONSerialization dataWithJSONObject:args options:0 error:&error];
        if (!data || data.length > 8 * 1024 * 1024) {
            reply(nil, error.localizedDescription ?: @"SDK arguments exceeded the size limit");
            return;
        }
        request.HTTPMethod = @"POST";
        request.HTTPBody = data;
        [request setValue:@"application/json" forHTTPHeaderField:@"Content-Type"];
    }
    [[self.client dataTaskWithRequest:request
        completionHandler:^(NSData *data, NSURLResponse *response, NSError *error) {
            NSInteger status = [(NSHTTPURLResponse *)response statusCode];
            NSString *result = data ? [[NSString alloc] initWithData:data encoding:NSUTF8StringEncoding] : nil;
            dispatch_async(dispatch_get_main_queue(), ^{
                if (error || status != 200 || !result) {
                    reply(nil, error.localizedDescription ?: @"Simulator relay could not complete the request");
                } else {
                    reply(result, nil);
                }
            });
        }] resume];
}

@end

void *dkstPhoneCreate(void *window, const char *address, const char *relay, const char *script) {
    NSWindow *host = (__bridge NSWindow *)window;
    DKSTPhone *view = [DKSTPhone new];
    view.relay = [NSURL URLWithString:[NSString stringWithUTF8String:relay]];
    view.target = [NSURL URLWithString:[NSString stringWithUTF8String:address]];
    NSURLSessionConfiguration *http = NSURLSessionConfiguration.ephemeralSessionConfiguration;
    http.timeoutIntervalForRequest = 12;
    view.client = [NSURLSession sessionWithConfiguration:http];
    WKWebViewConfiguration *config = [WKWebViewConfiguration new];
    [config.userContentController addScriptMessageHandlerWithReply:view contentWorld:WKContentWorld.pageWorld name:@"dkstEvenPhone"];
    WKUserScript *adapter = [[WKUserScript alloc] initWithSource:[NSString stringWithUTF8String:script]
        injectionTime:WKUserScriptInjectionTimeAtDocumentStart forMainFrameOnly:YES];
    [config.userContentController addUserScript:adapter];

    view.clip = [[NSView alloc] initWithFrame:NSZeroRect];
    view.clip.wantsLayer = YES;
    view.clip.layer.masksToBounds = YES;
    view.clip.layer.cornerRadius = 17;
    view.clip.hidden = YES;
    view.browser = [[WKWebView alloc] initWithFrame:NSZeroRect configuration:config];
    view.viewport = [[NSView alloc] initWithFrame:NSZeroRect];
    [view.viewport addSubview:view.browser];
    [view.clip addSubview:view.viewport];
    [host.contentView addSubview:view.clip positioned:NSWindowAbove relativeTo:nil];
    [view.browser loadRequest:[NSURLRequest requestWithURL:view.target]];
    return (__bridge_retained void *)view;
}

void dkstPhoneLayout(void *handle, double x, double y, double w, double h, double cssWidth, double cssHeight) {
    DKSTPhone *view = (__bridge DKSTPhone *)handle;
    NSView *parent = view.clip.superview;
    if (!parent || w < 1 || h < 1 || cssWidth < 1 || cssHeight < 1) {
        view.clip.hidden = YES;
        return;
    }
    NSRect bounds = parent.bounds;
    CGFloat parentTop = NSMaxY(bounds);
    NSRect frame = NSMakeRect(x, parent.isFlipped ? y : parentTop - y - h, w, h);
    NSRect visible = NSIntersectionRect(bounds, frame);
    if (NSIsEmptyRect(visible)) {
        view.clip.hidden = YES;
        return;
    }
    view.clip.frame = visible;
    view.viewport.frame = NSMakeRect(NSMinX(frame) - NSMinX(visible), NSMinY(frame) - NSMinY(visible), w, h);
    // AppKit scales the parent coordinate space, so WebKit lays out at the exact CSS size.
    NSRect logical = NSMakeRect(0, 0, cssWidth, cssHeight);
    view.viewport.bounds = logical;
    view.browser.frame = logical;
    view.clip.hidden = NO;
}

void dkstPhoneClose(void *handle) {
    DKSTPhone *view = (__bridge_transfer DKSTPhone *)handle;
    [view.browser.configuration.userContentController removeScriptMessageHandlerForName:@"dkstEvenPhone" contentWorld:WKContentWorld.pageWorld];
    [view.browser stopLoading];
    [view.client invalidateAndCancel];
    [view.clip removeFromSuperview];
}

int dkstHideApplication(int pid) {
    NSRunningApplication *app = [NSRunningApplication runningApplicationWithProcessIdentifier:pid];
    return app && (app.hidden || [app hide]);
}
