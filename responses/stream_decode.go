package responses

import "github.com/zdunecki/openresponses-go/v3/v3/internal/streamdecode"

func init() {
	// ResponseStreamEventUnion decodes into a value. Its nested slices and
	// maps own their storage independently of the destination struct.
	streamdecode.RegisterReusable[ResponseStreamEventUnion]()
}
