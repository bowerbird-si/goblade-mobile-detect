package bladeopt

// Combine applies functional options in order, preserving the type of the
// engine's or framework's option and leaving its configuration private.
func Combine[C any, O ~func(*C)](opts ...O) O {
	return func(config *C) {
		for _, opt := range opts {
			opt(config)
		}
	}
}
