package basichost

// Option is a NAT manager configuration option
type Option func(*natManager) error

// WithUserAgent sets the user agent string for NAT port mapping comments
func WithUserAgent(userAgent string) Option {
    return func(nmgr *natManager) error {
        if userAgent != "" {
            nmgr.userAgent = userAgent
        }
        return nil
    }
}
